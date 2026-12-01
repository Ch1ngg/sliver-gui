package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func testHTTPC2Profile() *clientpb.HTTPC2Config {
	return &clientpb.HTTPC2Config{
		ID:      "server-id",
		Created: 123,
		Name:    "web-profile",
		ImplantConfig: &clientpb.HTTPC2ImplantConfig{
			UserAgent:          "Mozilla/5.0",
			ChromeBaseVersion:  120,
			MacOSVersion:       "14.5",
			NonceQueryArgChars: "abcdef",
			ExtraURLParameters: []*clientpb.HTTPC2URLParameter{
				{Method: "GET", Name: "q", Value: "x", Probability: 55},
			},
			Headers: []*clientpb.HTTPC2Header{
				{Method: "GET", Name: "X-Test", Value: "yes", Probability: 75},
			},
			MaxFileGen:       9,
			MinFileGen:       2,
			MaxPathGen:       5,
			MinPathGen:       1,
			MaxPathLength:    40,
			MinPathLength:    8,
			Extensions:       []string{"woff", "php"},
			PathSegments:     []*clientpb.HTTPC2PathSegment{{IsFile: true, Value: "index"}, {IsFile: false, Value: "api"}},
			NonceQueryLength: 12,
			NonceMode:        "prefix",
		},
		ServerConfig: &clientpb.HTTPC2ServerConfig{
			RandomVersionHeaders: true,
			Headers: []*clientpb.HTTPC2Header{
				{Method: "GET", Name: "Server-Test", Value: "ok", Probability: 100},
			},
			Cookies: []*clientpb.HTTPC2Cookie{{Name: "session"}, {Name: "visitor"}},
		},
	}
}

func TestDecodeHTTPC2ProfileFileStandardFormat(t *testing.T) {
	raw := `{
	  "name": "imported-profile",
	  "implant_config": {
	    "user_agent": "curl/8",
	    "chrome_base_version": 121,
	    "url_parameters": [{"method":"GET","name":"v","value":"1","probability":30}],
	    "files": ["index"],
	    "paths": ["api"],
	    "max_files": 7,
	    "extensions": ["woff"]
	  },
	  "server_config": {
	    "random_version_headers": true,
	    "headers": [{"method":"GET","name":"X-Reply","value":"yes","probability":90}],
	    "cookies": ["sid"]
	  }
	}`
	got, err := decodeHTTPC2ProfileFile([]byte(raw), "fallback")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "imported-profile" {
		t.Fatalf("Name = %q, want imported-profile", got.Name)
	}
	var cfg clientpb.HTTPC2Config
	if err := protojson.Unmarshal([]byte(got.ProfileJSON), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "imported-profile" || cfg.ImplantConfig == nil || cfg.ServerConfig == nil {
		t.Fatalf("decoded profile = %#v", cfg)
	}
	if cfg.ImplantConfig.UserAgent != "curl/8" || cfg.ImplantConfig.MaxFileGen != 7 {
		t.Errorf("implant config = %#v", cfg.ImplantConfig)
	}
	if len(cfg.ImplantConfig.PathSegments) != 2 || cfg.ImplantConfig.PathSegments[0].Value != "index" || !cfg.ImplantConfig.PathSegments[0].IsFile {
		t.Errorf("path segments = %#v", cfg.ImplantConfig.PathSegments)
	}
	if len(cfg.ImplantConfig.ExtraURLParameters) != 1 || cfg.ImplantConfig.ExtraURLParameters[0].Probability != 30 {
		t.Errorf("URL parameters = %#v", cfg.ImplantConfig.ExtraURLParameters)
	}
	if len(cfg.ServerConfig.Cookies) != 1 || cfg.ServerConfig.Cookies[0].Name != "sid" || !cfg.ServerConfig.RandomVersionHeaders {
		t.Errorf("server config = %#v", cfg.ServerConfig)
	}
	if cfg.ID != "" || cfg.Created != 0 {
		t.Errorf("server metadata was preserved: id=%q created=%d", cfg.ID, cfg.Created)
	}
}

func TestDecodeHTTPC2ProfileFileProtoJSONAndFallbackName(t *testing.T) {
	cfg := testHTTPC2Profile()
	cfg.Name = ""
	data, err := (protojson.MarshalOptions{Multiline: true, Indent: "  "}).Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeHTTPC2ProfileFile(data, "from-file")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "from-file" {
		t.Fatalf("Name = %q, want from-file", got.Name)
	}
	var parsed clientpb.HTTPC2Config
	if err := protojson.Unmarshal([]byte(got.ProfileJSON), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Name != "from-file" || parsed.ID != "" || parsed.Created != 0 {
		t.Errorf("normalized metadata = name:%q id:%q created:%d", parsed.Name, parsed.ID, parsed.Created)
	}
}

func TestHTTPC2ProfileFileRoundTrip(t *testing.T) {
	cfg := testHTTPC2Profile()
	profileJSON, err := (protojson.MarshalOptions{Multiline: true, Indent: "  "}).Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	data, name, err := encodeHTTPC2ProfileFile(string(profileJSON))
	if err != nil {
		t.Fatal(err)
	}
	if name != "web-profile" {
		t.Fatalf("name = %q, want web-profile", name)
	}
	var file httpC2FileConfig
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.ImplantConfig.UserAgent != "Mozilla/5.0" || file.ServerConfig.Cookies[1] != "visitor" {
		t.Fatalf("exported profile = %#v", file)
	}
	if strings.Contains(string(data), `"implantConfig"`) || strings.Contains(string(data), `"id"`) || !strings.Contains(string(data), `"name": "web-profile"`) {
		t.Fatalf("export is not CLI-compatible:\n%s", data)
	}

	got, err := decodeHTTPC2ProfileFile(data, "ignored")
	if err != nil {
		t.Fatal(err)
	}
	var roundTrip clientpb.HTTPC2Config
	if err := protojson.Unmarshal([]byte(got.ProfileJSON), &roundTrip); err != nil {
		t.Fatal(err)
	}
	want := proto.Clone(cfg).(*clientpb.HTTPC2Config)
	want.ID = ""
	want.Created = 0
	if !proto.Equal(&roundTrip, want) {
		t.Fatalf("round trip changed profile\n got: %v\nwant: %v", &roundTrip, want)
	}
}

func TestDecodeHTTPC2ProfileFileRejectsInvalidInput(t *testing.T) {
	for _, raw := range []string{"", "{}", "[]", `{"name":"empty"}`, `{"implant_config": {}}`} {
		if _, err := decodeHTTPC2ProfileFile([]byte(raw), ""); err == nil {
			t.Errorf("decodeHTTPC2ProfileFile(%q) succeeded, want error", raw)
		}
	}
}

func TestC2ProfileFilename(t *testing.T) {
	cases := map[string]string{
		"web-profile":     "web-profile.json",
		"a/b c":           "a_b_c.json",
		"..":              "c2-profile.json",
		"配置文件":            "配置文件.json",
		"name.with.dots":  "name.with.dots.json",
		"spaces and tabs": "spaces_and_tabs.json",
	}
	for in, want := range cases {
		if got := c2ProfileFilename(in); got != want {
			t.Errorf("c2ProfileFilename(%q) = %q, want %q", in, got, want)
		}
	}
}
