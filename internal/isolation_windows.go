//go:build windows

package internal

import (
	"fmt"
	"os"
	"os/exec"
)

const (
	IsolationAuto          = "auto"
	IsolationNone          = "none"
	IsolationBubblewrap    = "bubblewrap"
	IsolationFirejail      = "firejail"
	IsolationSystemdNspawn = "systemd-nspawn"
	IsolationChroot        = "chroot"
	IsolationWindowsHCS    = "windows-hcs"
)

func ResolveIsolation(requested string) (string, error) {
	switch requested {
	case "", IsolationAuto, IsolationWindowsHCS:
		return IsolationWindowsHCS, nil
	case IsolationNone:
		return IsolationNone, nil
	case IsolationFirejail, IsolationBubblewrap, IsolationSystemdNspawn, IsolationChroot:
		return "", fmt.Errorf("%s est une isolation Linux; utilisez %s sur Windows", requested, IsolationWindowsHCS)
	default:
		return "", fmt.Errorf("méthode d'isolation inconnue: %s", requested)
	}
}

func DetectIsolation() string {
	return IsolationWindowsHCS
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func usesPrivateBubblewrapBinds(method string, img *Image) bool {
	return false
}

func isolationCommand(method string, img *Image, volumeBinds []VolumeBind) (*exec.Cmd, error) {
	return nil, fmt.Errorf("runtime Windows HCS requis pour lancer %s", img.Path)
}

func RunWithIsolation(isolation, rootfs, startScript string) error {
	return fmt.Errorf("runtime Windows HCS requis pour lancer %s", rootfs)
}

func PrintDoctor() {
	fmt.Println("Dockan Windows doctor")
	fmt.Printf("  hôte Windows:     ok\n")
	fmt.Printf("  administrateur:   %s\n", availabilityBool(isRootUser()))
	fmt.Printf("  vmcompute:        %s\n", serviceAvailability("vmcompute"))
	fmt.Printf("  hns:              %s\n", serviceAvailability("hns"))
	fmt.Printf("  isolation auto:   %s\n", IsolationWindowsHCS)
}

func availability(command string) string {
	if commandExists(command) {
		return "ok"
	}
	return "absent"
}

func availabilityBool(ok bool) string {
	if ok {
		return "ok"
	}
	return "non"
}

func serviceAvailability(name string) string {
	if !commandExists("sc.exe") {
		return "sc.exe absent"
	}
	cmd := exec.Command("sc.exe", "query", name)
	if err := cmd.Run(); err != nil {
		return "absent ou arrêté"
	}
	return "ok"
}

func requireCommand(method, command string) (string, error) {
	if !commandExists(command) {
		return "", fmt.Errorf("%s introuvable dans PATH", command)
	}
	return method, nil
}

func appendExistingBind(args []string, flag, path string) []string {
	if _, err := os.Stat(path); err == nil {
		args = append(args, flag, path, path)
	}
	return args
}
