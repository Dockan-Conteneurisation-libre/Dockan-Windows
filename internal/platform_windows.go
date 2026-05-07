//go:build windows

package internal

import (
	"os"
	"os/exec"
	"path/filepath"
)

func defaultSystemStoreRoot() string {
	if programData := os.Getenv("ProgramData"); programData != "" {
		return filepath.Join(programData, "Dockan")
	}
	return filepath.Join(`C:\`, "ProgramData", "Dockan")
}

func isRootUser() bool {
	return exec.Command("cmd", "/C", "net", "session").Run() == nil
}
