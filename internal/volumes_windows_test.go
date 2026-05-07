//go:build windows

package internal

import "testing"

func TestWindowsParseVolumeSpecSupportsDriveLetters(t *testing.T) {
	tests := []struct {
		name   string
		spec   string
		source string
		target string
		mode   string
	}{
		{
			name:   "named source to absolute target",
			spec:   `data:C:\app\data`,
			source: "data",
			target: `C:\app\data`,
		},
		{
			name:   "absolute source and absolute target with mode",
			spec:   `C:\host\app:C:\app:ro`,
			source: `C:\host\app`,
			target: `C:\app`,
			mode:   "ro",
		},
		{
			name:   "relative source and relative target with mode",
			spec:   `.\app:app:ro`,
			source: `.\app`,
			target: "app",
			mode:   "ro",
		},
		{
			name:   "anonymous slash target",
			spec:   `/data`,
			source: "",
			target: `/data`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source, target, err := parseVolumeSpec(tt.spec)
			if err != nil {
				t.Fatalf("parseVolumeSpec() error = %v", err)
			}
			if source != tt.source || target != tt.target {
				t.Fatalf("parseVolumeSpec() = (%q, %q), want (%q, %q)", source, target, tt.source, tt.target)
			}
			if got := volumeSpecMode(tt.spec); got != tt.mode {
				t.Fatalf("volumeSpecMode() = %q, want %q", got, tt.mode)
			}
		})
	}
}

func TestWindowsCleanVolumeTargetSupportsAbsoluteContainerPaths(t *testing.T) {
	tests := map[string]string{
		`C:\app`:      `app`,
		`C:\app\data`: `app\data`,
		`/app/data`:   `app\data`,
		`app\data`:    `app\data`,
	}

	for target, want := range tests {
		got, err := cleanVolumeTarget(target)
		if err != nil {
			t.Fatalf("cleanVolumeTarget(%q) error = %v", target, err)
		}
		if got != want {
			t.Fatalf("cleanVolumeTarget(%q) = %q, want %q", target, got, want)
		}
	}
}
