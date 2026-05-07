//go:build windows

package internal

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsHostSharedProxyPortsOnlyIncludesTranslatedPorts(t *testing.T) {
	got := hostSharedProxyPorts([]string{"8081:80", "9090:9090", "8443:443"})
	want := []string{"8081:80", "8443:443"}
	if len(got) != len(want) {
		t.Fatalf("hostSharedProxyPorts() = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("hostSharedProxyPorts() = %#v, want %#v", got, want)
		}
	}
}

func TestWindowsLoadContainersFromRootReadsSelectedStore(t *testing.T) {
	root := t.TempDir()
	containerDir := filepath.Join(root, "containers", "prometheus-web")
	if err := os.MkdirAll(containerDir, 0755); err != nil {
		t.Fatal(err)
	}
	meta := "image=prometheus:local\nstatus=exited\npid=0\nports=9091:9090\n"
	if err := os.WriteFile(filepath.Join(containerDir, "meta.conf"), []byte(meta), 0644); err != nil {
		t.Fatal(err)
	}

	containers, err := LoadContainersFromRoot(root)
	if err != nil {
		t.Fatalf("LoadContainersFromRoot() error = %v", err)
	}
	if len(containers) != 1 {
		t.Fatalf("containers = %#v, want one", containers)
	}
	if containers[0].Name != "prometheus-web" || containers[0].Image != "prometheus:local" || containers[0].Ports != "9091:9090" {
		t.Fatalf("container = %#v", containers[0])
	}
}

func TestWindowsPrintScopedContainersTableExpandsLongNames(t *testing.T) {
	var out bytes.Buffer
	printScopedContainersTable(&out, []scopedContainerRow{{
		Scope: "current",
		Container: Container{
			Name:   "nginx-proxy-manager-web",
			Status: "exited",
			Image:  "nginx-proxy-manager:local",
			Ports:  "8084:80,8443:443,8181:81",
		},
	}})

	text := out.String()
	if !strings.Contains(text, "current") || !strings.Contains(text, "nginx-proxy-manager-web") || !strings.Contains(text, "exited") {
		t.Fatalf("scoped table missing expected fields:\n%s", text)
	}
}

func TestWindowsHealthcheckCommandParsesCommonForms(t *testing.T) {
	got, err := healthcheckCommand("CMD-SHELL echo ok")
	if err != nil {
		t.Fatalf("healthcheckCommand() error = %v", err)
	}
	if got != "echo ok" {
		t.Fatalf("healthcheckCommand() = %q, want echo ok", got)
	}
}
