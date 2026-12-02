package app

// Armory package manager.
//
// The official Sliver GUI and console both consume a signed Armory index plus
// per-package signed manifests. This implementation follows that model closely:
// every index and every package manifest is verified with Minisign before it is
// displayed or installed. The app never trusts a release archive that does not
// verify against the public key declared by the selected Armory source.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bishopfox/sliver/util/minisign"
)

const (
	defaultArmoryName      = "Default"
	defaultArmoryPublicKey = "RWSBpxpRWDrD7Fe+VvRE3c2VEDC2NK80rlNCj+BX0gz44Xw07r6KQD9L"
	defaultArmoryRepoURL   = "https://api.github.com/repos/sliverarmory/armory/releases"

	armoryIndexLimit        = 8 << 20
	armorySignatureLimit    = 2 << 20
	armoryManifestLimit     = 1 << 20
	armoryArchiveLimit      = 96 << 20
	armoryUnpackedFileLimit = 256 << 20
	armoryUnpackedLimit     = 512 << 20
	armoryMetadataWorkers   = 10
	armoryMetadataTimeout   = 45 * time.Second
	armoryDownloadTimeout   = 3 * time.Minute

	armoryCacheVersion  = 1
	armoryCacheTTL      = 12 * time.Hour
	armoryCacheErrorTTL = 15 * time.Minute
)

// ArmoryTarget is one OS/architecture pair declared by a package manifest.
type ArmoryTarget struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

// ArmoryPackage is one installable package in the merged catalog.
type ArmoryPackage struct {
	ID               string         `json:"id"`
	SourceID         string         `json:"sourceId"`
	SourceName       string         `json:"sourceName"`
	Name             string         `json:"name"`
	CommandName      string         `json:"commandName"`
	CommandNames     []string       `json:"commandNames"`
	RepoURL          string         `json:"repoUrl"`
	PublicKey        string         `json:"publicKey"`
	Kind             string         `json:"kind"` // alias, extension, bof
	Version          string         `json:"version"`
	Description      string         `json:"description"`
	OriginalAuthor   string         `json:"originalAuthor,omitempty"`
	ExtensionAuthor  string         `json:"extensionAuthor,omitempty"`
	Targets          []ArmoryTarget `json:"targets"`
	Installed        bool           `json:"installed"`
	InstalledID      string         `json:"installedId,omitempty"`
	InstalledVersion string         `json:"installedVersion,omitempty"`
	UpdateAvailable  bool           `json:"updateAvailable"`
	Error            string         `json:"error,omitempty"`
}

// ArmoryBundle is a named group of packages from one armory index.
type ArmoryBundle struct {
	ID          string   `json:"id"`
	SourceID    string   `json:"sourceId"`
	SourceName  string   `json:"sourceName"`
	Name        string   `json:"name"`
	Packages    []string `json:"packages"`
	Installed   int      `json:"installed"`
	UpdateCount int      `json:"updateCount"`
}

// ArmoryInstalled is a package discovered on disk under ~/.sliver-client.
type ArmoryInstalled struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	Directory       string         `json:"directory"`
	Kind            string         `json:"kind"`
	Version         string         `json:"version"`
	Description     string         `json:"description"`
	OriginalAuthor  string         `json:"originalAuthor,omitempty"`
	ExtensionAuthor string         `json:"extensionAuthor,omitempty"`
	CommandNames    []string       `json:"commandNames"`
	Targets         []ArmoryTarget `json:"targets"`
	RepoURL         string         `json:"repoUrl"`
	InstallPath     string         `json:"installPath"`
	PackageID       string         `json:"packageId,omitempty"`
	UpdateAvailable bool           `json:"updateAvailable"`
	SourceName      string         `json:"sourceName,omitempty"`
}

// ArmorySource is one configured index source.
type ArmorySource struct {
	ID                      string `json:"id"`
	Name                    string `json:"name"`
	RepoURL                 string `json:"repoUrl"`
	PublicKey               string `json:"publicKey"`
	Enabled                 bool   `json:"enabled"`
	HasAuthorization        bool   `json:"hasAuthorization"`
	HasAuthorizationCommand bool   `json:"hasAuthorizationCommand"`
	Error                   string `json:"error,omitempty"`
}

// ArmorySourceInput is the editable shape used by the GUI source dialog.
type ArmorySourceInput struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	RepoURL       string `json:"repoUrl"`
	PublicKey     string `json:"publicKey"`
	Enabled       bool   `json:"enabled"`
	Authorization string `json:"authorization"`
}

// ArmorySnapshot is the complete state rendered by the Armory UI.
type ArmorySnapshot struct {
	RootPath    string            `json:"rootPath"`
	Sources     []ArmorySource    `json:"sources"`
	Installed   []ArmoryInstalled `json:"installed"`
	Packages    []ArmoryPackage   `json:"packages"`
	Bundles     []ArmoryBundle    `json:"bundles"`
	RefreshedAt string            `json:"refreshedAt,omitempty"`
	Warnings    []string          `json:"warnings"`
}

type armorySourceConfig struct {
	PublicKey        string `json:"public_key"`
	RepoURL          string `json:"repo_url"`
	Authorization    string `json:"authorization"`
	AuthorizationCmd string `json:"authorization_cmd"`
	Name             string `json:"name"`
	Enabled          bool   `json:"enabled"`
}

type armoryCatalogEntry struct {
	dto          ArmoryPackage
	manifest     *armoryManifest
	archiveURL   string
	signatureURL string
}

type armoryCachePackage struct {
	DTO          ArmoryPackage   `json:"dto"`
	Manifest     *armoryManifest `json:"manifest,omitempty"`
	ArchiveURL   string          `json:"archiveUrl,omitempty"`
	SignatureURL string          `json:"signatureUrl,omitempty"`
}

type armoryCacheFile struct {
	Version      int                  `json:"version"`
	SourceIDs    []string             `json:"sourceIds"`
	RefreshedAt  string               `json:"refreshedAt"`
	Packages     []armoryCachePackage `json:"packages"`
	Bundles      []ArmoryBundle       `json:"bundles"`
	SourceErrors map[string]string    `json:"sourceErrors,omitempty"`
}

type armoryManifest struct {
	Name            string
	DirectoryName   string
	CommandNames    []string
	Kind            string
	Version         string
	Description     string
	OriginalAuthor  string
	ExtensionAuthor string
	RepoURL         string
	Dependencies    []string
	ArtifactPaths   []string
	Targets         []ArmoryTarget
	ManifestFile    string
}

type armoryManifestFile struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
	Path string `json:"path"`
}

type armoryManifestCommandRaw struct {
	CommandName string               `json:"command_name"`
	Help        string               `json:"help"`
	LongHelp    string               `json:"long_help"`
	Entrypoint  string               `json:"entrypoint"`
	DependsOn   string               `json:"depends_on"`
	Files       []armoryManifestFile `json:"files"`
}

type armoryManifestRaw struct {
	Name            string                     `json:"name"`
	CommandName     string                     `json:"command_name"`
	PackageName     string                     `json:"package_name"`
	Version         string                     `json:"version"`
	ExtensionAuthor string                     `json:"extension_author"`
	OriginalAuthor  string                     `json:"original_author"`
	RepoURL         string                     `json:"repo_url"`
	Help            string                     `json:"help"`
	LongHelp        string                     `json:"long_help"`
	Files           []armoryManifestFile       `json:"files"`
	Commands        []armoryManifestCommandRaw `json:"commands"`
	DependsOn       string                     `json:"depends_on"`
}

type armoryIndexPackage struct {
	Name        string `json:"name"`
	CommandName string `json:"command_name"`
	RepoURL     string `json:"repo_url"`
	PublicKey   string `json:"public_key"`
}

type armoryIndexJSON struct {
	Aliases    []armoryIndexPackage `json:"aliases"`
	Extensions []armoryIndexPackage `json:"extensions"`
	Bundles    []struct {
		Name     string   `json:"name"`
		Packages []string `json:"packages"`
	} `json:"bundles"`
}

type armoryIndexResponse struct {
	Minisig     string `json:"minisig"`
	ArmoryIndex string `json:"armory_index"`
}

type armoryPackageResponse struct {
	Minisig  string `json:"minisig"`
	TarGzURL string `json:"tar_gz_url"`
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		URL                string `json:"url"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// --- Public API --------------------------------------------------------------

// ArmorySnapshot returns installed packages, sources and the merged catalog.
// The catalog is fetched on first use; forceRefresh bypasses the in-memory copy.
func (a *App) ArmorySnapshot(forceRefresh bool) (ArmorySnapshot, error) {
	a.armoryMu.Lock()
	defer a.armoryMu.Unlock()

	sources, err := readArmorySources()
	if err != nil {
		return ArmorySnapshot{}, err
	}
	if forceRefresh || a.armoryRefreshedAt == "" {
		if !forceRefresh && a.loadArmoryCacheLocked(sources) {
			return a.armorySnapshotLocked(sources)
		}
		if err := a.refreshArmoryLocked(sources); err != nil {
			return ArmorySnapshot{}, err
		}
	}
	return a.armorySnapshotLocked(sources)
}

// RefreshArmory forces a fresh signed index and manifest fetch.
func (a *App) RefreshArmory() (ArmorySnapshot, error) {
	return a.ArmorySnapshot(true)
}

// ArmorySources returns configured sources (without refreshing the catalog).
func (a *App) ArmorySources() ([]ArmorySource, error) {
	sources, err := readArmorySources()
	if err != nil {
		return nil, err
	}
	a.armoryMu.Lock()
	defer a.armoryMu.Unlock()
	out := make([]ArmorySource, 0, len(sources))
	for _, source := range sources {
		out = append(out, armorySourceDTO(source, a.armorySourceErrs[armorySourceID(source)]))
	}
	return out, nil
}

// SaveArmorySource creates or updates a custom source. The official Default
// source is pinned and cannot be modified or removed from the GUI.
func (a *App) SaveArmorySource(input ArmorySourceInput) error {
	sources, err := readArmorySources()
	if err != nil {
		return err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 128 || strings.ContainsAny(name, "\x00\r\n\t") {
		return fmt.Errorf("invalid armory source name")
	}
	publicKey, _, err := normalizeArmoryPublicKey(input.PublicKey)
	if err != nil {
		return err
	}
	repoURL, err := validateArmoryURL(input.RepoURL)
	if err != nil {
		return err
	}
	if strings.ContainsAny(input.Authorization, "\x00\r\n") || len(input.Authorization) > 8192 {
		return fmt.Errorf("invalid authorization header")
	}
	if name == defaultArmoryName {
		return fmt.Errorf("the Default armory is managed by the app and cannot be edited")
	}

	existingIdx := -1
	if input.ID != "" {
		for i, source := range sources {
			if armorySourceID(source) == input.ID {
				if source.Name == defaultArmoryName {
					return fmt.Errorf("the Default armory is managed by the app and cannot be edited")
				}
				existingIdx = i
				break
			}
		}
		if existingIdx == -1 {
			return fmt.Errorf("armory source no longer exists; refresh and retry")
		}
	}
	for i, source := range sources {
		if i == existingIdx {
			continue
		}
		if source.Name == name || source.PublicKey == publicKey {
			return fmt.Errorf("an armory with this name or public key already exists")
		}
	}
	next := armorySourceConfig{
		Name:      name,
		RepoURL:   repoURL,
		PublicKey: publicKey,
		Enabled:   input.Enabled,
	}
	if existingIdx >= 0 {
		next.Authorization = input.Authorization
		if input.Authorization == "" {
			next.Authorization = sources[existingIdx].Authorization
			next.AuthorizationCmd = sources[existingIdx].AuthorizationCmd
		}
		sources[existingIdx] = next
	} else {
		next.Authorization = input.Authorization
		sources = append(sources, next)
	}
	if err := writeArmorySources(sources); err != nil {
		return err
	}
	a.armoryMu.Lock()
	a.clearArmoryLocked()
	a.armoryMu.Unlock()
	return nil
}

// RemoveArmorySource removes a custom source.
func (a *App) RemoveArmorySource(id string) error {
	sources, err := readArmorySources()
	if err != nil {
		return err
	}
	next := make([]armorySourceConfig, 0, len(sources))
	removed := false
	for _, source := range sources {
		if armorySourceID(source) == id {
			if source.Name == defaultArmoryName {
				return fmt.Errorf("the Default armory cannot be removed")
			}
			removed = true
			continue
		}
		next = append(next, source)
	}
	if !removed {
		return fmt.Errorf("armory source was not found")
	}
	if err := writeArmorySources(next); err != nil {
		return err
	}
	a.armoryMu.Lock()
	a.clearArmoryLocked()
	a.armoryMu.Unlock()
	return nil
}

// ArmoryInstallPackage installs or updates one package by catalog ID or by
// command/package name.
func (a *App) ArmoryInstallPackage(packageRef string, replace bool) error {
	a.armoryMu.Lock()
	defer a.armoryMu.Unlock()
	return a.installArmoryPackageLocked(packageRef, replace)
}

// ArmoryInstall is the console-compatible install entry point.
func (a *App) ArmoryInstall(packageName string) error {
	return a.ArmoryInstallPackage(packageName, false)
}

// ArmoryInstallBundle installs every package in a bundle, skipping packages
// that are already present.
func (a *App) ArmoryInstallBundle(bundleID string) error {
	a.armoryMu.Lock()
	defer a.armoryMu.Unlock()
	if a.armoryRefreshedAt == "" {
		sources, err := readArmorySources()
		if err != nil {
			return err
		}
		if err := a.refreshArmoryLocked(sources); err != nil {
			return err
		}
	}
	var bundle *ArmoryBundle
	for i := range a.armoryBundles {
		if a.armoryBundles[i].ID == bundleID {
			bundle = &a.armoryBundles[i]
			break
		}
	}
	if bundle == nil {
		return fmt.Errorf("armory bundle was not found; refresh and retry")
	}
	for _, name := range bundle.Packages {
		entry := a.findCatalogEntryInSourceLocked(name, bundle.SourceID)
		if entry == nil {
			return fmt.Errorf("bundle package %q is not in the catalog", name)
		}
		if entry.dto.InstalledID != "" {
			continue
		}
		if err := a.installArmoryPackageLocked(entry.dto.ID, false); err != nil && !strings.Contains(strings.ToLower(err.Error()), "already installed") {
			return fmt.Errorf("install %s: %w", entry.dto.Name, err)
		}
	}
	return nil
}

// ArmoryRemove removes an installed package by ID, directory name or command.
func (a *App) ArmoryRemove(packageRef string) error {
	installed, _ := readInstalledArmory()
	var target *ArmoryInstalled
	for i := range installed {
		item := &installed[i]
		if item.ID == packageRef || item.Directory == packageRef || containsString(item.CommandNames, packageRef) {
			target = item
			break
		}
	}
	if target == nil {
		return fmt.Errorf("package %q is not installed", packageRef)
	}
	for _, item := range installed {
		if item.ID == target.ID {
			continue
		}
		for _, dependency := range item.dependencies() {
			if containsString(target.CommandNames, dependency) {
				return fmt.Errorf("package %s is required by %s", target.Name, item.Name)
			}
		}
	}
	root := armoryClientRoot()
	expectedRoot := filepath.Join(root, target.pathCategory())
	clean := filepath.Clean(target.InstallPath)
	if !pathInside(expectedRoot, clean) {
		return fmt.Errorf("refusing to remove a package outside the Sliver client directory")
	}
	return os.RemoveAll(clean)
}

// ArmoryList preserves the console command surface used by the GUI.
func (a *App) ArmoryList() ([]ArmoryPackage, error) {
	snapshot, err := a.ArmorySnapshot(false)
	if err != nil {
		return nil, err
	}
	return snapshot.Packages, nil
}

// --- Refresh/catalog ---------------------------------------------------------

func (a *App) refreshArmoryLocked(sources []armorySourceConfig) error {
	catalog := []armoryCatalogEntry{}
	bundles := []ArmoryBundle{}
	sourceErrors := map[string]string{}

	type sourceResult struct {
		source   armorySourceConfig
		packages []armoryCatalogEntry
		bundles  []ArmoryBundle
		err      error
	}
	results := make([]sourceResult, 0, len(sources))
	for _, source := range sources {
		if !source.Enabled {
			continue
		}
		entries, sourceBundles, err := fetchArmoryIndex(source)
		results = append(results, sourceResult{source: source, packages: entries, bundles: sourceBundles, err: err})
		if err != nil {
			sourceErrors[armorySourceID(source)] = err.Error()
		}
	}

	for _, result := range results {
		for _, bundle := range result.bundles {
			bundles = append(bundles, bundle)
		}
	}

	seen := map[string]bool{}
	for _, result := range results {
		for _, entry := range result.packages {
			if seen[entry.dto.ID] {
				continue
			}
			seen[entry.dto.ID] = true
			catalog = append(catalog, entry)
		}
	}

	// Package metadata is signed independently of the index. Fetch it with a
	// bounded worker pool; a failed package stays visible with its error.
	var wg sync.WaitGroup
	sem := make(chan struct{}, armoryMetadataWorkers)
	for i := range catalog {
		entry := &catalog[i]
		source, ok := sourceByID(sources, entry.dto.SourceID)
		if !ok {
			entry.dto.Error = "armory source is no longer enabled"
			continue
		}
		wg.Add(1)
		go func(entry *armoryCatalogEntry, source armorySourceConfig) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := fetchArmoryPackageMetadata(entry, source); err != nil {
				entry.dto.Error = err.Error()
			}
		}(entry, source)
	}
	wg.Wait()

	sort.Slice(catalog, func(i, j int) bool {
		if catalog[i].dto.Kind != catalog[j].dto.Kind {
			return armoryKindOrder(catalog[i].dto.Kind) < armoryKindOrder(catalog[j].dto.Kind)
		}
		return strings.ToLower(catalog[i].dto.Name) < strings.ToLower(catalog[j].dto.Name)
	})
	sort.Slice(bundles, func(i, j int) bool { return strings.ToLower(bundles[i].Name) < strings.ToLower(bundles[j].Name) })

	a.armoryCatalog = catalog
	a.armoryBundles = bundles
	a.armorySourceErrs = sourceErrors
	a.armoryRefreshedAt = time.Now().UTC().Format(time.RFC3339)
	a.saveArmoryCacheLocked(sources)
	return nil
}

func (a *App) clearArmoryLocked() {
	a.armoryCatalog = nil
	a.armoryBundles = nil
	a.armorySourceErrs = nil
	a.armoryRefreshedAt = ""
}

func (a *App) armorySnapshotLocked(sources []armorySourceConfig) (ArmorySnapshot, error) {
	installed, warnings := readInstalledArmory()

	// Match installed packages to catalog entries by repository and command set.
	for i := range a.armoryCatalog {
		entry := &a.armoryCatalog[i]
		entry.dto.Installed = false
		entry.dto.InstalledID = ""
		entry.dto.InstalledVersion = ""
		entry.dto.UpdateAvailable = false
		if entry.manifest == nil {
			continue
		}
		var matches []*ArmoryInstalled
		for j := range installed {
			if sameArmoryPackage(entry.manifest, &installed[j]) {
				matches = append(matches, &installed[j])
			}
		}
		if len(matches) != 1 {
			continue
		}
		local := matches[0]
		entry.dto.Installed = true
		entry.dto.InstalledID = local.ID
		entry.dto.InstalledVersion = local.Version
		entry.dto.UpdateAvailable = armoryVersionNewer(entry.dto.Version, local.Version)
		local.PackageID = entry.dto.ID
		local.UpdateAvailable = entry.dto.UpdateAvailable
		local.SourceName = entry.dto.SourceName
	}

	for i := range a.armoryBundles {
		bundle := &a.armoryBundles[i]
		bundle.Installed = 0
		bundle.UpdateCount = 0
		for _, name := range bundle.Packages {
			for _, entry := range a.armoryCatalog {
				if entry.dto.SourceID != bundle.SourceID {
					continue
				}
				if entry.dto.CommandName == name || entry.dto.Name == name {
					if entry.dto.Installed {
						bundle.Installed++
					}
					if entry.dto.UpdateAvailable {
						bundle.UpdateCount++
					}
					break
				}
			}
		}
	}

	sourceDTOs := make([]ArmorySource, 0, len(sources))
	for _, source := range sources {
		sourceDTOs = append(sourceDTOs, armorySourceDTO(source, a.armorySourceErrs[armorySourceID(source)]))
	}
	return ArmorySnapshot{
		RootPath:    armoryClientRoot(),
		Sources:     sourceDTOs,
		Installed:   installed,
		Packages:    packageDTOs(a.armoryCatalog),
		Bundles:     a.armoryBundles,
		RefreshedAt: a.armoryRefreshedAt,
		Warnings:    warnings,
	}, nil
}

func packageDTOs(catalog []armoryCatalogEntry) []ArmoryPackage {
	out := make([]ArmoryPackage, 0, len(catalog))
	for _, entry := range catalog {
		out = append(out, entry.dto)
	}
	return out
}

func (a *App) findCatalogEntryLocked(ref string) *armoryCatalogEntry {
	return a.findCatalogEntryInSourceLocked(ref, "")
}

func (a *App) findCatalogEntryInSourceLocked(ref, sourceID string) *armoryCatalogEntry {
	for i := range a.armoryCatalog {
		entry := &a.armoryCatalog[i]
		if sourceID != "" && entry.dto.SourceID != sourceID {
			continue
		}
		if entry.dto.ID == ref || entry.dto.CommandName == ref || entry.dto.Name == ref || containsString(entry.dto.CommandNames, ref) {
			return entry
		}
	}
	return nil
}

func (a *App) installArmoryPackageLocked(ref string, replace bool) error {
	if a.armoryRefreshedAt == "" {
		sources, err := readArmorySources()
		if err != nil {
			return err
		}
		if err := a.refreshArmoryLocked(sources); err != nil {
			return err
		}
	}
	entry := a.findCatalogEntryLocked(ref)
	if entry == nil {
		return fmt.Errorf("armory package %q was not found; refresh and retry", ref)
	}
	if entry.dto.Error != "" {
		return fmt.Errorf("armory package metadata is unavailable: %s", entry.dto.Error)
	}
	sources, err := readArmorySources()
	if err != nil {
		return err
	}
	source, ok := sourceByID(sources, entry.dto.SourceID)
	if !ok || !source.Enabled {
		return fmt.Errorf("armory source is disabled; refresh and retry")
	}
	installed, _ := readInstalledArmory()
	installedCommands := map[string]bool{}
	for _, item := range installed {
		if item.PackageID == entry.dto.ID {
			if !replace {
				return fmt.Errorf("package %s is already installed", entry.dto.Name)
			}
		}
		for _, command := range item.CommandNames {
			installedCommands[command] = true
		}
	}

	signature, archive, trustedManifest, err := downloadArmoryPackage(entry, source)
	if err != nil {
		return err
	}
	_ = signature
	manifest, err := parseArmoryManifest(trustedManifest, entry.dto.Kind == "alias")
	if err != nil {
		return fmt.Errorf("parse signed package manifest: %w", err)
	}
	if err := checkArmoryIdentity(entry, manifest); err != nil {
		return err
	}
	for _, dependency := range manifest.Dependencies {
		if !containsString(manifest.CommandNames, dependency) && !installedCommands[dependency] {
			return fmt.Errorf("install required package first: %s", dependency)
		}
	}
	targetRoot := filepath.Join(armoryClientRoot(), manifest.pathCategory())
	if err := ensureArmoryDirectory(targetRoot, true); err != nil {
		return err
	}
	target := filepath.Join(targetRoot, manifest.DirectoryName)
	if !pathInside(targetRoot, target) {
		return fmt.Errorf("unsafe armory install path")
	}
	if _, err := os.Lstat(target); err == nil {
		if !replace {
			return fmt.Errorf("package %s is already installed", manifest.Name)
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	tempRoot, err := os.MkdirTemp(armoryClientRoot(), ".armory-install-")
	if err != nil {
		return fmt.Errorf("create temporary directory: %w", err)
	}
	defer os.RemoveAll(tempRoot)

	stage := filepath.Join(tempRoot, manifest.DirectoryName)
	if err := extractArmoryArchive(archive, stage, manifest); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(stage, manifest.ManifestFile)); err != nil {
		return fmt.Errorf("package archive is missing %s", manifest.ManifestFile)
	}

	var backup string
	if _, err := os.Lstat(target); err == nil {
		backup = target + ".armory-backup"
		_ = os.RemoveAll(backup)
		if err := os.Rename(target, backup); err != nil {
			return fmt.Errorf("backup existing package: %w", err)
		}
	}
	if err := os.Rename(stage, target); err != nil {
		if backup != "" {
			_ = os.Rename(backup, target)
		}
		return fmt.Errorf("commit package: %w", err)
	}
	if backup != "" {
		_ = os.RemoveAll(backup)
	}

	// Update the in-memory snapshot immediately.
	for i := range a.armoryCatalog {
		if a.armoryCatalog[i].dto.ID == entry.dto.ID {
			a.armoryCatalog[i].dto.Installed = true
			a.armoryCatalog[i].dto.InstalledVersion = manifest.Version
			a.armoryCatalog[i].dto.UpdateAvailable = false
			a.armoryCatalog[i].dto.InstalledID = manifest.installID()
		}
	}
	return nil
}

func downloadArmoryPackage(entry *armoryCatalogEntry, source armorySourceConfig) ([]byte, []byte, []byte, error) {
	if entry.archiveURL == "" || entry.signatureURL == "" {
		return nil, nil, nil, fmt.Errorf("package download metadata is unavailable; refresh and retry")
	}
	var signature []byte
	var err error
	if strings.HasPrefix(entry.signatureURL, "inline:") {
		signature, err = base64.StdEncoding.DecodeString(strings.TrimPrefix(entry.signatureURL, "inline:"))
		if err != nil {
			return nil, nil, nil, fmt.Errorf("decode package signature: %w", err)
		}
	} else {
		signature, err = armoryHTTPGet(entry.signatureURL, source, armorySignatureLimit, armoryMetadataTimeout, true)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("download package signature: %w", err)
		}
	}
	trusted, err := verifyArmorySignatureMetadata(signature, entry.dto.PublicKey)
	if err != nil {
		return nil, nil, nil, err
	}
	manifestBytes, err := decodeArmoryBase64(trusted, armoryManifestLimit)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("decode signed package manifest: %w", err)
	}
	archive, err := armoryHTTPGet(entry.archiveURL, source, armoryArchiveLimit, armoryDownloadTimeout, true)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("download package archive: %w", err)
	}
	if err := verifyArmoryArchive(entry.dto.PublicKey, archive, signature); err != nil {
		return nil, nil, nil, err
	}
	return signature, archive, manifestBytes, nil
}

func fetchArmoryIndex(source armorySourceConfig) ([]armoryCatalogEntry, []ArmoryBundle, error) {
	indexBytes, signatureBytes, err := fetchArmoryIndexPayload(source)
	if err != nil {
		return nil, nil, err
	}
	var pk minisign.PublicKey
	if err := pk.UnmarshalText([]byte(source.PublicKey)); err != nil {
		return nil, nil, fmt.Errorf("invalid armory public key: %w", err)
	}
	if !minisign.Verify(pk, indexBytes, signatureBytes) {
		return nil, nil, fmt.Errorf("armory index signature is invalid")
	}
	var index armoryIndexJSON
	if err := json.Unmarshal(indexBytes, &index); err != nil {
		return nil, nil, fmt.Errorf("parse armory index: %w", err)
	}
	sourceID := armorySourceID(source)
	entries := []armoryCatalogEntry{}
	seen := map[string]bool{}
	addPackage := func(pkg armoryIndexPackage, alias bool) error {
		name := strings.TrimSpace(pkg.Name)
		command := strings.TrimSpace(pkg.CommandName)
		if name == "" || command == "" {
			return fmt.Errorf("armory index contains an unnamed package")
		}
		if err := validateArmoryName(command); err != nil {
			return fmt.Errorf("invalid package command %q: %w", command, err)
		}
		if _, err := validateArmoryURL(pkg.RepoURL); err != nil {
			return err
		}
		publicKey, _, err := normalizeArmoryPublicKey(pkg.PublicKey)
		if err != nil {
			return err
		}
		kind := "extension"
		if alias {
			kind = "alias"
		}
		id := armoryPackageID(pkg.RepoURL, publicKey, source.Name, command)
		if seen[id] {
			return nil
		}
		seen[id] = true
		entries = append(entries, armoryCatalogEntry{dto: ArmoryPackage{
			ID:           id,
			SourceID:     sourceID,
			SourceName:   source.Name,
			Name:         name,
			CommandName:  command,
			CommandNames: []string{command},
			RepoURL:      pkg.RepoURL,
			PublicKey:    publicKey,
			Kind:         kind,
			Targets:      []ArmoryTarget{},
		}})
		return nil
	}
	for _, pkg := range index.Aliases {
		if err := addPackage(pkg, true); err != nil {
			continue
		}
	}
	for _, pkg := range index.Extensions {
		if err := addPackage(pkg, false); err != nil {
			continue
		}
	}
	bundles := make([]ArmoryBundle, 0, len(index.Bundles))
	for _, bundle := range index.Bundles {
		name := strings.TrimSpace(bundle.Name)
		if name == "" {
			continue
		}
		packages := make([]string, 0, len(bundle.Packages))
		for _, pkg := range bundle.Packages {
			if p := strings.TrimSpace(pkg); p != "" {
				packages = append(packages, p)
			}
		}
		bundles = append(bundles, ArmoryBundle{
			ID:         armoryBundleID(source.Name, name),
			SourceID:   sourceID,
			SourceName: source.Name,
			Name:       name,
			Packages:   packages,
		})
	}
	return entries, bundles, nil
}

func fetchArmoryIndexPayload(source armorySourceConfig) ([]byte, []byte, error) {
	repoURL, err := url.Parse(source.RepoURL)
	if err != nil {
		return nil, nil, err
	}
	if repoURL.Hostname() == "api.github.com" {
		var indexURL, sigURL string
		body, apiErr := armoryHTTPGet(source.RepoURL, source, armoryIndexLimit, armoryMetadataTimeout, false)
		if apiErr == nil {
			release, err := parseGitHubRelease(body)
			if err == nil {
				indexURL, sigURL, err = githubReleaseAssets(release, "armory.json", "armory.minisig")
				if err != nil {
					apiErr = err
				}
			} else {
				apiErr = err
			}
		}
		if apiErr != nil {
			// The unauthenticated GitHub API is rate limited aggressively. Resolve
			// the latest release through github.com's redirect and download the
			// signed assets directly instead.
			direct, err := githubRepoFromAPIURL(source.RepoURL)
			if err != nil {
				return nil, nil, apiErr
			}
			tag, err := githubLatestTag(direct, source)
			if err != nil {
				return nil, nil, apiErr
			}
			base := fmt.Sprintf("%s/releases/download/%s", direct, url.PathEscape(tag))
			indexURL = base + "/armory.json"
			sigURL = base + "/armory.minisig"
		}
		indexBytes, err := armoryHTTPGet(indexURL, source, armoryIndexLimit, armoryMetadataTimeout, false)
		if err != nil {
			return nil, nil, err
		}
		sigBytes, err := armoryHTTPGet(sigURL, source, armorySignatureLimit, armoryMetadataTimeout, true)
		if err != nil {
			return nil, nil, err
		}
		return indexBytes, sigBytes, nil
	}

	// Self-hosted armories return a base64 index and signature in one JSON
	// document, matching the Sliver console's default parser.
	body, err := armoryHTTPGet(source.RepoURL, source, armoryIndexLimit, armoryMetadataTimeout, false)
	if err != nil {
		return nil, nil, err
	}
	var wrapper armoryIndexResponse
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, nil, fmt.Errorf("parse armory index response: %w", err)
	}
	indexBytes, err := base64.StdEncoding.DecodeString(wrapper.ArmoryIndex)
	if err != nil {
		return nil, nil, fmt.Errorf("decode armory index: %w", err)
	}
	sigBytes, err := base64.StdEncoding.DecodeString(wrapper.Minisig)
	if err != nil {
		return nil, nil, fmt.Errorf("decode armory index signature: %w", err)
	}
	if len(indexBytes) > armoryIndexLimit || len(sigBytes) > armorySignatureLimit {
		return nil, nil, fmt.Errorf("armory index exceeds its size limit")
	}
	return indexBytes, sigBytes, nil
}

func fetchArmoryPackageMetadata(entry *armoryCatalogEntry, source armorySourceConfig) error {
	repoURL, err := url.Parse(entry.dto.RepoURL)
	if err != nil {
		return err
	}
	var sigURL, archiveURL string
	switch repoURL.Hostname() {
	case "github.com":
		tag, err := githubLatestTag(entry.dto.RepoURL, source)
		if err != nil {
			return err
		}
		base := strings.TrimSuffix(entry.dto.RepoURL, "/")
		if repoURL.Path == "" || repoURL.Path == "/" {
			return fmt.Errorf("invalid GitHub repository URL")
		}
		sigURL = fmt.Sprintf("%s/releases/download/%s/%s.minisig", base, url.PathEscape(tag), url.PathEscape(entry.dto.CommandName))
		archiveURL = fmt.Sprintf("%s/releases/download/%s/%s.tar.gz", base, url.PathEscape(tag), url.PathEscape(entry.dto.CommandName))
	case "api.github.com":
		body, err := armoryHTTPGet(entry.dto.RepoURL, source, armoryIndexLimit, armoryMetadataTimeout, false)
		if err != nil {
			return err
		}
		release, err := parseGitHubRelease(body)
		if err != nil {
			return err
		}
		sigURL, archiveURL, err = githubReleaseAssets(release, entry.dto.CommandName+".minisig", entry.dto.CommandName+".tar.gz")
		if err != nil {
			return err
		}
	default:
		body, err := armoryHTTPGet(entry.dto.RepoURL, source, armoryIndexLimit, armoryMetadataTimeout, false)
		if err != nil {
			return err
		}
		var wrapper armoryPackageResponse
		if err := json.Unmarshal(body, &wrapper); err != nil {
			return fmt.Errorf("parse package response: %w", err)
		}
		sigBytes, err := base64.StdEncoding.DecodeString(wrapper.Minisig)
		if err != nil || len(sigBytes) == 0 {
			return fmt.Errorf("package response has no signature")
		}
		sigURL = ""
		archiveURL = strings.TrimSpace(wrapper.TarGzURL)
		if _, err := validateArmoryURL(archiveURL); err != nil {
			return err
		}
		trusted, err := verifyArmorySignatureMetadata(sigBytes, entry.dto.PublicKey)
		if err != nil {
			return err
		}
		manifestBytes, err := decodeArmoryBase64(trusted, armoryManifestLimit)
		if err != nil {
			return err
		}
		manifest, err := parseArmoryManifest(manifestBytes, entry.dto.Kind == "alias")
		if err != nil {
			return err
		}
		if err := applyArmoryManifest(entry, manifest); err != nil {
			return err
		}
		entry.archiveURL = archiveURL
		// A self-hosted source returns the signature inline; keep it for install
		// by writing the signature bytes into the entry.
		entry.signatureURL = "inline:" + base64.StdEncoding.EncodeToString(sigBytes)
		return nil
	}

	sigBytes, err := armoryHTTPGet(sigURL, source, armorySignatureLimit, armoryMetadataTimeout, true)
	if err != nil {
		return fmt.Errorf("download package signature: %w", err)
	}
	trusted, err := verifyArmorySignatureMetadata(sigBytes, entry.dto.PublicKey)
	if err != nil {
		return err
	}
	manifestBytes, err := decodeArmoryBase64(trusted, armoryManifestLimit)
	if err != nil {
		return err
	}
	manifest, err := parseArmoryManifest(manifestBytes, entry.dto.Kind == "alias")
	if err != nil {
		return err
	}
	if err := applyArmoryManifest(entry, manifest); err != nil {
		return err
	}
	entry.signatureURL = sigURL
	entry.archiveURL = archiveURL
	return nil
}

func applyArmoryManifest(entry *armoryCatalogEntry, manifest *armoryManifest) error {
	if err := checkArmoryIdentity(entry, manifest); err != nil {
		return err
	}
	entry.manifest = manifest
	entry.dto.Kind = manifest.Kind
	entry.dto.Version = manifest.Version
	entry.dto.Description = manifest.Description
	entry.dto.OriginalAuthor = manifest.OriginalAuthor
	entry.dto.ExtensionAuthor = manifest.ExtensionAuthor
	entry.dto.Targets = manifest.Targets
	entry.dto.CommandNames = manifest.CommandNames
	if entry.dto.Name == "" {
		entry.dto.Name = manifest.Name
	}
	return nil
}

func checkArmoryIdentity(entry *armoryCatalogEntry, manifest *armoryManifest) error {
	if !containsString(manifest.CommandNames, entry.dto.CommandName) && manifest.DirectoryName != entry.dto.CommandName {
		return fmt.Errorf("signed package manifest does not match the selected package")
	}
	if entry.dto.Kind == "alias" && manifest.Kind != "alias" {
		return fmt.Errorf("armory package type does not match its index entry")
	}
	if entry.dto.Kind != "alias" && manifest.Kind == "alias" {
		return fmt.Errorf("armory package type does not match its index entry")
	}
	return nil
}

// --- Installed packages ------------------------------------------------------

func readInstalledArmory() ([]ArmoryInstalled, []string) {
	out := []ArmoryInstalled{}
	warnings := []string{}
	for _, category := range []string{"aliases", "extensions"} {
		base := filepath.Join(armoryClientRoot(), category)
		entries, err := os.ReadDir(base)
		if err != nil {
			if !os.IsNotExist(err) {
				warnings = append(warnings, fmt.Sprintf("read %s: %v", category, err))
			}
			continue
		}
		for _, item := range entries {
			if !item.IsDir() {
				continue
			}
			dir := filepath.Join(base, item.Name())
			manifestFile := "extension.json"
			isAlias := category == "aliases"
			if isAlias {
				manifestFile = "alias.json"
			}
			data, err := os.ReadFile(filepath.Join(dir, manifestFile))
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("skip %s/%s: %v", category, item.Name(), err))
				continue
			}
			manifest, err := parseArmoryManifest(data, isAlias)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("skip %s/%s: %v", category, item.Name(), err))
				continue
			}
			if manifest.DirectoryName != item.Name() {
				warnings = append(warnings, fmt.Sprintf("skip %s/%s: manifest name does not match directory", category, item.Name()))
				continue
			}
			out = append(out, ArmoryInstalled{
				ID:              manifest.installID(),
				Name:            manifest.Name,
				Directory:       manifest.DirectoryName,
				Kind:            manifest.Kind,
				Version:         manifest.Version,
				Description:     manifest.Description,
				OriginalAuthor:  manifest.OriginalAuthor,
				ExtensionAuthor: manifest.ExtensionAuthor,
				CommandNames:    manifest.CommandNames,
				Targets:         manifest.Targets,
				RepoURL:         manifest.RepoURL,
				InstallPath:     dir,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return armoryKindOrder(out[i].Kind) < armoryKindOrder(out[j].Kind)
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, warnings
}

func (item *ArmoryInstalled) dependencies() []string {
	// Installed manifests are re-read on demand for dependency checks.
	manifestPath := filepath.Join(item.InstallPath, "extension.json")
	if item.Kind == "alias" {
		manifestPath = filepath.Join(item.InstallPath, "alias.json")
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil
	}
	manifest, err := parseArmoryManifest(data, item.Kind == "alias")
	if err != nil {
		return nil
	}
	return manifest.Dependencies
}

func (item *ArmoryInstalled) pathCategory() string {
	if item.Kind == "alias" {
		return "aliases"
	}
	return "extensions"
}

func sameArmoryPackage(manifest *armoryManifest, installed *ArmoryInstalled) bool {
	if manifest == nil || installed == nil {
		return false
	}
	if manifest.Kind != installed.Kind || manifest.DirectoryName != installed.Directory {
		return false
	}
	if strings.TrimSpace(manifest.RepoURL) != "" && strings.TrimSpace(installed.RepoURL) != "" &&
		strings.TrimSuffix(manifest.RepoURL, "/") != strings.TrimSuffix(installed.RepoURL, "/") {
		return false
	}
	if len(manifest.CommandNames) != len(installed.CommandNames) {
		return false
	}
	left := append([]string(nil), manifest.CommandNames...)
	right := append([]string(nil), installed.CommandNames...)
	sort.Strings(left)
	sort.Strings(right)
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

// --- Manifest parsing --------------------------------------------------------

func parseArmoryManifest(data []byte, isAlias bool) (*armoryManifest, error) {
	if len(data) == 0 || len(data) > armoryManifestLimit {
		return nil, fmt.Errorf("armory manifest has an invalid size")
	}
	var raw armoryManifestRaw
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse armory manifest: %w", err)
	}
	commands := raw.Commands
	legacy := !isAlias && len(commands) == 0
	if len(commands) == 0 {
		commands = []armoryManifestCommandRaw{{
			CommandName: raw.CommandName,
			Help:        raw.Help,
			LongHelp:    raw.LongHelp,
			Entrypoint:  "",
			DependsOn:   raw.DependsOn,
			Files:       raw.Files,
		}}
	}
	if len(commands) > 1000 {
		return nil, fmt.Errorf("armory manifest has too many commands")
	}

	commandNames := []string{}
	targetSet := map[string]ArmoryTarget{}
	artifactSet := map[string]bool{}
	dependencies := map[string]bool{}
	isBOF := false
	description := ""
	for index, command := range commands {
		commandName := strings.TrimSpace(command.CommandName)
		if commandName == "" {
			return nil, fmt.Errorf("armory manifest contains an empty command name")
		}
		if err := validateArmoryName(commandName); err != nil {
			return nil, err
		}
		commandNames = append(commandNames, commandName)
		if index == 0 {
			description = strings.TrimSpace(command.Help)
		}
		if len(command.Files) == 0 {
			return nil, fmt.Errorf("armory manifest has no artifact files")
		}
		for _, file := range command.Files {
			osName := strings.TrimSpace(file.OS)
			archName := strings.TrimSpace(file.Arch)
			filePath := strings.TrimSpace(file.Path)
			if osName == "" || archName == "" || filePath == "" {
				return nil, fmt.Errorf("armory manifest has an invalid artifact")
			}
			safePath, err := safeArmoryFilePath(filePath, true)
			if err != nil {
				return nil, err
			}
			if safePath == "alias.json" || safePath == "extension.json" {
				return nil, fmt.Errorf("armory artifact conflicts with its manifest")
			}
			targetSet[osName+"/"+archName] = ArmoryTarget{OS: osName, Arch: archName}
			artifactSet[safePath] = true
			lower := strings.ToLower(safePath)
			if strings.HasSuffix(lower, ".o") || strings.HasSuffix(lower, ".obj") {
				isBOF = true
			}
		}
		if dependency := strings.TrimSpace(command.DependsOn); dependency != "" {
			if err := validateArmoryName(dependency); err != nil {
				return nil, err
			}
			dependencies[dependency] = true
		}
	}

	name := strings.TrimSpace(raw.Name)
	directoryName := ""
	if isAlias {
		directoryName = commandNames[0]
		if name == "" {
			name = commandNames[0]
		}
	} else if legacy {
		directoryName = commandNames[0]
		name = commandNames[0]
	} else {
		directoryName = strings.TrimSpace(raw.PackageName)
		if directoryName == "" {
			directoryName = name
		}
	}
	if name == "" {
		name = directoryName
	}
	if err := validateArmoryName(directoryName); err != nil {
		return nil, fmt.Errorf("invalid package directory: %w", err)
	}

	kind := "extension"
	if isAlias {
		kind = "alias"
	} else if isBOF {
		kind = "bof"
	}
	manifestFile := "extension.json"
	if isAlias {
		manifestFile = "alias.json"
	}
	originalAuthor := safeArmoryAuthor(raw.OriginalAuthor)
	extensionAuthor := ""
	if !isAlias {
		extensionAuthor = safeArmoryAuthor(raw.ExtensionAuthor)
	}
	targets := make([]ArmoryTarget, 0, len(targetSet))
	for _, target := range targetSet {
		targets = append(targets, target)
	}
	sort.Slice(targets, func(i, j int) bool {
		if targets[i].OS != targets[j].OS {
			return targets[i].OS < targets[j].OS
		}
		return targets[i].Arch < targets[j].Arch
	})
	artifacts := make([]string, 0, len(artifactSet))
	for artifact := range artifactSet {
		artifacts = append(artifacts, artifact)
	}
	sort.Strings(artifacts)
	dependencyList := make([]string, 0, len(dependencies))
	for dependency := range dependencies {
		dependencyList = append(dependencyList, dependency)
	}
	sort.Strings(dependencyList)

	return &armoryManifest{
		Name:            name,
		DirectoryName:   directoryName,
		CommandNames:    commandNames,
		Kind:            kind,
		Version:         strings.TrimSpace(raw.Version),
		Description:     description,
		OriginalAuthor:  originalAuthor,
		ExtensionAuthor: extensionAuthor,
		RepoURL:         strings.TrimSpace(raw.RepoURL),
		Dependencies:    dependencyList,
		ArtifactPaths:   artifacts,
		Targets:         targets,
		ManifestFile:    manifestFile,
	}, nil
}

func (manifest *armoryManifest) installID() string {
	category := "extensions"
	if manifest.Kind == "alias" {
		category = "aliases"
	}
	return category + "/" + manifest.DirectoryName
}

func (manifest *armoryManifest) pathCategory() string {
	if manifest.Kind == "alias" {
		return "aliases"
	}
	return "extensions"
}

// --- Signature helpers -------------------------------------------------------

func normalizeArmoryPublicKey(text string) (string, []byte, error) {
	lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n"), "\n")
	value := ""
	if len(lines) == 1 {
		value = strings.TrimSpace(lines[0])
	} else if len(lines) == 2 && strings.HasPrefix(lines[0], "untrusted comment: ") {
		value = strings.TrimSpace(lines[1])
	}
	decoded, err := decodeArmoryBase64(value, 42)
	if err != nil || len(decoded) != 42 {
		return "", nil, fmt.Errorf("invalid armory public key")
	}
	if string(decoded[:2]) != "Ed" {
		return "", nil, fmt.Errorf("unsupported armory public key")
	}
	return value, decoded, nil
}

func verifyArmorySignatureMetadata(signature []byte, publicKey string) (string, error) {
	_, keyBytes, err := normalizeArmoryPublicKey(publicKey)
	if err != nil {
		return "", err
	}
	text := strings.ReplaceAll(string(signature), "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	if strings.ContainsAny(text, "\r\x00") {
		return "", fmt.Errorf("invalid armory signature")
	}
	lines := strings.Split(text, "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[0], "untrusted comment: ") || !strings.HasPrefix(lines[2], "trusted comment: ") {
		return "", fmt.Errorf("invalid armory signature")
	}
	sigBytes, err := decodeArmoryBase64(lines[1], 74)
	if err != nil || len(sigBytes) != 74 {
		return "", fmt.Errorf("invalid armory signature")
	}
	commentSig, err := decodeArmoryBase64(lines[3], 64)
	if err != nil || len(commentSig) != 64 {
		return "", fmt.Errorf("invalid armory signature")
	}
	algorithm := string(sigBytes[:2])
	if algorithm != "Ed" && algorithm != "ED" {
		return "", fmt.Errorf("unsupported armory signature algorithm")
	}
	if subtle.ConstantTimeCompare(keyBytes[2:10], sigBytes[2:10]) != 1 {
		return "", fmt.Errorf("armory signature uses an untrusted key")
	}
	trustedComment := strings.TrimPrefix(lines[2], "trusted comment: ")
	message := append(append([]byte{}, sigBytes[10:]...), []byte(trustedComment)...)
	if !ed25519.Verify(ed25519.PublicKey(keyBytes[10:]), message, commentSig) {
		return "", fmt.Errorf("armory trusted manifest signature is invalid")
	}
	return trustedComment, nil
}

func verifyArmoryArchive(publicKey string, archive, signature []byte) error {
	var pk minisign.PublicKey
	if err := pk.UnmarshalText([]byte(publicKey)); err != nil {
		return fmt.Errorf("invalid armory public key: %w", err)
	}
	if !minisign.Verify(pk, archive, signature) {
		return fmt.Errorf("armory package signature is invalid")
	}
	return nil
}

func decodeArmoryBase64(value string, limit int) ([]byte, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > base64.StdEncoding.EncodedLen(limit) {
		return nil, fmt.Errorf("invalid armory base64 data")
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(decoded) > limit {
		return nil, fmt.Errorf("invalid armory base64 data")
	}
	return decoded, nil
}

// --- HTTP --------------------------------------------------------------------

func armoryHTTPGet(rawURL string, source armorySourceConfig, limit int64, timeout time.Duration, binary bool) ([]byte, error) {
	current, err := validateArmoryURL(rawURL)
	if err != nil {
		return nil, err
	}
	sourceOrigin := ""
	if parsed, err := url.Parse(source.RepoURL); err == nil {
		sourceOrigin = parsed.Scheme + "://" + parsed.Host
	}
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	for redirects := 0; redirects <= 6; redirects++ {
		req, err := http.NewRequest(http.MethodGet, current, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "Sliver-GUI-Armory")
		if binary {
			req.Header.Set("Accept", "application/octet-stream")
		} else {
			req.Header.Set("Accept", "application/json")
		}
		parsed, _ := url.Parse(current)
		currentOrigin := parsed.Scheme + "://" + parsed.Host
		if source.Authorization != "" && sourceOrigin != "" &&
			currentOrigin == sourceOrigin && parsed.Hostname() != "github.com" {
			req.Header.Set("Authorization", source.Authorization)
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			location := resp.Header.Get("Location")
			resp.Body.Close()
			if location == "" {
				return nil, fmt.Errorf("armory download has an invalid redirect")
			}
			next, err := url.Parse(location)
			if err != nil {
				return nil, fmt.Errorf("armory download has an invalid redirect")
			}
			next = parsed.ResolveReference(next)
			nextURL, err := validateArmoryURL(next.String())
			if err != nil {
				return nil, err
			}
			if parsed.Scheme == "https" && !strings.HasPrefix(nextURL, "https://") {
				return nil, fmt.Errorf("armory download attempted an insecure redirect")
			}
			current = nextURL
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			if resp.StatusCode == http.StatusForbidden && strings.Contains(parsed.Hostname(), "github") {
				return nil, fmt.Errorf("GitHub API rate limit reached; try again later")
			}
			return nil, fmt.Errorf("armory download returned HTTP %d", resp.StatusCode)
		}
		if resp.ContentLength > limit {
			resp.Body.Close()
			return nil, fmt.Errorf("armory download exceeds its size limit")
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if int64(len(data)) > limit {
			return nil, fmt.Errorf("armory download exceeds its size limit")
		}
		return data, nil
	}
	return nil, fmt.Errorf("too many armory redirects")
}

func githubLatestTag(repoURL string, source armorySourceConfig) (string, error) {
	parsed, err := url.Parse(repoURL)
	if err != nil || parsed.Hostname() != "github.com" {
		return "", fmt.Errorf("invalid GitHub repository URL")
	}
	latest := "https://github.com" + strings.TrimSuffix(parsed.Path, "/") + "/releases/latest"
	client := &http.Client{
		Timeout: armoryMetadataTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest(http.MethodGet, latest, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Sliver-GUI-Armory")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return "", fmt.Errorf("GitHub latest Armory release is unavailable")
	}
	location := resp.Header.Get("Location")
	if location == "" {
		return "", fmt.Errorf("GitHub latest Armory release is unavailable")
	}
	// Resolve relative locations and extract the tag from /releases/tag/<tag>.
	next, err := url.Parse(location)
	if err != nil {
		return "", err
	}
	resolved := parsed.ResolveReference(next)
	if resolved.Hostname() != "github.com" || !strings.Contains(resolved.Path, "/releases/tag/") {
		return "", fmt.Errorf("GitHub returned an invalid release redirect")
	}
	parts := strings.Split(resolved.Path, "/releases/tag/")
	tag := parts[len(parts)-1]
	if tag == "" || strings.Contains(tag, "/") {
		return "", fmt.Errorf("GitHub returned an invalid release tag")
	}
	_ = source
	return tag, nil
}

func githubRepoFromAPIURL(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Hostname() != "api.github.com" {
		return "", fmt.Errorf("invalid GitHub API URL")
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	// /repos/{owner}/{repo}/releases[/latest]
	if len(parts) < 4 || parts[0] != "repos" {
		return "", fmt.Errorf("invalid GitHub API URL")
	}
	return "https://github.com/" + parts[1] + "/" + parts[2], nil
}

func parseGitHubRelease(body []byte) (*githubRelease, error) {
	var releases []githubRelease
	if err := json.Unmarshal(body, &releases); err == nil && len(releases) > 0 {
		return &releases[0], nil
	}
	var release githubRelease
	if err := json.Unmarshal(body, &release); err == nil && len(release.Assets) > 0 {
		return &release, nil
	}
	return nil, fmt.Errorf("GitHub release has no Armory assets")
}

func githubReleaseAssets(release *githubRelease, names ...string) (string, string, error) {
	find := func(name string) (string, bool) {
		var result string
		count := 0
		for _, asset := range release.Assets {
			if asset.Name != name {
				continue
			}
			count++
			if asset.BrowserDownloadURL != "" {
				result = asset.BrowserDownloadURL
			} else {
				result = asset.URL
			}
		}
		return result, count == 1 && result != ""
	}
	if release == nil || len(names) != 2 {
		return "", "", fmt.Errorf("GitHub release is missing Armory assets")
	}
	first, ok := find(names[0])
	if !ok {
		return "", "", fmt.Errorf("GitHub release is missing a unique %s asset", names[0])
	}
	second, ok := find(names[1])
	if !ok {
		return "", "", fmt.Errorf("GitHub release is missing a unique %s asset", names[1])
	}
	return first, second, nil
}

// --- Archive extraction ------------------------------------------------------

func extractArmoryArchive(data []byte, dest string, manifest *armoryManifest) error {
	if len(data) == 0 || len(data) > armoryArchiveLimit {
		return fmt.Errorf("armory archive has an invalid size")
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fmt.Errorf("create install directory: %w", err)
	}
	required := map[string]bool{manifest.ManifestFile: true}
	for _, artifact := range manifest.ArtifactPaths {
		required[artifact] = true
	}
	found := map[string]bool{}
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("open armory archive: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var total int64
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read armory archive: %w", err)
		}
		name := strings.TrimPrefix(header.Name, "./")
		name = strings.TrimSuffix(name, "/")
		if name == "" {
			continue
		}
		safeName, err := safeArmoryFilePath(name, false)
		if err != nil {
			return err
		}
		if !required[safeName] {
			// Do not install files the signed manifest did not declare.
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(safeName))
		if !pathInside(dest, target) {
			return fmt.Errorf("unsafe armory archive path: %s", safeName)
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if header.Size < 0 || header.Size > armoryUnpackedFileLimit {
				return fmt.Errorf("armory archive file exceeds its size limit")
			}
			total += header.Size
			if total > armoryUnpackedLimit {
				return fmt.Errorf("armory archive exceeds its unpacked size limit")
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return err
			}
			written, copyErr := io.CopyN(file, tr, header.Size)
			closeErr := file.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			if written != header.Size {
				return fmt.Errorf("armory archive is truncated")
			}
			found[safeName] = true
		default:
			return fmt.Errorf("armory archive contains an unsupported entry: %s", safeName)
		}
	}
	for name := range required {
		if !found[name] {
			return fmt.Errorf("armory archive is missing required file: %s", name)
		}
	}
	return nil
}

// --- Cache -------------------------------------------------------------------

func armoryCachePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".sliver-gui", "armory-cache.json")
}

func armorySourceFingerprint(sources []armorySourceConfig) []string {
	out := make([]string, 0, len(sources))
	for _, source := range sources {
		state := "0"
		if source.Enabled {
			state = "1"
		}
		out = append(out, armorySourceID(source)+":"+state)
	}
	sort.Strings(out)
	return out
}

func sameStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func (a *App) loadArmoryCacheLocked(sources []armorySourceConfig) bool {
	path := armoryCachePath()
	if path == "" {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var cache armoryCacheFile
	if err := json.Unmarshal(data, &cache); err != nil || cache.Version != armoryCacheVersion {
		return false
	}
	if !sameStrings(cache.SourceIDs, armorySourceFingerprint(sources)) {
		return false
	}
	refreshed, err := time.Parse(time.RFC3339, cache.RefreshedAt)
	if err != nil {
		return false
	}
	ttl := armoryCacheTTL
	if len(cache.SourceErrors) > 0 {
		ttl = armoryCacheErrorTTL
	}
	for _, pkg := range cache.Packages {
		if pkg.DTO.Error != "" {
			ttl = armoryCacheErrorTTL
			break
		}
	}
	if time.Since(refreshed) > ttl {
		return false
	}
	catalog := make([]armoryCatalogEntry, 0, len(cache.Packages))
	for _, pkg := range cache.Packages {
		catalog = append(catalog, armoryCatalogEntry{
			dto: pkg.DTO, manifest: pkg.Manifest,
			archiveURL: pkg.ArchiveURL, signatureURL: pkg.SignatureURL,
		})
	}
	a.armoryCatalog = catalog
	a.armoryBundles = cache.Bundles
	a.armorySourceErrs = cache.SourceErrors
	if a.armorySourceErrs == nil {
		a.armorySourceErrs = map[string]string{}
	}
	a.armoryRefreshedAt = cache.RefreshedAt
	return true
}

func (a *App) saveArmoryCacheLocked(sources []armorySourceConfig) {
	path := armoryCachePath()
	if path == "" {
		return
	}
	cache := armoryCacheFile{
		Version:      armoryCacheVersion,
		SourceIDs:    armorySourceFingerprint(sources),
		RefreshedAt:  a.armoryRefreshedAt,
		Packages:     make([]armoryCachePackage, 0, len(a.armoryCatalog)),
		Bundles:      a.armoryBundles,
		SourceErrors: a.armorySourceErrs,
	}
	for _, entry := range a.armoryCatalog {
		cache.Packages = append(cache.Packages, armoryCachePackage{
			DTO: entry.dto, Manifest: entry.manifest,
			ArchiveURL: entry.archiveURL, SignatureURL: entry.signatureURL,
		})
	}
	data, err := json.Marshal(cache)
	if err != nil {
		return
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	temp, err := os.CreateTemp(dir, ".armory-cache-*.tmp")
	if err != nil {
		return
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return
	}
	if err := temp.Close(); err != nil {
		return
	}
	_ = os.Rename(tempName, path)
}

// --- Sources/config ----------------------------------------------------------

func armoryClientRoot() string {
	if override := strings.TrimSpace(os.Getenv("SLIVER_CLIENT_ROOT_DIR")); override != "" {
		return override
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".sliver-client")
	}
	return filepath.Join(home, ".sliver-client")
}

func readArmorySources() ([]armorySourceConfig, error) {
	configPath := filepath.Join(armoryClientRoot(), "armories.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []armorySourceConfig{armoryDefaultSource()}, nil
		}
		return nil, err
	}
	var raw []armorySourceConfig
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid console armories.json configuration: %w", err)
	}
	if len(raw) > 64 {
		return nil, fmt.Errorf("invalid console armories.json configuration")
	}
	sources := make([]armorySourceConfig, 0, len(raw)+1)
	seenNames := map[string]bool{}
	seenKeys := map[string]bool{}
	for _, source := range raw {
		if source.Name == defaultArmoryName {
			continue
		}
		name := strings.TrimSpace(source.Name)
		if name == "" {
			return nil, fmt.Errorf("invalid armory source name")
		}
		if seenNames[name] {
			return nil, fmt.Errorf("duplicate armory source name %q", name)
		}
		publicKey, _, err := normalizeArmoryPublicKey(source.PublicKey)
		if err != nil {
			return nil, err
		}
		if seenKeys[publicKey] {
			return nil, fmt.Errorf("duplicate armory public key")
		}
		repoURL, err := validateArmoryURL(source.RepoURL)
		if err != nil {
			return nil, err
		}
		source.Name = name
		source.PublicKey = publicKey
		source.RepoURL = repoURL
		seenNames[name] = true
		seenKeys[publicKey] = true
		sources = append(sources, source)
	}
	// The official Default armory is pinned and always enabled.
	sources = append(sources, armoryDefaultSource())
	return sources, nil
}

func writeArmorySources(sources []armorySourceConfig) error {
	root := armoryClientRoot()
	if err := ensureArmoryDirectory(root, true); err != nil {
		return err
	}
	// Preserve the pinned Default entry in the shared console config. The CLI
	// only restores Default when it is explicitly present in armories.json.
	ordered := make([]armorySourceConfig, 0, len(sources)+1)
	for _, source := range sources {
		if source.Name != defaultArmoryName {
			ordered = append(ordered, source)
		}
	}
	ordered = append(ordered, armoryDefaultSource())
	data, err := json.MarshalIndent(ordered, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	temp, err := os.CreateTemp(root, ".armories-*.tmp")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return replaceFile(tempName, filepath.Join(root, "armories.json"))
}

func armoryDefaultSource() armorySourceConfig {
	return armorySourceConfig{
		PublicKey: defaultArmoryPublicKey,
		RepoURL:   defaultArmoryRepoURL,
		Name:      defaultArmoryName,
		Enabled:   true,
	}
}

func armorySourceDTO(source armorySourceConfig, errText string) ArmorySource {
	return ArmorySource{
		ID:                      armorySourceID(source),
		Name:                    source.Name,
		RepoURL:                 source.RepoURL,
		PublicKey:               source.PublicKey,
		Enabled:                 source.Enabled,
		HasAuthorization:        source.Authorization != "",
		HasAuthorizationCommand: source.AuthorizationCmd != "",
		Error:                   errText,
	}
}

func armorySourceID(source armorySourceConfig) string {
	return armoryPackageID(source.RepoURL, source.PublicKey, source.Name, "")
}

func armoryPackageID(repoURL, publicKey, sourceName, commandName string) string {
	sum := sha256.Sum256([]byte(repoURL + publicKey + sourceName + commandName))
	return hex.EncodeToString(sum[:16])
}

func armoryBundleID(sourceName, bundleName string) string {
	sum := sha256.Sum256([]byte("bundle:" + sourceName + ":" + bundleName))
	return hex.EncodeToString(sum[:16])
}

func sourceByID(sources []armorySourceConfig, id string) (armorySourceConfig, bool) {
	for _, source := range sources {
		if armorySourceID(source) == id {
			return source, true
		}
	}
	return armorySourceConfig{}, false
}

// --- Validation --------------------------------------------------------------

func validateArmoryURL(value string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") ||
		parsed.User != nil || parsed.Fragment != "" {
		return "", fmt.Errorf("armory URLs must use HTTP or HTTPS without embedded credentials or fragments")
	}
	return parsed.String(), nil
}

func validateArmoryName(value string) error {
	if value == "" || len(value) > 180 || strings.HasPrefix(value, ".") {
		return fmt.Errorf("unsafe armory package name %q", value)
	}
	normalized, err := safeArmoryFilePath(value, false)
	if err != nil || normalized != value || strings.Contains(normalized, "/") {
		return fmt.Errorf("unsafe armory package name %q", value)
	}
	return nil
}

func safeArmoryFilePath(value string, manifest bool) (string, error) {
	if value == "" || len(value) > 1024 || strings.ContainsAny(value, "\x00\r\n\t\\:") {
		return "", fmt.Errorf("unsafe armory file path")
	}
	normalized := value
	if manifest && strings.HasPrefix(normalized, "/") && !strings.HasPrefix(normalized, "//") {
		normalized = strings.TrimPrefix(normalized, "/")
	}
	for strings.HasPrefix(normalized, "./") {
		normalized = strings.TrimPrefix(normalized, "./")
	}
	normalized = strings.TrimSuffix(normalized, "/")
	segments := strings.Split(normalized, "/")
	if normalized == "" {
		return "", fmt.Errorf("unsafe armory file path")
	}
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." || strings.HasSuffix(segment, ".") ||
			strings.HasSuffix(segment, " ") || strings.ContainsAny(segment, "<>\"|?*") {
			return "", fmt.Errorf("unsafe armory file path")
		}
		lower := strings.ToLower(segment)
		base := strings.SplitN(lower, ".", 2)[0]
		switch base {
		case "con", "prn", "aux", "nul", "com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9",
			"lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9":
			return "", fmt.Errorf("unsafe armory file path")
		}
	}
	return normalized, nil
}

func safeArmoryAuthor(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 4096 || strings.ContainsAny(value, "\x00\r\n\t") {
		return ""
	}
	return value
}

func ensureArmoryDirectory(path string, create bool) error {
	if create {
		if err := os.MkdirAll(path, 0o755); err != nil {
			return err
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("armory directories must be real directories, not symbolic links")
	}
	return nil
}

func replaceFile(temp, destination string) error {
	if err := os.Rename(temp, destination); err == nil {
		return nil
	}
	if err := os.Remove(destination); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Rename(temp, destination)
}

func pathInside(root, target string) bool {
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(target))
	if err != nil || rel == "." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || rel == ".." {
		return false
	}
	return true
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func armoryKindOrder(kind string) int {
	switch kind {
	case "alias":
		return 0
	case "bof":
		return 1
	default:
		return 2
	}
}

func armoryVersionNewer(candidate, installed string) bool {
	left := strings.TrimPrefix(strings.TrimSpace(candidate), "v")
	right := strings.TrimPrefix(strings.TrimSpace(installed), "v")
	if left == "" || right == "" {
		return false
	}
	if left == right {
		return false
	}
	split := func(value string) ([]string, string) {
		pre := ""
		if index := strings.IndexAny(value, "-+"); index >= 0 {
			if value[index] == '-' {
				pre = value[index+1:]
			}
			value = value[:index]
		}
		return strings.Split(value, "."), pre
	}
	leftParts, leftPre := split(left)
	rightParts, rightPre := split(right)
	numeric := func(parts []string) bool {
		for _, part := range parts {
			if part == "" {
				return false
			}
			for _, r := range part {
				if r < '0' || r > '9' {
					return false
				}
			}
		}
		return true
	}
	if !numeric(leftParts) || !numeric(rightParts) {
		return left > right
	}
	for i := 0; i < len(leftParts) || i < len(rightParts); i++ {
		var l, r int
		if i < len(leftParts) {
			fmt.Sscanf(leftParts[i], "%d", &l)
		}
		if i < len(rightParts) {
			fmt.Sscanf(rightParts[i], "%d", &r)
		}
		if l != r {
			return l > r
		}
	}
	if leftPre == "" && rightPre != "" {
		return true
	}
	if leftPre != "" && rightPre == "" {
		return false
	}
	return leftPre > rightPre
}

// extractTarGz extracts an extension archive for the local-install flow. Armory
// installs use extractArmoryArchive, which additionally enforces the signed
// manifest's file list.
func extractTarGz(r io.Reader, destDir string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("gzip reader: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var total int64
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar read: %w", err)
		}
		target := filepath.Join(destDir, filepath.FromSlash(header.Name))
		if !pathInside(destDir, target) && filepath.Clean(target) != filepath.Clean(destDir) {
			return fmt.Errorf("zip-slip detected: %s", header.Name)
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return fmt.Errorf("mkdir %s: %w", target, err)
			}
		case tar.TypeReg, tar.TypeRegA:
			if header.Size < 0 || header.Size > 100<<20 {
				return fmt.Errorf("extension file exceeds its size limit")
			}
			total += header.Size
			if total > 512<<20 {
				return fmt.Errorf("extension archive exceeds its size limit")
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return fmt.Errorf("mkdir parent %s: %w", target, err)
			}
			file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return fmt.Errorf("create %s: %w", target, err)
			}
			_, copyErr := io.CopyN(file, tr, header.Size)
			closeErr := file.Close()
			if copyErr != nil {
				return fmt.Errorf("write %s: %w", target, copyErr)
			}
			if closeErr != nil {
				return closeErr
			}
		default:
			return fmt.Errorf("extension archive contains unsupported entry: %s", header.Name)
		}
	}
	return nil
}
