//go:build windows

package internal

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type VolumeBind struct {
	Source       string
	Target       string
	ReadOnly     bool
	SourceIsFile bool
}

func PrepareVolumes(imagePath string, meta map[string]string) (func(), error) {
	return PrepareVolumesForRun(imagePath, meta, nil)
}

func PrepareVolumesForRun(imagePath string, meta map[string]string, runtimeVolumes []string) (func(), error) {
	binds, err := PrepareVolumeBindsForRun(imagePath, meta, runtimeVolumes)
	if err != nil {
		return func() {}, err
	}
	for _, bind := range binds {
		cleanTarget, _ := cleanVolumeTarget(bind.Target)
		target := filepath.Join(imagePath, "rootfs", cleanTarget)
		if err := prepareVolumeTarget(target, bind.SourceIsFile); err != nil {
			return func() {}, err
		}
	}
	return func() {}, nil
}

func PrepareVolumeBindsForRun(imagePath string, meta map[string]string, runtimeVolumes []string) ([]VolumeBind, error) {
	specs := imageVolumeSpecs(meta)
	specs = append(specs, runtimeVolumes...)
	var binds []VolumeBind
	for _, spec := range specs {
		bind, err := resolveVolumeBind(imagePath, spec, isRuntimeVolume(runtimeVolumes, spec))
		if err != nil {
			return nil, err
		}
		if err := prepareVolumeSource(bind); err != nil {
			return nil, err
		}
		binds = append(binds, bind)
	}
	return binds, nil
}

func EffectiveRunVolumes(opts RunOptions) []string {
	return append([]string{}, opts.Volumes...)
}

func MountVolumes(imagePath string, meta map[string]string) error {
	_, err := PrepareVolumes(imagePath, meta)
	return err
}

func CleanupImageMounts(imagePath string) error {
	return nil
}

func VolumeEnv(imagePath string, meta map[string]string, runtimeVolumes []string) map[string]string {
	env := map[string]string{}
	binds, err := PrepareVolumeBindsForRun(imagePath, meta, runtimeVolumes)
	if err != nil {
		return env
	}
	for _, bind := range binds {
		name := volumeNameFromTarget(bind.Target)
		env[volumeEnvName(name)] = bind.Source
	}
	return env
}

func VolumesDir() string {
	return filepath.Join(StoreRoot(), "volumes")
}

func CreateVolume(name string) error {
	if err := validateResourceName("nom de volume", name); err != nil {
		return err
	}
	path := filepath.Join(VolumesDir(), name)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("volume déjà existant: %s", name)
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}
	fmt.Printf("Volume créé: %s\n", name)
	return nil
}

func RemoveVolume(name string) error {
	if err := validateResourceName("nom de volume", name); err != nil {
		return err
	}
	path := filepath.Join(VolumesDir(), name)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("volume introuvable: %s", name)
	}
	return os.RemoveAll(path)
}

func ListVolumes() error {
	entries, err := os.ReadDir(VolumesDir())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Printf("%-24s %s\n", "NAME", "PATH")
	for _, entry := range entries {
		if entry.IsDir() {
			fmt.Printf("%-24s %s\n", entry.Name(), filepath.Join(VolumesDir(), entry.Name()))
		}
	}
	return nil
}

func InspectVolume(name string) error {
	if err := validateResourceName("nom de volume", name); err != nil {
		return err
	}
	path := filepath.Join(VolumesDir(), name)
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("volume introuvable: %s", name)
	}
	fmt.Printf("name=%s\npath=%s\ncreated=%s\n", name, path, info.ModTime().Format("2006-01-02T15:04:05Z07:00"))
	return nil
}

func BackupVolume(name, archivePath string) error {
	if err := validateResourceName("nom de volume", name); err != nil {
		return err
	}
	source := filepath.Join(VolumesDir(), name)
	if _, err := os.Stat(source); err != nil {
		return fmt.Errorf("volume introuvable: %s", name)
	}
	out, err := os.Create(archivePath)
	if err != nil {
		return err
	}
	defer out.Close()
	gz := gzip.NewWriter(out)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, path)
		if err != nil || rel == "." {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		_, err = io.Copy(tw, file)
		return err
	})
}

func RestoreVolume(name, archivePath string) error {
	if err := validateResourceName("nom de volume", name); err != nil {
		return err
	}
	target := filepath.Join(VolumesDir(), name)
	if entries, err := os.ReadDir(target); err == nil && len(entries) > 0 {
		return fmt.Errorf("volume cible non vide: %s", name)
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}
	file, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		clean, err := cleanVolumeArchivePath(target, header.Name)
		if err != nil {
			return err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(clean, os.FileMode(header.Mode)); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(clean), 0755); err != nil {
				return err
			}
			out, err := os.OpenFile(clean, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				_ = out.Close()
				return err
			}
			if err := out.Close(); err != nil {
				return err
			}
		default:
			return fmt.Errorf("type archive non supporté: %s", header.Name)
		}
	}
}

func prepareVolumeSource(bind VolumeBind) error {
	if bind.SourceIsFile {
		if err := os.MkdirAll(filepath.Dir(bind.Source), 0755); err != nil {
			return err
		}
		file, err := os.OpenFile(bind.Source, os.O_CREATE, 0644)
		if err != nil {
			return err
		}
		return file.Close()
	}
	return os.MkdirAll(bind.Source, 0755)
}

func prepareVolumeTarget(target string, fileTarget bool) error {
	if fileTarget {
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		file, err := os.OpenFile(target, os.O_CREATE, 0644)
		if err != nil {
			return err
		}
		return file.Close()
	}
	return os.MkdirAll(target, 0755)
}

func cleanVolumeTarget(target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", fmt.Errorf("cible volume vide")
	}
	if strings.HasPrefix(target, `\\`) || strings.HasPrefix(target, `//`) {
		return "", fmt.Errorf("cible volume invalide: %s", target)
	}
	if len(target) >= 2 && target[1] == ':' {
		target = target[2:]
	}
	clean := filepath.Clean(strings.TrimLeft(filepath.FromSlash(target), `/\`))
	if clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", fmt.Errorf("cible volume invalide: %s", target)
	}
	return clean, nil
}

func cleanVolumeArchivePath(root, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("chemin archive vide")
	}
	clean := filepath.Clean(filepath.FromSlash(name))
	if filepath.IsAbs(clean) || clean == "." || strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("chemin archive invalide: %s", name)
	}
	path := filepath.Join(root, clean)
	if rel, err := filepath.Rel(root, path); err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("chemin archive invalide: %s", name)
	}
	return path, nil
}

func imageVolumeSpecs(meta map[string]string) []string {
	if meta == nil || strings.TrimSpace(meta["volumes"]) == "" {
		return nil
	}
	var specs []string
	for _, item := range strings.Split(meta["volumes"], ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			specs = append(specs, item)
		}
	}
	sort.Strings(specs)
	return specs
}

func parseVolumeSpec(spec string) (string, string, error) {
	parts := splitWindowsVolumeSpec(spec)
	switch len(parts) {
	case 1:
		return "", strings.TrimSpace(parts[0]), nil
	case 2, 3:
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), nil
	default:
		return "", "", fmt.Errorf("volume invalide: %s", spec)
	}
}

func resolveVolumeBind(imagePath, spec string, runtime bool) (VolumeBind, error) {
	source, target, err := parseVolumeSpec(spec)
	if err != nil {
		return VolumeBind{}, err
	}
	if _, err := cleanVolumeTarget(target); err != nil {
		return VolumeBind{}, err
	}
	if source == "" {
		source = filepath.Join(VolumesDir(), volumeNameFromTarget(target))
	} else if !filepath.IsAbs(source) {
		source = filepath.Join(imagePath, source)
	}
	readOnly := volumeSpecMode(spec) == "ro"
	sourceIsFile := false
	if info, err := os.Stat(source); err == nil {
		sourceIsFile = !info.IsDir()
	} else if strings.Contains(filepath.Base(source), ".") {
		sourceIsFile = true
	}
	return VolumeBind{Source: source, Target: target, ReadOnly: readOnly, SourceIsFile: sourceIsFile}, nil
}

func volumeSpecMode(spec string) string {
	parts := splitWindowsVolumeSpec(spec)
	if len(parts) == 3 {
		return strings.TrimSpace(parts[2])
	}
	return ""
}

func splitWindowsVolumeSpec(spec string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(spec); i++ {
		if spec[i] != ':' || isWindowsDriveColon(spec, i) {
			continue
		}
		parts = append(parts, spec[start:i])
		start = i + 1
	}
	parts = append(parts, spec[start:])
	return parts
}

func isWindowsDriveColon(value string, index int) bool {
	if index <= 0 || index+1 >= len(value) {
		return false
	}
	prev := value[index-1]
	next := value[index+1]
	if !((prev >= 'a' && prev <= 'z') || (prev >= 'A' && prev <= 'Z')) {
		return false
	}
	if next != '\\' && next != '/' {
		return false
	}
	return index == 1 || value[index-2] == ':'
}

func isHostVolumeSource(source string) bool {
	return filepath.IsAbs(source) || strings.HasPrefix(source, ".")
}

func isRuntimeVolume(runtimeVolumes []string, spec string) bool {
	for _, item := range runtimeVolumes {
		if item == spec {
			return true
		}
	}
	return false
}

func volumeNameFromTarget(target string) string {
	name := strings.Trim(filepath.ToSlash(target), "/")
	name = strings.ReplaceAll(name, "/", "-")
	if name == "" {
		return "data"
	}
	return safeTag(name)
}

func volumeEnvName(name string) string {
	return "DOCKAN_VOLUME_" + strings.ToUpper(strings.ReplaceAll(safeTag(name), "-", "_"))
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func execCommand(name string, args ...string) error {
	return fmt.Errorf("%s non disponible dans le backend volumes Windows", name)
}
