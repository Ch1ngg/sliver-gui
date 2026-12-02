package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestArmoryVersionNewer(t *testing.T) {
	cases := []struct {
		candidate, installed string
		want                 bool
	}{
		{"v2.5.30", "2.5.29", true},
		{"2.5.30", "2.5.30", false},
		{"v1.0.0", "1.0.0", false},
		{"v1.0.0", "1.0.0-rc.1", true},
		{"v1.0.0-rc.2", "1.0.0-rc.1", true},
		{"v1.0.0", "dev", false},
	}
	for _, tc := range cases {
		if got := armoryVersionNewer(tc.candidate, tc.installed); got != tc.want {
			t.Errorf("armoryVersionNewer(%q, %q) = %v, want %v", tc.candidate, tc.installed, got, tc.want)
		}
	}
}

func TestParseArmoryManifestLegacyAndV2(t *testing.T) {
	legacy := []byte(`{
		"name": "RustHound CE",
		"command_name": "rusthound-ce",
		"version": "2.5.30",
		"extension_author": "sliverarmory",
		"original_author": "g0h4n",
		"repo_url": "https://github.com/sliverarmory/RustHound-CE",
		"help": "Collect AD data.",
		"files": [{"os":"windows","arch":"amd64","path":"dist/rusthound-ce.dll"}]
	}`)
	manifest, err := parseArmoryManifest(legacy, false)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.DirectoryName != "rusthound-ce" || manifest.Kind != "extension" || manifest.Version != "2.5.30" {
		t.Fatalf("unexpected legacy manifest: %+v", manifest)
	}
	if len(manifest.CommandNames) != 1 || manifest.CommandNames[0] != "rusthound-ce" {
		t.Fatalf("unexpected commands: %+v", manifest.CommandNames)
	}
	if len(manifest.Targets) != 1 || manifest.Targets[0] != (ArmoryTarget{OS: "windows", Arch: "amd64"}) {
		t.Fatalf("unexpected targets: %+v", manifest.Targets)
	}

	v2 := []byte(`{
		"name": "Example Suite",
		"package_name": "example-suite",
		"version": "1.2.3",
		"commands": [
			{"command_name":"example-one","help":"First command","depends_on":"coff-loader","files":[{"os":"windows","arch":"amd64","path":"one.o"}]},
			{"command_name":"example-two","help":"Second command","files":[{"os":"linux","arch":"amd64","path":"two.o"}]}
		]
	}`)
	manifest, err = parseArmoryManifest(v2, false)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.DirectoryName != "example-suite" || manifest.Kind != "bof" || manifest.Description != "First command" {
		t.Fatalf("unexpected v2 manifest: %+v", manifest)
	}
	if len(manifest.CommandNames) != 2 || manifest.Dependencies[0] != "coff-loader" {
		t.Fatalf("unexpected v2 commands/dependencies: %+v %+v", manifest.CommandNames, manifest.Dependencies)
	}
	if len(manifest.Targets) != 2 {
		t.Fatalf("unexpected v2 targets: %+v", manifest.Targets)
	}

	unsafe := []byte(`{"name":"x","command_name":"x","version":"1","files":[{"os":"windows","arch":"amd64","path":"../escape"}]}`)
	if _, err := parseArmoryManifest(unsafe, false); err == nil {
		t.Fatal("expected unsafe artifact path to be rejected")
	}
}

func TestSaveAndRemoveArmorySource(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SLIVER_CLIENT_ROOT_DIR", filepath.Join(home, ".sliver-client"))
	a := NewApp()
	if err := a.SaveArmorySource(ArmorySourceInput{
		Name: "Team", RepoURL: "https://armory.example.test/index",
		PublicKey: "RWQ7YBtS7P7ygI6fozXxVcq+Mms0hv5P7jBmYf9VV4AfQMc80NbDbp8n",
		Enabled:   true,
	}); err != nil {
		t.Fatal(err)
	}
	sources, err := readArmorySources()
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 2 || sources[0].Name != "Team" || sources[1].Name != defaultArmoryName {
		t.Fatalf("unexpected sources: %+v", sources)
	}
	if sources[1].PublicKey != defaultArmoryPublicKey || sources[1].RepoURL != defaultArmoryRepoURL {
		t.Fatalf("Default source was not pinned: %+v", sources[1])
	}
	config, err := os.ReadFile(filepath.Join(home, ".sliver-client", "armories.json"))
	if err != nil {
		t.Fatal(err)
	}
	var saved []armorySourceConfig
	if err := json.Unmarshal(config, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved) != 2 || saved[1].Name != defaultArmoryName || saved[1].PublicKey != defaultArmoryPublicKey {
		t.Fatalf("shared armories.json lost the pinned Default entry: %+v", saved)
	}
	if err := a.RemoveArmorySource(armorySourceID(sources[0])); err != nil {
		t.Fatal(err)
	}
	sources, err = readArmorySources()
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 1 || sources[0].Name != defaultArmoryName {
		t.Fatalf("custom source was not removed: %+v", sources)
	}
	if err := a.RemoveArmorySource(armorySourceID(sources[0])); err == nil {
		t.Fatal("expected Default source removal to fail")
	}
}
