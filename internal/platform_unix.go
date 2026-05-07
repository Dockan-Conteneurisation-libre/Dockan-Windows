//go:build !windows

package internal

import "os"

func defaultSystemStoreRoot() string {
	return "/var/lib/dockan"
}

func isRootUser() bool {
	return os.Geteuid() == 0
}
