package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveSavedConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	app := &App{}

	for _, tc := range []struct {
		name string
		dir  string
	}{
		{name: "app store", dir: filepath.Join(home, ".sliver-gui", "configs")},
		{name: "sliver client store", dir: filepath.Join(home, ".sliver-client", "configs")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.MkdirAll(tc.dir, 0o700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(tc.dir, "operator.cfg")
			if err := os.WriteFile(path, []byte("config"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := app.RemoveSavedConfig(path); err != nil {
				t.Fatalf("RemoveSavedConfig() error = %v", err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("config still exists after removal: %v", err)
			}
		})
	}

	t.Run("rejects outside known stores", func(t *testing.T) {
		path := filepath.Join(home, "outside.cfg")
		if err := os.WriteFile(path, []byte("config"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := app.RemoveSavedConfig(path); err == nil {
			t.Fatal("RemoveSavedConfig() accepted a path outside known stores")
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("outside config was modified: %v", err)
		}
	})
}
