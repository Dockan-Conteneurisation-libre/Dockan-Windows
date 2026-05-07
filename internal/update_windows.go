//go:build windows

package internal

import "fmt"

type UpdateOptions struct {
	Version string
	System  bool
}

func UpdateCLI(opts UpdateOptions) error {
	if opts.Version == "" {
		return fmt.Errorf("mise à jour Windows non configurée: ajoutez le script PowerShell de release Dockan-Windows")
	}
	return fmt.Errorf("mise à jour Windows vers %s non configurée: ajoutez le script PowerShell de release Dockan-Windows", opts.Version)
}
