//go:build windows

package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func importPlatformBaseImage(tag, source, target string) (bool, error) {
	info, err := os.Stat(source)
	if err != nil || !info.IsDir() {
		return false, err
	}
	if _, err := os.Stat(filepath.Join(source, "meta.conf")); err == nil {
		return true, importWindowsBaseFromDockanImage(tag, source, target)
	}
	if _, err := os.Stat(filepath.Join(source, "layers")); err == nil {
		return true, importWindowsBaseFromLayerDir(tag, filepath.Join(source, "layers"), target, source)
	}
	if looksLikeWindowsLayerDir(source) {
		return true, importWindowsBaseFromLayerDir(tag, source, target, source)
	}
	return false, nil
}

func createPlatformRuntimeBase(tag, source string) (bool, error) {
	handled, err := importPlatformBaseImage(NormalizeTag(tag), source, StoreImagePath(tag))
	if !handled || err != nil {
		return handled, err
	}
	target := StoreImagePath(tag)
	meta, _ := ParseMeta(filepath.Join(target, "meta.conf"))
	meta["base"] = "runtime"
	meta["runtime.ref"] = NormalizeTag(tag)
	meta["windows.runtime"] = runtimeImageName(tag)
	return true, WriteMeta(filepath.Join(target, "meta.conf"), meta)
}

func importWindowsBaseFromDockanImage(tag, source, target string) error {
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := copyDir(source, target); err != nil {
		return err
	}
	meta, err := ParseMeta(filepath.Join(target, "meta.conf"))
	if err != nil {
		return err
	}
	meta["name"] = strings.Split(tag, ":")[0]
	meta["tag"] = tag
	if meta["windows.layers"] == "" {
		return fmt.Errorf("base Windows invalide: meta.conf doit définir windows.layers")
	}
	return WriteMeta(filepath.Join(target, "meta.conf"), meta)
}

func importWindowsBaseFromLayerDir(tag, layersDir, target, sourceRoot string) error {
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(target, "rootfs"), 0755); err != nil {
		return err
	}
	targetLayers := filepath.Join(target, "windows-layers")
	if err := copyDir(layersDir, targetLayers); err != nil {
		return err
	}
	layers, err := windowsLayerMetadata(targetLayers)
	if err != nil {
		return err
	}
	meta := map[string]string{
		"name":                    strings.Split(tag, ":")[0],
		"tag":                     tag,
		"base":                    "windows",
		"windows.layers":          strings.Join(layers, ","),
		"windows.layerFolderPath": filepath.Join(target, "scratch"),
		"windows.command":         `cmd.exe /S /C echo Dockan Windows base imported`,
		"windows.workdir":         `C:\`,
		"windows.source":          sourceRoot,
	}
	if err := WriteMeta(filepath.Join(target, "meta.conf"), meta); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(target, "start.sh"), []byte("@echo off\r\n"), 0755)
}

func windowsLayerMetadata(layersDir string) ([]string, error) {
	entries, err := os.ReadDir(layersDir)
	if err != nil {
		return nil, err
	}
	var layers []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(layersDir, entry.Name())
		layers = append(layers, entry.Name()+"="+path)
	}
	sort.Strings(layers)
	if len(layers) == 0 {
		return nil, fmt.Errorf("aucune couche Windows trouvée dans %s", layersDir)
	}
	return layers, nil
}

func looksLikeWindowsLayerDir(source string) bool {
	entries, err := os.ReadDir(source)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.IsDir() {
			return true
		}
	}
	return false
}
