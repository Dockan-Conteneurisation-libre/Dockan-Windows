//go:build windows

package internal

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Microsoft/hcsshim"
)

type Container struct {
	Name    string
	Image   string
	Path    string
	PID     int
	Status  string
	Ports   string
	Network string
	Created string
}

func ContainersDir() string {
	return filepath.Join(StoreRoot(), "containers")
}

func containersDirForRoot(root string) string {
	return filepath.Join(root, "containers")
}

func StartDetachedContainer(imagePath, imageRef string, opts RunOptions) error {
	img, err := LoadImage(imagePath)
	if err != nil {
		return err
	}
	if err := RepairOCIRootfs(img); err != nil {
		return err
	}
	if opts.Name == "" {
		opts.Name = generatedContainerName(img)
	}
	if _, err := ResolveIsolation(opts.Isolation); err != nil {
		return err
	}
	if err := ValidateRunOptions(opts); err != nil {
		return err
	}
	containerDir := filepath.Join(ContainersDir(), opts.Name)
	if _, err := os.Stat(containerDir); err == nil {
		return fmt.Errorf("conteneur déjà existant: %s", opts.Name)
	}
	if err := os.MkdirAll(containerDir, 0755); err != nil {
		return err
	}
	networkMeta, useHNS, err := prepareDetachedNetwork(opts.Network)
	if err != nil {
		return err
	}
	var endpoint *hcsshim.HNSEndpoint
	if useHNS {
		endpoint, err = createHNSEndpointForContainer(opts.Name, networkMeta)
		if err != nil {
			_ = os.RemoveAll(containerDir)
			return err
		}
		if err := applyHNSPortMappings(endpoint, opts.Ports); err != nil {
			cleanupHNSEndpoint(endpoint)
			_ = os.RemoveAll(containerDir)
			return err
		}
	}
	volumeBinds, err := PrepareVolumeBindsForRun(imagePath, img.Meta, EffectiveRunVolumes(opts))
	if err != nil {
		cleanupHNSEndpoint(endpoint)
		_ = os.RemoveAll(containerDir)
		return err
	}
	config, err := windowsContainerConfig(opts.Name, containerDir, img, opts, volumeBinds, endpoint)
	if err != nil {
		cleanupHNSEndpoint(endpoint)
		_ = os.RemoveAll(containerDir)
		return err
	}
	hcsContainer, err := hcsshim.CreateContainer(opts.Name, config)
	if err != nil {
		cleanupHNSEndpoint(endpoint)
		_ = os.RemoveAll(containerDir)
		return fmt.Errorf("création HCS: %w", err)
	}
	if err := hcsContainer.Start(); err != nil {
		_ = hcsContainer.Close()
		cleanupHNSEndpoint(endpoint)
		_ = os.RemoveAll(containerDir)
		return fmt.Errorf("démarrage HCS: %w", err)
	}
	process, err := hcsContainer.CreateProcess(windowsProcessConfig(img, opts, false))
	if err != nil {
		_ = hcsContainer.Terminate()
		_ = hcsContainer.Close()
		cleanupHNSEndpoint(endpoint)
		_ = os.RemoveAll(containerDir)
		return fmt.Errorf("process HCS: %w", err)
	}
	meta := map[string]string{
		"name":       opts.Name,
		"image":      imageRef,
		"imagePath":  imagePath,
		"hcsID":      opts.Name,
		"pid":        strconv.Itoa(process.Pid()),
		"status":     "running",
		"ports":      strings.Join(opts.Ports, ","),
		"network":    opts.Network,
		"created":    time.Now().Format(time.RFC3339),
		"endpointID": "",
	}
	if endpoint != nil {
		meta["endpointID"] = endpoint.Id
		meta["networkIP"] = endpoint.IPAddress.String()
	}
	if err := WriteMeta(filepath.Join(containerDir, "meta.conf"), meta); err != nil {
		_ = process.Kill()
		_ = hcsContainer.Terminate()
		_ = hcsContainer.Close()
		cleanupHNSEndpoint(endpoint)
		_ = os.RemoveAll(containerDir)
		return err
	}
	_ = process.Close()
	_ = hcsContainer.Close()
	fmt.Printf("Conteneur Windows démarré: %s\n", opts.Name)
	return nil
}

func ListContainers(all bool) error {
	return ListContainersFromRoot(all, StoreRoot())
}

func ListContainersFromRoot(all bool, root string) error {
	containers, err := LoadContainersFromRoot(root)
	if err != nil {
		return err
	}
	printContainersTable(os.Stdout, all, containers)
	return nil
}

func ListContainersFromScopes(all bool, scopes []StoreScope) error {
	var rows []scopedContainerRow
	for _, scope := range scopes {
		containers, err := LoadContainersFromRoot(scope.Root)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		for _, container := range containers {
			rows = append(rows, scopedContainerRow{Scope: scope.Label, Container: container})
		}
	}
	printScopedContainersTable(os.Stdout, rows)
	return nil
}

type scopedContainerRow struct {
	Scope string
	Container
}

func printContainersTable(w io.Writer, all bool, containers []Container) {
	fmt.Fprintf(w, "%-20s %-20s %-10s %-12s %s\n", "NAME", "IMAGE", "STATUS", "PORTS", "CREATED")
	for _, container := range containers {
		if !all && container.Status != "running" {
			continue
		}
		fmt.Fprintf(w, "%-20s %-20s %-10s %-12s %s\n", container.Name, container.Image, container.Status, dash(container.Ports), container.Created)
	}
}

func printScopedContainersTable(w io.Writer, rows []scopedContainerRow) {
	fmt.Fprintf(w, "%-10s %-20s %-20s %-10s %-12s %s\n", "SCOPE", "NAME", "IMAGE", "STATUS", "PORTS", "CREATED")
	for _, row := range rows {
		fmt.Fprintf(w, "%-10s %-20s %-20s %-10s %-12s %s\n", row.Scope, row.Name, row.Image, row.Status, dash(row.Ports), row.Created)
	}
}

func LoadContainers() ([]Container, error) {
	return LoadContainersFromRoot(StoreRoot())
}

func LoadContainersFromRoot(root string) ([]Container, error) {
	dir := containersDirForRoot(root)
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var containers []Container
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		meta, err := ParseMeta(filepath.Join(path, "meta.conf"))
		if err != nil {
			continue
		}
		pid, _ := strconv.Atoi(meta["pid"])
		status := meta["status"]
		if status == "" {
			status = "created"
		}
		name := meta["name"]
		if name == "" {
			name = entry.Name()
		}
		containers = append(containers, Container{
			Name:    name,
			Image:   meta["image"],
			Path:    path,
			PID:     pid,
			Status:  status,
			Ports:   meta["ports"],
			Network: meta["network"],
			Created: meta["created"],
		})
	}
	sort.Slice(containers, func(i, j int) bool {
		return containers[i].Name < containers[j].Name
	})
	return containers, nil
}

func StopContainer(name string) error {
	if name == "" {
		return fmt.Errorf("nom de conteneur manquant")
	}
	container, meta, err := loadContainer(name)
	if err != nil {
		return err
	}
	hcsID := meta["hcsID"]
	if hcsID == "" {
		hcsID = name
	}
	hcsContainer, err := hcsshim.OpenContainer(hcsID)
	if err != nil {
		return err
	}
	defer hcsContainer.Close()
	if err := hcsContainer.Shutdown(); err != nil {
		if err := hcsContainer.Terminate(); err != nil {
			return fmt.Errorf("arrêt HCS %s: %w", name, err)
		}
	}
	meta["status"] = "stopped"
	_ = WriteMeta(filepath.Join(container.Path, "meta.conf"), meta)
	return nil
}

func RemoveContainer(name string) error {
	if name == "" {
		return fmt.Errorf("nom de conteneur manquant")
	}
	path := filepath.Join(ContainersDir(), name)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("conteneur introuvable: %s", name)
	}
	meta, _ := ParseMeta(filepath.Join(path, "meta.conf"))
	hcsID := meta["hcsID"]
	if hcsID == "" {
		hcsID = name
	}
	if hcsContainer, err := hcsshim.OpenContainer(hcsID); err == nil {
		_ = hcsContainer.Terminate()
		_ = hcsContainer.Close()
	}
	if endpointID := meta["endpointID"]; endpointID != "" {
		if endpoint, err := hcsshim.GetHNSEndpointByID(endpointID); err == nil {
			_, _ = endpoint.Delete()
		}
	}
	return os.RemoveAll(path)
}

func PrintContainerLogs(name string) error {
	if name == "" {
		return fmt.Errorf("nom de conteneur manquant")
	}
	logFile := filepath.Join(ContainersDir(), name, "dockan.log")
	data, err := os.ReadFile(logFile)
	if err != nil {
		return err
	}
	fmt.Print(string(data))
	return nil
}

func InspectContainer(name string) error {
	if name == "" {
		return fmt.Errorf("nom de conteneur manquant")
	}
	meta, err := ParseMeta(filepath.Join(ContainersDir(), name, "meta.conf"))
	if err != nil {
		return err
	}
	var keys []string
	for key := range meta {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Printf("%s=%s\n", key, meta[key])
	}
	return nil
}

func ExecContainer(name string, args []string) error {
	if name == "" {
		return fmt.Errorf("nom de conteneur manquant")
	}
	if len(args) == 0 {
		return fmt.Errorf("commande manquante")
	}
	_, meta, err := loadContainer(name)
	if err != nil {
		return err
	}
	hcsID := meta["hcsID"]
	if hcsID == "" {
		hcsID = name
	}
	hcsContainer, err := hcsshim.OpenContainer(hcsID)
	if err != nil {
		return err
	}
	defer hcsContainer.Close()
	config := &hcsshim.ProcessConfig{
		CommandLine:      windowsJoinCommand(args),
		EmulateConsole:   true,
		CreateStdInPipe:  true,
		CreateStdOutPipe: true,
		CreateStdErrPipe: true,
	}
	process, err := hcsContainer.CreateProcess(config)
	if err != nil {
		return err
	}
	defer process.Close()
	stdin, stdout, stderr, err := process.Stdio()
	if err != nil {
		return err
	}
	go func() {
		_, _ = io.Copy(stdin, os.Stdin)
		_ = stdin.Close()
	}()
	go func() { _, _ = io.Copy(os.Stdout, stdout) }()
	go func() { _, _ = io.Copy(os.Stderr, stderr) }()
	if err := process.Wait(); err != nil {
		return err
	}
	code, err := process.ExitCode()
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("commande terminée avec code %d", code)
	}
	return nil
}

func CheckContainerHealth(name string) error {
	if name == "" {
		return fmt.Errorf("nom de conteneur manquant")
	}
	container, meta, err := loadContainer(name)
	if err != nil {
		return err
	}
	check := meta["healthcheck"]
	if check == "" {
		fmt.Printf("%s: healthy (aucun healthcheck défini)\n", container.Name)
		return nil
	}
	if err := ExecContainer(name, []string{"cmd.exe", "/S", "/C", check}); err != nil {
		return fmt.Errorf("%s: unhealthy: %w", name, err)
	}
	fmt.Printf("%s: healthy\n", name)
	return nil
}

func runWindowsContainerForeground(img *Image, opts RunOptions, stdoutWriter, stderrWriter io.Writer) error {
	if opts.Name == "" {
		opts.Name = generatedContainerName(img)
	}
	containerDir := filepath.Join(os.TempDir(), "dockan-"+opts.Name)
	if err := os.MkdirAll(containerDir, 0755); err != nil {
		return err
	}
	defer os.RemoveAll(containerDir)
	volumeBinds, err := PrepareVolumeBindsForRun(img.Path, img.Meta, EffectiveRunVolumes(opts))
	if err != nil {
		return err
	}
	config, err := windowsContainerConfig(opts.Name, containerDir, img, opts, volumeBinds, nil)
	if err != nil {
		return err
	}
	hcsContainer, err := hcsshim.CreateContainer(opts.Name, config)
	if err != nil {
		return fmt.Errorf("création HCS: %w", err)
	}
	defer hcsContainer.Close()
	defer hcsContainer.Terminate()
	if err := hcsContainer.Start(); err != nil {
		return fmt.Errorf("démarrage HCS: %w", err)
	}
	process, err := hcsContainer.CreateProcess(windowsProcessConfig(img, opts, true))
	if err != nil {
		return fmt.Errorf("process HCS: %w", err)
	}
	defer process.Close()
	stdin, stdout, stderr, err := process.Stdio()
	if err != nil {
		return err
	}
	go func() {
		_, _ = io.Copy(stdin, os.Stdin)
		_ = stdin.Close()
	}()
	go func() { _, _ = io.Copy(stdoutWriter, stdout) }()
	go func() { _, _ = io.Copy(stderrWriter, stderr) }()
	if err := process.Wait(); err != nil {
		return err
	}
	code, err := process.ExitCode()
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("conteneur terminé avec code %d", code)
	}
	return nil
}

func windowsContainerConfig(name, containerDir string, img *Image, opts RunOptions, volumeBinds []VolumeBind, endpoint *hcsshim.HNSEndpoint) (*hcsshim.ContainerConfig, error) {
	layers, err := windowsImageLayers(img)
	if err != nil {
		return nil, err
	}
	layerFolder := strings.TrimSpace(img.Meta["windows.layerFolderPath"])
	if layerFolder == "" {
		layerFolder = filepath.Join(containerDir, "layer")
	}
	if err := os.MkdirAll(layerFolder, 0755); err != nil {
		return nil, err
	}
	mappedDirs := make([]hcsshim.MappedDir, 0, len(volumeBinds))
	for _, bind := range volumeBinds {
		if bind.Source == "" {
			return nil, fmt.Errorf("source volume manquante pour %s", bind.Target)
		}
		if bind.Target == "" {
			return nil, fmt.Errorf("cible volume manquante pour %s", bind.Source)
		}
		mappedDirs = append(mappedDirs, hcsshim.MappedDir{
			HostPath:      bind.Source,
			ContainerPath: windowsContainerPath(bind.Target),
			ReadOnly:      bind.ReadOnly,
		})
	}
	endpoints := []string{}
	if endpoint != nil {
		endpoints = append(endpoints, endpoint.Id)
	}
	config := &hcsshim.ContainerConfig{
		SystemType:        "Container",
		Name:              name,
		Owner:             "dockan",
		LayerFolderPath:   layerFolder,
		Layers:            layers,
		MappedDirectories: mappedDirs,
		EndpointList:      endpoints,
		HostName:          name,
	}
	if volumePath := strings.TrimSpace(img.Meta["windows.volumePath"]); volumePath != "" {
		config.VolumePath = volumePath
	}
	if strings.EqualFold(img.Meta["windows.hvPartition"], "true") || strings.EqualFold(img.Meta["windows.hvPartition"], "1") {
		config.HvPartition = true
	}
	if opts.Memory != "" {
		bytes, err := parseMemoryBytes(opts.Memory)
		if err != nil {
			return nil, err
		}
		config.MemoryMaximumInMB = bytes / (1024 * 1024)
	}
	if opts.CPUs != "" {
		cpus, err := strconv.ParseFloat(opts.CPUs, 64)
		if err != nil || cpus <= 0 {
			return nil, fmt.Errorf("cpus invalide: %s", opts.CPUs)
		}
		config.ProcessorCount = uint32(cpus)
	}
	return config, nil
}

func windowsImageLayers(img *Image) ([]hcsshim.Layer, error) {
	raw := strings.TrimSpace(img.Meta["windows.layers"])
	if raw == "" {
		return nil, fmt.Errorf("image Windows invalide: meta.conf doit définir windows.layers avec des couches HCS Windows")
	}
	var layers []hcsshim.Layer
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		id, path, ok := strings.Cut(item, "=")
		if !ok {
			path = item
			id = filepath.Base(path)
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(img.Path, path)
		}
		layers = append(layers, hcsshim.Layer{ID: strings.TrimSpace(id), Path: strings.TrimSpace(path)})
	}
	if len(layers) == 0 {
		return nil, fmt.Errorf("windows.layers ne contient aucune couche")
	}
	return layers, nil
}

func windowsProcessConfig(img *Image, opts RunOptions, pipes bool) *hcsshim.ProcessConfig {
	return &hcsshim.ProcessConfig{
		CommandLine:      windowsCommandLine(img, opts),
		WorkingDirectory: windowsWorkingDirectory(img),
		Environment:      windowsEnvMap(imageEnv(img, opts)),
		EmulateConsole:   true,
		CreateStdInPipe:  pipes,
		CreateStdOutPipe: pipes,
		CreateStdErrPipe: pipes,
	}
}

func windowsCommandLine(img *Image, opts RunOptions) string {
	if opts.Entrypoint != "" || len(opts.Command) > 0 {
		parts := append([]string{}, strings.Fields(opts.Entrypoint)...)
		parts = append(parts, opts.Command...)
		return windowsJoinCommand(parts)
	}
	if command := strings.TrimSpace(img.Meta["windows.command"]); command != "" {
		return command
	}
	if command := strings.TrimSpace(img.Meta["cmd"]); command != "" {
		return command
	}
	return `cmd.exe /S /C echo Dockan Windows image has no windows.command metadata`
}

func windowsWorkingDirectory(img *Image) string {
	if workdir := strings.TrimSpace(img.Meta["windows.workdir"]); workdir != "" {
		return workdir
	}
	if workdir := strings.TrimSpace(img.Meta["workdir"]); workdir != "" {
		return windowsContainerPath(workdir)
	}
	return `C:\`
}

func windowsEnvMap(env []string) map[string]string {
	out := map[string]string{}
	for _, item := range env {
		key, value, ok := strings.Cut(item, "=")
		if ok && key != "" {
			out[key] = value
		}
	}
	return out
}

func windowsContainerPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return `C:\`
	}
	if len(path) > 2 && path[1] == ':' {
		return path
	}
	path = strings.Trim(path, `/\`)
	path = strings.ReplaceAll(path, "/", `\`)
	return `C:\` + path
}

func windowsJoinCommand(args []string) string {
	var parts []string
	for _, arg := range args {
		if arg == "" {
			continue
		}
		if strings.ContainsAny(arg, " \t\"") {
			arg = `"` + strings.ReplaceAll(arg, `"`, `\"`) + `"`
		}
		parts = append(parts, arg)
	}
	return strings.Join(parts, " ")
}

func loadContainer(name string) (Container, map[string]string, error) {
	if err := validateContainerName(name); err != nil {
		return Container{}, nil, err
	}
	path := filepath.Join(ContainersDir(), name)
	meta, err := ParseMeta(filepath.Join(path, "meta.conf"))
	if err != nil {
		return Container{}, nil, fmt.Errorf("conteneur introuvable: %s", name)
	}
	pid, _ := strconv.Atoi(meta["pid"])
	container := Container{
		Name:    meta["name"],
		Image:   meta["image"],
		Path:    path,
		PID:     pid,
		Status:  meta["status"],
		Ports:   meta["ports"],
		Network: meta["network"],
		Created: meta["created"],
	}
	return container, meta, nil
}

func processRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return process.Signal(os.Signal(nil)) == nil
}

func hostSharedProxyPorts(ports []string) []string {
	var proxyPorts []string
	for _, published := range ports {
		hostPort, containerPort, err := splitPublishedPort(published)
		if err == nil && hostPort != containerPort {
			proxyPorts = append(proxyPorts, published)
		}
	}
	return proxyPorts
}

func healthcheckCommand(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "none") {
		return "", nil
	}
	if strings.HasPrefix(strings.ToUpper(value), "CMD-SHELL ") {
		return strings.TrimSpace(value[len("CMD-SHELL "):]), nil
	}
	return value, nil
}

func generatedContainerName(img *Image) string {
	name := safeTag(img.Meta["name"])
	if name == "" {
		name = "dockan"
	}
	return fmt.Sprintf("%s-%d", name, time.Now().Unix())
}

func joinInts(values []int) string {
	var parts []string
	for _, value := range values {
		parts = append(parts, strconv.Itoa(value))
	}
	return strings.Join(parts, ",")
}
