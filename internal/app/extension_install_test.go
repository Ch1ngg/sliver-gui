package app

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testExtensionManifest = `{
  "name": "demo-extension",
  "package_name": "demo-package",
  "version": "1.2.3",
  "extension_author": "tester",
  "commands": [{
    "command_name": "demo",
    "entrypoint": "run",
    "files": [{"os": "linux", "arch": "amd64", "path": "bin/demo.o"}],
    "arguments": []
  }]
}`

func setTestHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	return home
}

func writeTestExtensionDir(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, extensionManifestName), []byte(testExtensionManifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bin", "demo.o"), []byte("bof"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInstallAndRemoveExtensionFromDirectory(t *testing.T) {
	home := setTestHome(t)
	source := filepath.Join(t.TempDir(), "source")
	writeTestExtensionDir(t, source)
	app := &App{}
	name, err := app.InstallExtension(source, false)
	if err != nil {
		t.Fatal(err)
	}
	if name != "demo-extension" {
		t.Fatalf("name = %q", name)
	}
	installed := filepath.Join(home, ".sliver-client", "extensions", "demo-package")
	if data, err := os.ReadFile(filepath.Join(installed, "bin", "demo.o")); err != nil || string(data) != "bof" {
		t.Fatalf("installed artifact = %q, err=%v", data, err)
	}
	commands, err := app.ListInstalledExtensions()
	if err != nil {
		t.Fatal(err)
	}
	if len(commands) != 1 || commands[0].Command != "demo" || commands[0].Version != "1.2.3" || commands[0].Author != "tester" {
		t.Fatalf("commands = %#v", commands)
	}
	if _, err := app.InstallExtension(source, false); err == nil || !strings.Contains(err.Error(), "already installed") {
		t.Fatalf("second install error = %v", err)
	}
	if _, err := app.InstallExtension(source, true); err != nil {
		t.Fatalf("overwrite install: %v", err)
	}
	if err := app.RemoveExtension("demo-extension"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(installed); !os.IsNotExist(err) {
		t.Fatalf("extension still exists: %v", err)
	}
}

func TestInstallExtensionFromTarball(t *testing.T) {
	setTestHome(t)
	source := filepath.Join(t.TempDir(), "source")
	writeTestExtensionDir(t, source)
	archive := filepath.Join(t.TempDir(), "demo.tar.gz")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(file)
	tw := tar.NewWriter(gz)
	for _, rel := range []string{extensionManifestName, "bin/demo.o"} {
		data, err := os.ReadFile(filepath.Join(source, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if err := tw.WriteHeader(&tar.Header{Name: rel, Mode: 0o600, Size: int64(len(data))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	file.Close()

	app := &App{}
	if _, err := app.InstallExtension(archive, false); err != nil {
		t.Fatal(err)
	}
	commands, err := app.ListInstalledExtensions()
	if err != nil || len(commands) != 1 || commands[0].Extension != "demo-extension" {
		t.Fatalf("commands = %#v, err=%v", commands, err)
	}
}

func TestInstallExtensionRejectsPathTraversal(t *testing.T) {
	setTestHome(t)
	source := filepath.Join(t.TempDir(), "source")
	writeTestExtensionDir(t, source)
	manifest := strings.Replace(testExtensionManifest, `"bin/demo.o"`, `"../outside.o"`, 1)
	if err := os.WriteFile(filepath.Join(source, extensionManifestName), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	app := &App{}
	if _, err := app.InstallExtension(source, false); err == nil || !strings.Contains(err.Error(), "invalid extension file path") {
		t.Fatalf("InstallExtension error = %v", err)
	}
}
