//go:build windows

package internal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runDockanfileCommand(runLine, dir, rootfs string) error {
	cmd := exec.Command("cmd.exe", "/S", "/C", runLine)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "DOCKAN_ROOTFS="+rootfs)
	return cmd.Run()
}

func inheritPlatformBaseMeta(meta map[string]string, basePath string) {
	baseMeta, err := ParseMeta(filepath.Join(basePath, "meta.conf"))
	if err != nil {
		return
	}
	for key, value := range baseMeta {
		if strings.HasPrefix(key, "windows.") && meta[key] == "" {
			meta[key] = value
		}
	}
}

func setPlatformCommandMeta(meta map[string]string, command string) {
	if strings.TrimSpace(meta["windows.command"]) == "" {
		meta["windows.command"] = command
	}
}

func setPlatformWorkdirMeta(meta map[string]string, workdir string) {
	if strings.TrimSpace(meta["windows.workdir"]) == "" {
		meta["windows.workdir"] = windowsContainerPath(workdir)
	}
}
