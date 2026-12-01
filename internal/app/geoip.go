package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oschwald/maxminddb-golang"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ─── Offline IP geolocation (local MaxMind .mmdb only) ───────────────────────
//
// Operators need the geographic attribution of an implant's remote address
// without sending target IPs to a third-party service. This backend reads a
// local City/Country database. Resolution order is the SLIVER_GUI_GEOIP_DB
// environment variable, then the path persisted in ~/.sliver-gui/geoip.json,
// then unconfigured. No network calls are made anywhere in this file.

const geoIPEnvVar = "SLIVER_GUI_GEOIP_DB"

// GeoIP address kinds. Private and special-use ranges are classified before a
// database is opened so they never require a configured database.
const (
	geoIPKindPublic      = "public"
	geoIPKindPrivate     = "private"
	geoIPKindLoopback    = "loopback"
	geoIPKindLinkLocal   = "link-local"
	geoIPKindMulticast   = "multicast"
	geoIPKindUnspecified = "unspecified"
)

// GeoIPStatus describes whether a usable local database is configured.
type GeoIPStatus struct {
	Configured   bool   `json:"configured"`
	Available    bool   `json:"available"`
	Path         string `json:"path,omitempty"`
	Source       string `json:"source"` // environment, saved, none
	DatabaseType string `json:"databaseType,omitempty"`
	BuildTime    string `json:"buildTime,omitempty"`
	Error        string `json:"error,omitempty"`
}

// GeoIPLocation is the result of one lookup. Private special-use addresses are
// returned with only IP/Kind populated; public addresses carry record fields
// when the database contains them (Country-level databases may omit region/city).
type GeoIPLocation struct {
	IP          string   `json:"ip"`
	Kind        string   `json:"kind"`
	Found       bool     `json:"found"`
	Country     string   `json:"country,omitempty"`
	CountryCode string   `json:"countryCode,omitempty"`
	Region      string   `json:"region,omitempty"`
	RegionCode  string   `json:"regionCode,omitempty"`
	City        string   `json:"city,omitempty"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	TimeZone    string   `json:"timezone,omitempty"`
}

type geoIPConfig struct {
	Path string `json:"path"`
}

// geoIPRecord is the subset of the MaxMind City schema this GUI displays. The
// same shape decodes Country databases, which simply omit city/subdivision.
type geoIPRecord struct {
	City struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"city"`
	Subdivisions []struct {
		IsoCode string            `maxminddb:"iso_code"`
		Names   map[string]string `maxminddb:"names"`
	} `maxminddb:"subdivisions"`
	Country struct {
		IsoCode string            `maxminddb:"iso_code"`
		Names   map[string]string `maxminddb:"names"`
	} `maxminddb:"country"`
	// Location is a pointer because Country databases and some City records
	// have no location object at all; that must stay distinct from (0, 0).
	Location *geoIPLocationRecord `maxminddb:"location"`
}

type geoIPLocationRecord struct {
	Latitude  float64 `maxminddb:"latitude"`
	Longitude float64 `maxminddb:"longitude"`
	TimeZone  string  `maxminddb:"time_zone"`
}

func geoIPConfigPath() string {
	return filepath.Join(configDir(), "geoip.json")
}

// readGeoIPConfig returns the persisted database path, or "" when the config
// file does not exist yet.
func readGeoIPConfig() (string, error) {
	raw, err := os.ReadFile(geoIPConfigPath())
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var cfg geoIPConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return "", fmt.Errorf("parse %s: %w", geoIPConfigPath(), err)
	}
	return strings.TrimSpace(cfg.Path), nil
}

// saveGeoIPConfig persists the selected database path with owner-only access.
// It writes a sibling temp file and renames it into place so a crash cannot
// leave a partially written configuration behind.
func saveGeoIPConfig(path string) error {
	dir := configDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(geoIPConfig{Path: path}, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(dir, ".geoip-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, geoIPConfigPath())
}

// unsupportedGeoIPDatabaseError marks a readable MaxMind database whose type is
// not geographic (for example GeoLite2-ASN), so the UI can explain the fix
// instead of silently returning no results for every address.
type unsupportedGeoIPDatabaseError struct {
	databaseType string
}

func (e *unsupportedGeoIPDatabaseError) Error() string {
	return fmt.Sprintf("database type %q is not a City, Country, or Enterprise database", e.databaseType)
}

// geoIPDatabaseTypeSupported accepts the City, Country, and Enterprise families
// this screen decodes (GeoLite2/GeoIP2 City, GeoLite2/GeoIP2 Country,
// GeoIP2-Enterprise, DB-IP City/Country).
func geoIPDatabaseTypeSupported(databaseType string) bool {
	kind := strings.ToLower(strings.TrimSpace(databaseType))
	return strings.Contains(kind, "city") ||
		strings.Contains(kind, "country") ||
		strings.Contains(kind, "enterprise")
}

// inspectGeoIPDatabase opens the database just far enough to validate it and
// read its metadata. Callers get an actionable error when the path is missing,
// is not a MaxMind database, or is a non-geographic database such as ASN.
func inspectGeoIPDatabase(path string) (maxminddb.Metadata, error) {
	reader, err := maxminddb.Open(path)
	if err != nil {
		return maxminddb.Metadata{}, err
	}
	defer reader.Close()
	if !geoIPDatabaseTypeSupported(reader.Metadata.DatabaseType) {
		return reader.Metadata, &unsupportedGeoIPDatabaseError{databaseType: reader.Metadata.DatabaseType}
	}
	return reader.Metadata, nil
}

// geoIPDatabaseError turns a low-level open failure into setup guidance in the
// operator's UI language.
func (a *App) geoIPDatabaseError(path string, err error) string {
	if _, statErr := os.Stat(path); errors.Is(statErr, os.ErrNotExist) {
		return a.uiText(
			fmt.Sprintf("GeoIP database not found at %s. Download GeoLite2 City or DB-IP City Lite and choose its .mmdb file.", path),
			fmt.Sprintf("未找到 GeoIP 数据库：%s。请下载 GeoLite2 City 或 DB-IP City Lite，并选择对应的 .mmdb 文件。", path),
		)
	}
	var unsupported *unsupportedGeoIPDatabaseError
	if errors.As(err, &unsupported) {
		description := fmt.Sprintf("%q", unsupported.databaseType)
		if unsupported.databaseType == "" {
			description = a.uiText("an unknown type", "未知类型")
		}
		return a.uiText(
			fmt.Sprintf("GeoIP database %s has type %s, which is not a City, Country, or Enterprise database. Choose GeoLite2 City/Country, GeoIP2-Enterprise, or DB-IP City Lite.", path, description),
			fmt.Sprintf("GeoIP 数据库 %s 的类型为 %s，不是 City、Country 或 Enterprise 数据库。请选择 GeoLite2 City/Country、GeoIP2-Enterprise 或 DB-IP City Lite。", path, description),
		)
	}
	return a.uiText(
		fmt.Sprintf("GeoIP database %s is not a valid MaxMind .mmdb file: %v. Choose a GeoLite2 City or DB-IP City Lite database.", path, err),
		fmt.Sprintf("GeoIP 数据库 %s 不是有效的 MaxMind .mmdb 文件：%v。请选择 GeoLite2 City 或 DB-IP City Lite 数据库。", path, err),
	)
}

// GeoIPStatus reports the effective database (environment over saved config)
// and whether it can actually be opened.
func (a *App) GeoIPStatus() GeoIPStatus {
	status := GeoIPStatus{Source: "none"}
	if envPath := strings.TrimSpace(os.Getenv(geoIPEnvVar)); envPath != "" {
		status.Path = envPath
		status.Source = "environment"
		status.Configured = true
	} else {
		path, err := readGeoIPConfig()
		if err != nil {
			status.Error = a.uiText(
				fmt.Sprintf("GeoIP configuration could not be read: %v. Remove or fix %s, then choose the database again.", err, geoIPConfigPath()),
				fmt.Sprintf("读取 GeoIP 配置失败：%v。请删除或修复 %s，然后重新选择数据库。", err, geoIPConfigPath()),
			)
			return status
		}
		if path != "" {
			status.Path = path
			status.Source = "saved"
			status.Configured = true
		}
	}
	if !status.Configured {
		return status
	}
	metadata, err := inspectGeoIPDatabase(status.Path)
	if err != nil {
		status.Error = a.geoIPDatabaseError(status.Path, err)
		return status
	}
	status.Available = true
	status.DatabaseType = metadata.DatabaseType
	if metadata.BuildEpoch != 0 {
		status.BuildTime = time.Unix(int64(metadata.BuildEpoch), 0).UTC().Format(time.RFC3339)
	}
	return status
}

// ChooseGeoIPDatabase opens a native picker, validates the chosen .mmdb, and
// persists it under ~/.sliver-gui/geoip.json.
func (a *App) ChooseGeoIPDatabase() (GeoIPStatus, error) {
	if strings.TrimSpace(os.Getenv(geoIPEnvVar)) != "" {
		return GeoIPStatus{}, errors.New(a.uiText(
			"SLIVER_GUI_GEOIP_DB overrides the saved GeoIP database, so a new selection would not take effect. Unset it or point it at the chosen file.",
			"SLIVER_GUI_GEOIP_DB 会覆盖已保存的 GeoIP 数据库，新选择不会生效。请取消该环境变量或将其指向所选文件。",
		))
	}
	openDialog := a.safeOpenFileDialog
	if a.openFileDialog != nil {
		openDialog = a.openFileDialog
	}
	path, err := openDialog(runtime.OpenDialogOptions{
		Title: a.dialogText("Select GeoIP database (.mmdb)"),
		Filters: []runtime.FileFilter{{
			DisplayName: a.dialogText("MaxMind database (*.mmdb)"), Pattern: "*.mmdb",
		}},
	})
	if err != nil {
		return GeoIPStatus{}, err
	}
	if path == "" {
		return GeoIPStatus{}, errors.New(a.uiText(
			"GeoIP database selection canceled",
			"已取消选择 GeoIP 数据库",
		))
	}
	if _, err := inspectGeoIPDatabase(path); err != nil {
		return GeoIPStatus{}, errors.New(a.geoIPDatabaseError(path, err))
	}
	if err := saveGeoIPConfig(path); err != nil {
		return GeoIPStatus{}, fmt.Errorf("%s: %w", a.uiText("save GeoIP configuration failed", "保存 GeoIP 配置失败"), err)
	}
	return a.GeoIPStatus(), nil
}

// LookupIPLocation resolves one address against the configured local database.
// Private, loopback, link-local, multicast, and unspecified addresses are
// classified without opening the database.
func (a *App) LookupIPLocation(rawIP string) (GeoIPLocation, error) {
	host := strings.TrimSpace(rawIP)
	// Sliver stores scoped IPv6 remote addresses verbatim (fe80::1%eth0).
	// net.ParseIP rejects zones, so drop the scope before parsing.
	if zone := strings.LastIndexByte(host, '%'); zone >= 0 {
		host = host[:zone]
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return GeoIPLocation{}, errors.New(a.uiText(
			fmt.Sprintf("invalid IP address %q", rawIP),
			fmt.Sprintf("IP 地址无效：%q", rawIP),
		))
	}
	location := GeoIPLocation{IP: ip.String(), Kind: classifyGeoIP(ip)}
	if location.Kind != geoIPKindPublic {
		return location, nil
	}

	status := a.GeoIPStatus()
	// A broken or unreadable config already carries the actionable diagnosis.
	// Report it instead of masking it as "no database configured".
	if status.Error != "" {
		return GeoIPLocation{}, errors.New(status.Error)
	}
	if !status.Configured {
		return GeoIPLocation{}, errors.New(a.uiText(
			"No GeoIP database is configured. Choose a GeoLite2 City or DB-IP City Lite .mmdb file to look up public IP addresses.",
			"尚未配置 GeoIP 数据库。请选择 GeoLite2 City 或 DB-IP City Lite 的 .mmdb 文件后再查询公网 IP 地址。",
		))
	}
	// A configured status without an error is always Available; GeoIPStatus
	// populates Error for every open/metadata failure.
	reader, err := maxminddb.Open(status.Path)
	if err != nil {
		return GeoIPLocation{}, errors.New(a.geoIPDatabaseError(status.Path, err))
	}
	defer reader.Close()

	var record geoIPRecord
	if err := reader.Lookup(ip, &record); err != nil {
		return GeoIPLocation{}, fmt.Errorf("%s: %w", a.uiText("GeoIP lookup failed", "GeoIP 查询失败"), err)
	}
	location.Found = geoIPRecordFound(record)
	if !location.Found {
		return location, nil
	}
	populateGeoIPLocation(&location, record, a.currentLanguage())
	return location, nil
}

// populateGeoIPLocation copies a decoded record into the DTO. Coordinates stay
// nil when the database has no location object, so consumers can distinguish
// "unknown" from a real position such as 0, 0.
func populateGeoIPLocation(location *GeoIPLocation, record geoIPRecord, lang string) {
	location.CountryCode = record.Country.IsoCode
	location.Country = geoIPName(record.Country.Names, lang)
	if len(record.Subdivisions) > 0 {
		// subdivisions[0] is the largest administrative area (state/province).
		location.RegionCode = record.Subdivisions[0].IsoCode
		location.Region = geoIPName(record.Subdivisions[0].Names, lang)
	}
	location.City = geoIPName(record.City.Names, lang)
	if record.Location != nil {
		latitude := record.Location.Latitude
		longitude := record.Location.Longitude
		location.Latitude = &latitude
		location.Longitude = &longitude
		location.TimeZone = record.Location.TimeZone
	}
}

func classifyGeoIP(ip net.IP) string {
	switch {
	case ip.IsUnspecified():
		return geoIPKindUnspecified
	case ip.IsLoopback():
		return geoIPKindLoopback
	case ip.IsMulticast():
		return geoIPKindMulticast
	case ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast():
		return geoIPKindLinkLocal
	case ip.IsPrivate():
		return geoIPKindPrivate
	default:
		return geoIPKindPublic
	}
}

func geoIPRecordFound(record geoIPRecord) bool {
	return record.Country.IsoCode != "" ||
		len(record.Country.Names) > 0 ||
		len(record.Subdivisions) > 0 ||
		len(record.City.Names) > 0 ||
		record.Location != nil
}

// geoIPName selects the localized name for the active UI language, falling back
// deterministically when a translation is absent.
func geoIPName(names map[string]string, lang string) string {
	if len(names) == 0 {
		return ""
	}
	preferred := []string{"en"}
	if lang == "zh-CN" {
		preferred = []string{"zh-CN", "zh", "zh-Hans", "en"}
	}
	for _, key := range preferred {
		if name := strings.TrimSpace(names[key]); name != "" {
			return name
		}
	}
	keys := make([]string, 0, len(names))
	for key := range names {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if name := strings.TrimSpace(names[key]); name != "" {
			return name
		}
	}
	return ""
}
