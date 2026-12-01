package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"google.golang.org/protobuf/encoding/protojson"
)

// HTTPC2ProfileFile is a profile read from disk and normalized to the
// protojson format used by the profile editor.
type HTTPC2ProfileFile struct {
	Name        string `json:"name"`
	ProfileJSON string `json:"profileJson"`
}

// The on-disk profile format mirrors Sliver's http-c2.json and the output of
// `c2profiles export`, so files remain shared with the official client.
type httpC2FileConfig struct {
	Name          string                  `json:"name,omitempty"`
	ImplantConfig httpC2FileImplantConfig `json:"implant_config"`
	ServerConfig  httpC2FileServerConfig  `json:"server_config"`
}

type httpC2FileServerConfig struct {
	RandomVersionHeaders bool              `json:"random_version_headers"`
	Headers              []httpC2FileValue `json:"headers"`
	Cookies              []string          `json:"cookies"`
}

type httpC2FileValue struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Probability int    `json:"probability"`
	Method      string `json:"method"`
}

type httpC2FileImplantConfig struct {
	UserAgent          string            `json:"user_agent"`
	ChromeBaseVersion  int               `json:"chrome_base_version"`
	MacOSVersion       string            `json:"macos_version"`
	NonceQueryArgChars string            `json:"nonce_query_args"`
	URLParameters      []httpC2FileValue `json:"url_parameters"`
	Headers            []httpC2FileValue `json:"headers"`
	NonceQueryLength   int               `json:"nonce_query_length"`
	NonceMode          string            `json:"nonce_mode"`
	MaxFileGen         int               `json:"max_files"`
	MinFileGen         int               `json:"min_files"`
	MaxPathGen         int               `json:"max_paths"`
	MinPathGen         int               `json:"min_paths"`
	MaxPathLength      int               `json:"max_path_length"`
	MinPathLength      int               `json:"min_path_length"`
	Extensions         []string          `json:"extensions"`
	Files              []string          `json:"files"`
	Paths              []string          `json:"paths"`
}

// ReadHTTPC2ProfileFile reads either a Sliver CLI export
// (implant_config/server_config) or the editor's protojson format.
func (a *App) ReadHTTPC2ProfileFile(path string) (HTTPC2ProfileFile, error) {
	if strings.TrimSpace(path) == "" {
		return HTTPC2ProfileFile{}, fmt.Errorf("no profile file selected")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return HTTPC2ProfileFile{}, err
	}
	fallback := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	profile, err := decodeHTTPC2ProfileFile(data, fallback)
	if err != nil {
		return HTTPC2ProfileFile{}, err
	}
	return profile, nil
}

// ExportHTTPC2Profile saves the current profile in the Sliver CLI-compatible
// configuration format. The selected filename is the only place the profile
// name is stored, matching `c2profiles export`.
func (a *App) ExportHTTPC2Profile(profileJSON string) (string, error) {
	data, name, err := encodeHTTPC2ProfileFile(profileJSON)
	if err != nil {
		return "", err
	}
	savePath, err := a.safeSaveFileDialog(runtime.SaveDialogOptions{
		DefaultFilename: c2ProfileFilename(name),
		Title:           a.dialogText("Save HTTP C2 profile JSON"),
		Filters: []runtime.FileFilter{{
			DisplayName: a.dialogText("HTTP C2 Profile (*.json)"),
			Pattern:     "*.json",
		}},
	})
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return "", fmt.Errorf("save cancelled")
	}
	if werr := os.WriteFile(savePath, data, 0600); werr != nil {
		return "", werr
	}
	a.audit.log("c2profile-export", name, savePath)
	return savePath, nil
}

func decodeHTTPC2ProfileFile(data []byte, fallbackName string) (HTTPC2ProfileFile, error) {
	data = []byte(strings.TrimSpace(string(data)))
	if len(data) == 0 {
		return HTTPC2ProfileFile{}, fmt.Errorf("profile file is empty")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return HTTPC2ProfileFile{}, fmt.Errorf("invalid profile JSON: %w", err)
	}
	has := func(names ...string) bool {
		for _, name := range names {
			if _, ok := fields[name]; ok {
				return true
			}
		}
		return false
	}

	protoFormat := has("implantConfig", "serverConfig", "ImplantConfig", "ServerConfig")
	assetFormat := has("implant_config", "server_config")
	if !protoFormat && !assetFormat {
		return HTTPC2ProfileFile{}, fmt.Errorf("file is not an HTTP C2 profile")
	}

	var cfg *clientpb.HTTPC2Config
	var embeddedName string
	if protoFormat {
		parsed := &clientpb.HTTPC2Config{}
		if err := (protojson.UnmarshalOptions{DiscardUnknown: false}).Unmarshal(data, parsed); err != nil {
			return HTTPC2ProfileFile{}, fmt.Errorf("invalid HTTP C2 profile JSON: %w", err)
		}
		if parsed.ImplantConfig == nil && parsed.ServerConfig == nil {
			return HTTPC2ProfileFile{}, fmt.Errorf("profile has no implantConfig or serverConfig")
		}
		cfg = parsed
		embeddedName = parsed.Name
	} else {
		var file struct {
			Name          string                  `json:"name"`
			ImplantConfig httpC2FileImplantConfig `json:"implant_config"`
			ServerConfig  httpC2FileServerConfig  `json:"server_config"`
		}
		if err := json.Unmarshal(data, &file); err != nil {
			return HTTPC2ProfileFile{}, fmt.Errorf("invalid HTTP C2 profile JSON: %w", err)
		}
		if !has("implant_config") && !has("server_config") {
			return HTTPC2ProfileFile{}, fmt.Errorf("profile has no implant_config or server_config")
		}
		embeddedName = file.Name
		cfg = httpC2ProtoFromAssets(file.ImplantConfig, file.ServerConfig)
	}

	name := strings.TrimSpace(embeddedName)
	if name == "" {
		name = strings.TrimSpace(fallbackName)
	}
	if name == "" {
		return HTTPC2ProfileFile{}, fmt.Errorf("profile name is required; add a \"name\" field or rename the file")
	}
	cfg.Name = name
	// IDs are server-local metadata. Never carry them across an import.
	cfg.ID = ""
	cfg.Created = 0

	normalized, err := (protojson.MarshalOptions{Multiline: true, Indent: "  "}).Marshal(cfg)
	if err != nil {
		return HTTPC2ProfileFile{}, err
	}
	return HTTPC2ProfileFile{Name: name, ProfileJSON: string(normalized)}, nil
}

func encodeHTTPC2ProfileFile(profileJSON string) ([]byte, string, error) {
	var cfg clientpb.HTTPC2Config
	if err := (protojson.UnmarshalOptions{DiscardUnknown: false}).Unmarshal([]byte(profileJSON), &cfg); err != nil {
		return nil, "", fmt.Errorf("invalid profile JSON: %w", err)
	}
	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		return nil, "", fmt.Errorf("profile must have a \"name\"")
	}
	if cfg.ImplantConfig == nil && cfg.ServerConfig == nil {
		return nil, "", fmt.Errorf("profile has no implantConfig or serverConfig")
	}
	file := httpC2AssetsFromProto(&cfg)
	file.Name = name
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return nil, "", err
	}
	return append(data, '\n'), name, nil
}

func c2ProfileFilename(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	base := strings.Trim(b.String(), "._-")
	if base == "" {
		base = "c2-profile"
	}
	return base + ".json"
}

func httpC2ProtoFromAssets(implant httpC2FileImplantConfig, server httpC2FileServerConfig) *clientpb.HTTPC2Config {
	pathSegments := make([]*clientpb.HTTPC2PathSegment, 0, len(implant.Files)+len(implant.Paths))
	for _, file := range implant.Files {
		pathSegments = append(pathSegments, &clientpb.HTTPC2PathSegment{IsFile: true, Value: file})
	}
	for _, path := range implant.Paths {
		pathSegments = append(pathSegments, &clientpb.HTTPC2PathSegment{IsFile: false, Value: path})
	}
	return &clientpb.HTTPC2Config{
		ImplantConfig: &clientpb.HTTPC2ImplantConfig{
			UserAgent:          implant.UserAgent,
			ChromeBaseVersion:  int32(implant.ChromeBaseVersion),
			MacOSVersion:       implant.MacOSVersion,
			NonceQueryArgChars: implant.NonceQueryArgChars,
			ExtraURLParameters: httpC2ProtoURLParameters(implant.URLParameters),
			Headers:            httpC2ProtoHeaders(implant.Headers),
			MaxFileGen:         int32(implant.MaxFileGen),
			MinFileGen:         int32(implant.MinFileGen),
			MaxPathGen:         int32(implant.MaxPathGen),
			MinPathGen:         int32(implant.MinPathGen),
			MaxPathLength:      int32(implant.MaxPathLength),
			MinPathLength:      int32(implant.MinPathLength),
			Extensions:         append([]string(nil), implant.Extensions...),
			PathSegments:       pathSegments,
			NonceQueryLength:   int32(implant.NonceQueryLength),
			NonceMode:          implant.NonceMode,
		},
		ServerConfig: &clientpb.HTTPC2ServerConfig{
			RandomVersionHeaders: server.RandomVersionHeaders,
			Headers:              httpC2ProtoHeaders(server.Headers),
			Cookies:              httpC2ProtoCookies(server.Cookies),
		},
	}
}

func httpC2AssetsFromProto(cfg *clientpb.HTTPC2Config) httpC2FileConfig {
	var out httpC2FileConfig
	if implant := cfg.ImplantConfig; implant != nil {
		out.ImplantConfig = httpC2FileImplantConfig{
			UserAgent:          implant.UserAgent,
			ChromeBaseVersion:  int(implant.ChromeBaseVersion),
			MacOSVersion:       implant.MacOSVersion,
			NonceQueryArgChars: implant.NonceQueryArgChars,
			URLParameters:      httpC2AssetsValues(implant.ExtraURLParameters),
			Headers:            httpC2AssetsHeaders(implant.Headers),
			NonceQueryLength:   int(implant.NonceQueryLength),
			NonceMode:          implant.NonceMode,
			MaxFileGen:         int(implant.MaxFileGen),
			MinFileGen:         int(implant.MinFileGen),
			MaxPathGen:         int(implant.MaxPathGen),
			MinPathGen:         int(implant.MinPathGen),
			MaxPathLength:      int(implant.MaxPathLength),
			MinPathLength:      int(implant.MinPathLength),
			Extensions:         append([]string(nil), implant.Extensions...),
		}
		for _, segment := range implant.PathSegments {
			if segment == nil {
				continue
			}
			if segment.IsFile {
				out.ImplantConfig.Files = append(out.ImplantConfig.Files, segment.Value)
			} else {
				out.ImplantConfig.Paths = append(out.ImplantConfig.Paths, segment.Value)
			}
		}
	}
	if server := cfg.ServerConfig; server != nil {
		out.ServerConfig = httpC2FileServerConfig{
			RandomVersionHeaders: server.RandomVersionHeaders,
			Headers:              httpC2AssetsHeaders(server.Headers),
			Cookies:              httpC2AssetsCookies(server.Cookies),
		}
	}
	return out
}

func httpC2ProtoHeaders(in []httpC2FileValue) []*clientpb.HTTPC2Header {
	out := make([]*clientpb.HTTPC2Header, 0, len(in))
	for _, header := range in {
		out = append(out, &clientpb.HTTPC2Header{
			Method: header.Method, Name: header.Name, Value: header.Value, Probability: int32(header.Probability),
		})
	}
	return out
}

func httpC2ProtoURLParameters(in []httpC2FileValue) []*clientpb.HTTPC2URLParameter {
	out := make([]*clientpb.HTTPC2URLParameter, 0, len(in))
	for _, parameter := range in {
		out = append(out, &clientpb.HTTPC2URLParameter{
			Method: parameter.Method, Name: parameter.Name, Value: parameter.Value, Probability: int32(parameter.Probability),
		})
	}
	return out
}

func httpC2ProtoCookies(in []string) []*clientpb.HTTPC2Cookie {
	out := make([]*clientpb.HTTPC2Cookie, 0, len(in))
	for _, cookie := range in {
		out = append(out, &clientpb.HTTPC2Cookie{Name: cookie})
	}
	return out
}

func httpC2AssetsHeaders(in []*clientpb.HTTPC2Header) []httpC2FileValue {
	out := make([]httpC2FileValue, 0, len(in))
	for _, header := range in {
		if header == nil {
			continue
		}
		out = append(out, httpC2FileValue{
			Name: header.Name, Value: header.Value, Probability: int(header.Probability), Method: header.Method,
		})
	}
	return out
}

func httpC2AssetsValues(in []*clientpb.HTTPC2URLParameter) []httpC2FileValue {
	out := make([]httpC2FileValue, 0, len(in))
	for _, parameter := range in {
		if parameter == nil {
			continue
		}
		out = append(out, httpC2FileValue{
			Name: parameter.Name, Value: parameter.Value, Probability: int(parameter.Probability), Method: parameter.Method,
		})
	}
	return out
}

func httpC2AssetsCookies(in []*clientpb.HTTPC2Cookie) []string {
	out := make([]string, 0, len(in))
	for _, cookie := range in {
		if cookie != nil {
			out = append(out, cookie.Name)
		}
	}
	return out
}
