package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func geoIPTestApp(t *testing.T) *App {
	t.Helper()
	home := t.TempDir()
	// os.UserHomeDir reads HOME on Unix and USERPROFILE on Windows; isolate both
	// so tests never touch a real ~/.sliver-gui/geoip.json.
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv(geoIPEnvVar, "")
	return &App{}
}

func writeGeoIPFile(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGeoIPStatusPrecedence(t *testing.T) {
	app := geoIPTestApp(t)

	status := app.GeoIPStatus()
	if status.Configured || status.Available {
		t.Fatalf("unconfigured status = %+v, want neither configured nor available", status)
	}
	if status.Source != "none" || status.Error != "" {
		t.Fatalf("unconfigured status = %+v, want source none and no error", status)
	}

	savedPath := filepath.Join(t.TempDir(), "saved.mmdb")
	if err := saveGeoIPConfig(savedPath); err != nil {
		t.Fatal(err)
	}
	status = app.GeoIPStatus()
	if !status.Configured || status.Available {
		t.Fatalf("saved status = %+v, want configured but unavailable", status)
	}
	if status.Source != "saved" || status.Path != savedPath {
		t.Fatalf("saved status = %+v, want source saved and path %q", status, savedPath)
	}
	if !strings.Contains(status.Error, savedPath) {
		t.Fatalf("saved status error = %q, want the missing path", status.Error)
	}

	envPath := filepath.Join(t.TempDir(), "env.mmdb")
	t.Setenv(geoIPEnvVar, envPath)
	status = app.GeoIPStatus()
	if status.Source != "environment" || status.Path != envPath {
		t.Fatalf("environment status = %+v, want environment path %q", status, envPath)
	}
	if !status.Configured {
		t.Fatalf("environment status = %+v, want configured", status)
	}
}

func TestSaveGeoIPConfigPermissions(t *testing.T) {
	geoIPTestApp(t)
	configPath := geoIPConfigPath()
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatal(err)
	}
	// Simulate a permissive file from an older build; saving must tighten it.
	if err := os.WriteFile(configPath, []byte(`{"path":"old"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	wantPath := filepath.Join(t.TempDir(), "GeoLite2-City.mmdb")
	if err := saveGeoIPConfig(wantPath); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(configPath)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("geoip.json mode = %o, want 600", perm)
		}
		dirInfo, err := os.Stat(filepath.Dir(configPath))
		if err != nil {
			t.Fatal(err)
		}
		if perm := dirInfo.Mode().Perm(); perm != 0o700 {
			t.Fatalf("config dir mode = %o, want 700", perm)
		}
	}
	gotPath, err := readGeoIPConfig()
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != wantPath {
		t.Fatalf("persisted path = %q, want %q", gotPath, wantPath)
	}
}

func TestGeoIPStatusInvalidDatabase(t *testing.T) {
	app := geoIPTestApp(t)
	badPath := writeGeoIPFile(t, "bad.mmdb", "this is not a maxmind database")
	t.Setenv(geoIPEnvVar, badPath)

	status := app.GeoIPStatus()
	if !status.Configured || status.Available {
		t.Fatalf("invalid status = %+v, want configured but unavailable", status)
	}
	if status.Error == "" || !strings.Contains(status.Error, badPath) {
		t.Fatalf("invalid status error = %q, want actionable path error", status.Error)
	}
	if status.DatabaseType != "" || status.BuildTime != "" {
		t.Fatalf("invalid status metadata = %+v, want empty", status)
	}

	_, err := app.LookupIPLocation("8.8.8.8")
	if err == nil || !strings.Contains(err.Error(), "valid MaxMind") {
		t.Fatalf("lookup error = %v, want invalid database guidance", err)
	}
}

func TestGeoIPStatusCorruptConfig(t *testing.T) {
	app := geoIPTestApp(t)
	if err := os.MkdirAll(filepath.Dir(geoIPConfigPath()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(geoIPConfigPath(), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	status := app.GeoIPStatus()
	if status.Configured || status.Source != "none" {
		t.Fatalf("corrupt config status = %+v, want unconfigured", status)
	}
	if !strings.Contains(status.Error, "could not be read") {
		t.Fatalf("corrupt config error = %q, want read guidance", status.Error)
	}

	// The lookup path must surface the corrupt-config diagnosis instead of the
	// generic "no database configured" message.
	_, err := app.LookupIPLocation("8.8.8.8")
	if err == nil || !strings.Contains(err.Error(), "could not be read") {
		t.Fatalf("lookup error = %v, want corrupt-config guidance", err)
	}
	if strings.Contains(err.Error(), "No GeoIP database is configured") {
		t.Fatalf("lookup error = %v, masked the config diagnosis", err)
	}
}

func TestLookupIPLocationClassifiesSpecialRangesWithoutDatabase(t *testing.T) {
	app := &App{}
	tests := []struct {
		ip   string
		kind string
	}{
		{"10.0.0.1", geoIPKindPrivate},
		{"172.16.5.4", geoIPKindPrivate},
		{"192.168.1.10", geoIPKindPrivate},
		{"fd00::1", geoIPKindPrivate},
		{"127.0.0.1", geoIPKindLoopback},
		{"::1", geoIPKindLoopback},
		{"169.254.10.20", geoIPKindLinkLocal},
		{"fe80::1", geoIPKindLinkLocal},
		{"fe80::1%eth0", geoIPKindLinkLocal},
		{"fe80::1%en0", geoIPKindLinkLocal},
		{"224.0.0.251", geoIPKindMulticast},
		{"ff02::1", geoIPKindMulticast},
		{"0.0.0.0", geoIPKindUnspecified},
		{"::", geoIPKindUnspecified},
		{"::ffff:10.1.2.3", geoIPKindPrivate},
	}
	for _, test := range tests {
		t.Run(test.ip, func(t *testing.T) {
			location, err := app.LookupIPLocation(test.ip)
			if err != nil {
				t.Fatalf("LookupIPLocation(%q) error = %v", test.ip, err)
			}
			if location.Kind != test.kind {
				t.Fatalf("LookupIPLocation(%q).Kind = %q, want %q", test.ip, location.Kind, test.kind)
			}
			if location.Found || location.Country != "" || location.City != "" {
				t.Fatalf("special-range location = %+v, want only ip/kind", location)
			}
			if strings.Contains(location.IP, "%") {
				t.Fatalf("location IP = %q, want the IPv6 zone stripped", location.IP)
			}
		})
	}
}

func TestLookupIPLocationRejectsMalformedAddresses(t *testing.T) {
	app := &App{}
	for _, raw := range []string{"", "   ", "not-an-ip", "999.1.2.3", "1.2.3", "fe80::zz"} {
		if _, err := app.LookupIPLocation(raw); err == nil {
			t.Errorf("LookupIPLocation(%q) accepted a malformed address", raw)
		}
	}
}

func TestLookupIPLocationRequiresConfiguredDatabase(t *testing.T) {
	app := geoIPTestApp(t)

	_, err := app.LookupIPLocation("8.8.8.8")
	if err == nil || !strings.Contains(err.Error(), "No GeoIP database is configured") {
		t.Fatalf("lookup error = %v, want setup guidance", err)
	}

	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	_, err = app.LookupIPLocation("2001:4860:4860::8888")
	if err == nil || !strings.Contains(err.Error(), "尚未配置 GeoIP 数据库") {
		t.Fatalf("localized lookup error = %v, want Chinese setup guidance", err)
	}
}

func TestChooseGeoIPDatabaseRejectsInvalidSelection(t *testing.T) {
	app := geoIPTestApp(t)
	badPath := writeGeoIPFile(t, "bad.mmdb", "not an mmdb")
	var gotOptions wailsruntime.OpenDialogOptions
	app.openFileDialog = func(options wailsruntime.OpenDialogOptions) (string, error) {
		gotOptions = options
		return badPath, nil
	}

	if _, err := app.ChooseGeoIPDatabase(); err == nil || !strings.Contains(err.Error(), "valid MaxMind") {
		t.Fatalf("ChooseGeoIPDatabase() error = %v, want invalid database guidance", err)
	}
	if gotOptions.Title != "Select GeoIP database (.mmdb)" {
		t.Fatalf("dialog title = %q, want English title", gotOptions.Title)
	}
	if len(gotOptions.Filters) != 1 || gotOptions.Filters[0].Pattern != "*.mmdb" {
		t.Fatalf("dialog filters = %+v, want *.mmdb", gotOptions.Filters)
	}
	if _, err := os.Stat(geoIPConfigPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid selection wrote geoip.json (stat err = %v)", err)
	}

	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	app.openFileDialog = func(options wailsruntime.OpenDialogOptions) (string, error) {
		gotOptions = options
		return badPath, nil
	}
	if _, err := app.ChooseGeoIPDatabase(); err == nil || !strings.Contains(err.Error(), "有效的 MaxMind") {
		t.Fatalf("localized ChooseGeoIPDatabase() error = %v, want Chinese guidance", err)
	}
	if gotOptions.Title != "选择 GeoIP 数据库（.mmdb）" {
		t.Fatalf("dialog title = %q, want Chinese title", gotOptions.Title)
	}
}

func TestChooseGeoIPDatabaseRejectsEnvironmentOverride(t *testing.T) {
	app := geoIPTestApp(t)
	t.Setenv(geoIPEnvVar, filepath.Join(t.TempDir(), "env.mmdb"))
	openedDialog := false
	app.openFileDialog = func(wailsruntime.OpenDialogOptions) (string, error) {
		openedDialog = true
		return "", nil
	}

	_, err := app.ChooseGeoIPDatabase()
	if err == nil || !strings.Contains(err.Error(), "SLIVER_GUI_GEOIP_DB") || !strings.Contains(err.Error(), "would not take effect") {
		t.Fatalf("ChooseGeoIPDatabase() error = %v, want environment override guidance", err)
	}
	if openedDialog {
		t.Fatal("ChooseGeoIPDatabase() opened a picker while the environment variable overrides it")
	}
	if _, err := os.Stat(geoIPConfigPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("environment override wrote geoip.json (stat err = %v)", err)
	}

	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	_, err = app.ChooseGeoIPDatabase()
	if err == nil || !strings.Contains(err.Error(), "SLIVER_GUI_GEOIP_DB") || !strings.Contains(err.Error(), "新选择不会生效") {
		t.Fatalf("localized ChooseGeoIPDatabase() error = %v, want Chinese override guidance", err)
	}
}

func TestChooseGeoIPDatabaseCancel(t *testing.T) {
	app := geoIPTestApp(t)
	app.openFileDialog = func(wailsruntime.OpenDialogOptions) (string, error) {
		return "", nil
	}
	if _, err := app.ChooseGeoIPDatabase(); err == nil || !strings.Contains(err.Error(), "canceled") {
		t.Fatalf("ChooseGeoIPDatabase() cancel error = %v, want cancellation", err)
	}
	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ChooseGeoIPDatabase(); err == nil || !strings.Contains(err.Error(), "已取消") {
		t.Fatalf("localized ChooseGeoIPDatabase() cancel error = %v, want Chinese cancellation", err)
	}
}

func TestPopulateGeoIPLocationCoordinates(t *testing.T) {
	countryOnly := geoIPRecord{}
	countryOnly.Country.IsoCode = "DE"
	countryOnly.Country.Names = map[string]string{"en": "Germany"}
	if !geoIPRecordFound(countryOnly) {
		t.Fatal("country-only record was not considered found")
	}
	var countryLocation GeoIPLocation
	populateGeoIPLocation(&countryLocation, countryOnly, "en")
	if countryLocation.Country != "Germany" {
		t.Fatalf("country = %q, want Germany", countryLocation.Country)
	}
	if countryLocation.Latitude != nil || countryLocation.Longitude != nil {
		t.Fatalf("country-only coordinates = %v,%v, want unknown (nil)", countryLocation.Latitude, countryLocation.Longitude)
	}
	if countryLocation.TimeZone != "" {
		t.Fatalf("country-only timezone = %q, want empty", countryLocation.TimeZone)
	}

	city := geoIPRecord{}
	city.Country.IsoCode = "ZA"
	city.Location = &geoIPLocationRecord{Latitude: 0, Longitude: 0, TimeZone: "Africa/Johannesburg"}
	if !geoIPRecordFound(city) {
		t.Fatal("location-only record was not considered found")
	}
	var cityLocation GeoIPLocation
	populateGeoIPLocation(&cityLocation, city, "en")
	if cityLocation.Latitude == nil || *cityLocation.Latitude != 0 {
		t.Fatalf("latitude = %v, want pointer to 0", cityLocation.Latitude)
	}
	if cityLocation.Longitude == nil || *cityLocation.Longitude != 0 {
		t.Fatalf("longitude = %v, want pointer to 0", cityLocation.Longitude)
	}
	if cityLocation.TimeZone != "Africa/Johannesburg" {
		t.Fatalf("timezone = %q, want Africa/Johannesburg", cityLocation.TimeZone)
	}
}

func TestGeoIPDatabaseTypeSupported(t *testing.T) {
	supported := []string{
		"GeoLite2-City",
		"GeoIP2-City",
		"GeoLite2-Country",
		"GeoIP2-Country",
		"GeoIP2-Enterprise",
		"GeoIP-Enterprise-Redacted-US",
		"DBIP-City-Lite",
		"dbip-country-lite",
	}
	for _, databaseType := range supported {
		if !geoIPDatabaseTypeSupported(databaseType) {
			t.Errorf("geoIPDatabaseTypeSupported(%q) = false, want true", databaseType)
		}
	}
	unsupported := []string{
		"GeoLite2-ASN",
		"GeoIP2-Anonymous-IP",
		"GeoIP2-Connection-Type",
		"GeoIP2-Domain",
		"",
	}
	for _, databaseType := range unsupported {
		if geoIPDatabaseTypeSupported(databaseType) {
			t.Errorf("geoIPDatabaseTypeSupported(%q) = true, want false", databaseType)
		}
	}
}

func TestGeoIPDatabaseErrorExplainsUnsupportedType(t *testing.T) {
	app := &App{}
	path := writeGeoIPFile(t, "asn.mmdb", "readable placeholder")
	message := app.geoIPDatabaseError(path, &unsupportedGeoIPDatabaseError{databaseType: "GeoLite2-ASN"})
	if !strings.Contains(message, "GeoLite2-ASN") || !strings.Contains(message, "City, Country, or Enterprise") {
		t.Fatalf("unsupported database message = %q, want type and City/Country/Enterprise guidance", message)
	}

	if err := app.SetLanguage("zh-CN"); err != nil {
		t.Fatal(err)
	}
	message = app.geoIPDatabaseError(path, &unsupportedGeoIPDatabaseError{databaseType: "GeoLite2-ASN"})
	if !strings.Contains(message, "GeoLite2-ASN") || !strings.Contains(message, "City、Country 或 Enterprise") {
		t.Fatalf("localized unsupported database message = %q, want type and Chinese guidance", message)
	}
}

func TestGeoIPNameLanguageSelection(t *testing.T) {
	tests := []struct {
		name  string
		names map[string]string
		lang  string
		want  string
	}{
		{"english", map[string]string{"en": "Germany", "zh-CN": "德国"}, "en", "Germany"},
		{"simplified chinese", map[string]string{"en": "Germany", "zh-CN": "德国"}, "zh-CN", "德国"},
		{"chinese fallback", map[string]string{"en": "Germany", "zh": "德国"}, "zh-CN", "德国"},
		{"english fallback from chinese", map[string]string{"en": "Germany", "zh-CN": "德国"}, "zh-CN", "德国"},
		{"missing english falls back deterministically", map[string]string{"de": "Deutschland", "fr": "Allemagne"}, "en", "Deutschland"},
		{"empty names", nil, "en", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := geoIPName(test.names, test.lang); got != test.want {
				t.Fatalf("geoIPName(%v, %q) = %q, want %q", test.names, test.lang, got, test.want)
			}
		})
	}
}
