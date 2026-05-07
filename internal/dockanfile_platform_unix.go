//go:build !windows

package internal

import (
	"os"
	"os/exec"
)

func runDockanfileCommand(runLine, dir, rootfs string) error {
	cmd := exec.Command("bash", "-lc", runLine)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "DOCKAN_ROOTFS="+rootfs)
	return cmd.Run()
}

func inheritPlatformBaseMeta(meta map[string]string, basePath string) {}

func setPlatformCommandMeta(meta map[string]string, command string) {}

func setPlatformWorkdirMeta(meta map[string]string, workdir string) {}
