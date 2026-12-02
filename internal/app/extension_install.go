package app

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const extensionManifestName = "extension.json"

// InstallExtension installs an extension from a local directory or .tar.gz.
// It validates the manifest and copies only the files declared by the manifest.
func (a *App) InstallExtension(sourcePath string, overwrite bool) (string, error) {
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return "", fmt.Errorf("extension path is required")
	}
	root, cleanup, err := prepareExtensionSource(sourcePath)
	if err != nil {
		return "", err
	}
	defer cleanup()

	manifestPath := filepath.Join(root, extensionManifestName)
	manifest, err := loadManifest(manifestPath)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(manifest.Name) == "" {
		return "", fmt.Errorf("extension manifest has no name")
	}
	packageID := strings.TrimSpace(manifest.PackageName)
	if packageID == "" {
		packageID = strings.TrimSpace(manifest.Name)
	}
	packageID = filepath.Base(packageID)
	if packageID == "." || packageID == ".." || strings.ContainsAny(packageID, `/\`) {
		return "", fmt.Errorf("invalid extension name %q", packageID)
	}
	commands := manifest.commands()
	if len(commands) == 0 || strings.TrimSpace(commands[0].CommandName) == "" {
		return "", fmt.Errorf("extension manifest has no commands")
	}

	baseDir := extensionsDir()
	if baseDir == "" {
		return "", fmt.Errorf("cannot resolve extensions directory")
	}
	installDir := filepath.Join(baseDir, packageID)
	if !pathWithin(baseDir, installDir) {
		return "", fmt.Errorf("invalid extension install path")
	}
	if _, err := os.Stat(installDir); err == nil {
		if !overwrite {
			return "", fmt.Errorf("extension %q is already installed", manifest.Name)
		}
		if err := os.RemoveAll(installDir); err != nil {
			return "", fmt.Errorf("remove existing extension: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err := os.MkdirAll(installDir, 0o700); err != nil {
		return "", fmt.Errorf("create extension directory: %w", err)
	}
	cleanupInstall := true
	defer func() {
		if cleanupInstall {
			_ = os.RemoveAll(installDir)
		}
	}()

	manifestData, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", fmt.Errorf("read manifest: %w", err)
	}
	if err := os.WriteFile(filepath.Join(installDir, extensionManifestName), manifestData, 0o600); err != nil {
		return "", fmt.Errorf("write manifest: %w", err)
	}
	for _, command := range commands {
		for _, file := range command.Files {
			rel := filepath.Clean(filepath.FromSlash(strings.TrimSpace(file.Path)))
			if rel == "." || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return "", fmt.Errorf("invalid extension file path %q", file.Path)
			}
			src := filepath.Join(root, rel)
			info, err := os.Lstat(src)
			if err != nil {
				return "", fmt.Errorf("extension file %q: %w", file.Path, err)
			}
			if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
				return "", fmt.Errorf("extension file %q is not a regular file", file.Path)
			}
			dst := filepath.Join(installDir, rel)
			if !pathWithin(installDir, dst) {
				return "", fmt.Errorf("invalid extension destination %q", file.Path)
			}
			if err := copyExtensionFile(src, dst); err != nil {
				return "", err
			}
		}
	}
	cleanupInstall = false
	return manifest.Name, nil
}

// RemoveExtension removes an installed extension by manifest name or directory
// name. Only paths directly inside the extensions directory are touched.
func (a *App) RemoveExtension(extensionName string) error {
	extensionName = strings.TrimSpace(extensionName)
	if extensionName == "" {
		return fmt.Errorf("extension name is required")
	}
	baseDir := extensionsDir()
	if baseDir == "" {
		return fmt.Errorf("cannot resolve extensions directory")
	}
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return fmt.Errorf("extension %q is not installed", extensionName)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		root := filepath.Join(baseDir, entry.Name())
		match := entry.Name() == extensionName
		if !match {
			if manifest, err := loadManifest(filepath.Join(root, extensionManifestName)); err == nil {
				match = manifest.Name == extensionName
			}
		}
		if !match {
			continue
		}
		if !pathWithin(baseDir, root) {
			return fmt.Errorf("refusing to remove extension outside the extensions directory")
		}
		if err := os.RemoveAll(root); err != nil {
			return fmt.Errorf("remove extension: %w", err)
		}
		return nil
	}
	return fmt.Errorf("extension %q is not installed", extensionName)
}

func prepareExtensionSource(sourcePath string) (string, func(), error) {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return "", nil, err
	}
	if info.IsDir() {
		return sourcePath, func() {}, nil
	}
	if !info.Mode().IsRegular() {
		return "", nil, fmt.Errorf("extension path is not a file or directory")
	}
	lower := strings.ToLower(sourcePath)
	if !strings.HasSuffix(lower, ".tar.gz") && !strings.HasSuffix(lower, ".tgz") {
		return "", nil, fmt.Errorf("extension archive must be a .tar.gz or .tgz")
	}
	tempDir, err := os.MkdirTemp("", "sliver-gui-extension-*")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tempDir) }
	file, err := os.Open(sourcePath)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	err = extractTarGz(file, tempDir)
	file.Close()
	if err != nil {
		cleanup()
		return "", nil, err
	}
	root, err := findManifestRoot(tempDir)
	if err != nil {
		cleanup()
		return "", nil, err
	}
	return root, cleanup, nil
}

func findManifestRoot(root string) (string, error) {
	direct := filepath.Join(root, extensionManifestName)
	if info, err := os.Stat(direct); err == nil && info.Mode().IsRegular() {
		return root, nil
	}
	var found string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == extensionManifestName {
			found = filepath.Dir(path)
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if found == "" {
		return "", fmt.Errorf("%s not found in extension archive", extensionManifestName)
	}
	return found, nil
}

func copyExtensionFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return fmt.Errorf("create extension directory: %w", err)
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open extension file: %w", err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("create extension file: %w", err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return fmt.Errorf("copy extension file: %w", err)
	}
	return out.Close()
}

func pathWithin(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
