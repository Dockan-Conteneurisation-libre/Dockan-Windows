//go:build !windows

package internal

import "io"

func runPlatformContainerWithLogs(isolation string, img *Image, opts RunOptions, stdout, stderr io.Writer) (bool, error) {
	return false, nil
}
