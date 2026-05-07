//go:build windows

package internal

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ServiceOptions struct {
	File string
	Name string
	User bool
}

func InstallService(opts ServiceOptions) error {
	opts = normalizeServiceOptions(opts)
	if err := validateResourceName("nom de service", opts.Name); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	fileAbs := absOrSame(opts.File)
	taskName := serviceName(opts.Name)
	command := fmt.Sprintf(`"%s" compose up -f "%s"`, exe, fileAbs)
	args := []string{"/Create", "/TN", taskName, "/TR", command, "/SC", "ONSTART", "/RL", "HIGHEST", "/F"}
	if opts.User {
		args = []string{"/Create", "/TN", taskName, "/TR", command, "/SC", "ONLOGON", "/F"}
	}
	out, err := exec.Command("schtasks.exe", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks create: %w: %s", err, strings.TrimSpace(string(out)))
	}
	fmt.Printf("Autostart Windows installé: %s\n", taskName)
	return nil
}

func UninstallService(opts ServiceOptions) error {
	opts = normalizeServiceOptions(opts)
	out, err := exec.Command("schtasks.exe", "/Delete", "/TN", serviceName(opts.Name), "/F").CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks delete: %w: %s", err, strings.TrimSpace(string(out)))
	}
	fmt.Printf("Autostart Windows supprimé: %s\n", serviceName(opts.Name))
	return nil
}

func EnableService(opts ServiceOptions) error {
	opts = normalizeServiceOptions(opts)
	out, err := exec.Command("schtasks.exe", "/Change", "/TN", serviceName(opts.Name), "/ENABLE").CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks enable: %w: %s", err, strings.TrimSpace(string(out)))
	}
	out, err = exec.Command("schtasks.exe", "/Run", "/TN", serviceName(opts.Name)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks run: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func DisableService(opts ServiceOptions) error {
	opts = normalizeServiceOptions(opts)
	out, err := exec.Command("schtasks.exe", "/Change", "/TN", serviceName(opts.Name), "/DISABLE").CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks disable: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func InstallAndEnableService(opts ServiceOptions) error {
	if err := InstallService(opts); err != nil {
		return err
	}
	return EnableService(opts)
}

func normalizeServiceOptions(opts ServiceOptions) ServiceOptions {
	if opts.File == "" {
		opts.File = "dockan.yml"
	}
	if opts.Name == "" {
		project, err := LoadComposeFile(opts.File)
		if err == nil && project.Name != "" {
			opts.Name = project.Name
		} else {
			opts.Name = safeTag(strings.TrimSuffix(filepath.Base(filepath.Dir(absOrSame(opts.File))), ".dockan"))
		}
	}
	return opts
}

func serviceName(name string) string {
	return `Dockan\` + safeTag(name)
}
