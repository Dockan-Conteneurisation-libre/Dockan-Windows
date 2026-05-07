//go:build windows

package internal

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func ApplyRunLimits(cmd *exec.Cmd, opts RunOptions) (*exec.Cmd, error) {
	if opts.Memory == "" && opts.CPUs == "" {
		return cmd, nil
	}
	if opts.Memory != "" {
		if _, err := parseMemoryBytes(opts.Memory); err != nil {
			return nil, err
		}
	}
	if err := validateCPUs(opts.CPUs); err != nil {
		return nil, err
	}
	return cmd, nil
}

func cpuQuotaPercent(value string) (string, error) {
	cpus, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || cpus <= 0 {
		return "", fmt.Errorf("cpus invalide: %s", value)
	}
	return strconv.FormatFloat(cpus*100, 'f', -1, 64) + "%", nil
}

func parseMemoryBytes(value string) (int64, error) {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return 0, fmt.Errorf("mémoire vide")
	}
	multiplier := int64(1)
	for _, suffix := range []struct {
		name string
		mul  int64
	}{
		{"gb", 1024 * 1024 * 1024},
		{"g", 1024 * 1024 * 1024},
		{"mb", 1024 * 1024},
		{"m", 1024 * 1024},
		{"kb", 1024},
		{"k", 1024},
	} {
		if strings.HasSuffix(value, suffix.name) {
			multiplier = suffix.mul
			value = strings.TrimSuffix(value, suffix.name)
			break
		}
	}
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || number <= 0 {
		return 0, fmt.Errorf("mémoire invalide: %s", value)
	}
	return int64(number * float64(multiplier)), nil
}

func validateCPUs(value string) error {
	if value == "" {
		return nil
	}
	cpus, err := strconv.ParseFloat(value, 64)
	if err != nil || cpus <= 0 {
		return fmt.Errorf("cpus invalide: %s", value)
	}
	return nil
}
