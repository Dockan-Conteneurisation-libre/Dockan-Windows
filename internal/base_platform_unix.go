//go:build !windows

package internal

func importPlatformBaseImage(tag, source, target string) (bool, error) {
	return false, nil
}

func createPlatformRuntimeBase(tag, source string) (bool, error) {
	return false, nil
}
