package app

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"google.golang.org/protobuf/proto"
)

func generateTestPtr[T any](value T) *T {
	return &value
}

func validGenerateRequest() GenerateRequest {
	return GenerateRequest{
		Name:   "operator-build",
		GOOS:   "windows",
		GOARCH: "amd64",
		Format: "executable",
		C2URL:  "mtls://c2.example.test",
	}
}

func validShellcodeOptions() *ShellcodeOptions {
	return &ShellcodeOptions{
		Compress:           generateTestPtr(true),
		Entropy:            3,
		ExitOption:         1,
		Bypass:             3,
		Headers:            1,
		RunInThread:        false,
		Unicode:            false,
		OriginalEntryPoint: 0,
	}
}

func TestBuildImplantConfigDefaults(t *testing.T) {
	req := validGenerateRequest()
	req.Name = ""
	req.Format = "exe"
	req.C2URL = "c2.example.test"

	cfg, err := (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TemplateName != "sliver" {
		t.Errorf("TemplateName = %q, want sliver", cfg.TemplateName)
	}
	if cfg.Format != clientpb.OutputFormat_EXECUTABLE || cfg.IsSharedLib || cfg.IsService || cfg.IsShellcode {
		t.Errorf("unexpected executable format flags: %+v", cfg)
	}
	if cfg.ReconnectInterval != 60*int64(time.Second) {
		t.Errorf("ReconnectInterval = %d, want 60s", cfg.ReconnectInterval)
	}
	if cfg.PollTimeout != 360*int64(time.Second) {
		t.Errorf("PollTimeout = %d, want 360s", cfg.PollTimeout)
	}
	if cfg.MaxConnectionErrors != 1000 {
		t.Errorf("MaxConnectionErrors = %d, want 1000", cfg.MaxConnectionErrors)
	}
	if cfg.WGKeyExchangePort != 1337 || cfg.WGTcpCommsPort != 8888 {
		t.Errorf("WireGuard ports = %d/%d, want 1337/8888", cfg.WGKeyExchangePort, cfg.WGTcpCommsPort)
	}
	if !cfg.NetGoEnabled || !cfg.ObfuscateSymbols {
		t.Errorf("NetGo/ObfuscateSymbols = %v/%v, want true/true", cfg.NetGoEnabled, cfg.ObfuscateSymbols)
	}
	if cfg.HTTPC2ConfigName != "default" {
		t.Errorf("HTTPC2ConfigName = %q, want default", cfg.HTTPC2ConfigName)
	}
	if len(cfg.C2) != 1 || cfg.C2[0].URL != "mtls://c2.example.test:8888" || cfg.C2[0].Priority != 0 {
		t.Errorf("C2 = %+v, want prioritized mTLS endpoint with default port", cfg.C2)
	}
	if !cfg.IncludeMTLS || cfg.IncludeHTTP || cfg.IncludeWG || cfg.IncludeDNS || cfg.IncludeNamePipe || cfg.IncludeTCP {
		t.Errorf("unexpected default transport flags: %+v", cfg)
	}
	if cfg.ShellcodeConfig != nil {
		t.Errorf("ShellcodeConfig = %+v, want nil for executable", cfg.ShellcodeConfig)
	}
}

func TestBuildImplantConfigMapsCompleteOptions(t *testing.T) {
	req := validGenerateRequest()
	req.GOOS = " Windows "
	req.GOARCH = " AMD64 "
	req.Beacon = true
	req.Interval = 30
	req.Jitter = 5
	req.TemplateName = " custom-template "
	req.C2URL = strings.Join([]string{
		"mtls://mtls.example.test",
		"https://https.example.test:8443",
		"dns://dns.example.test",
		"wg://wg.example.test",
		"tcp-pivot://pivot.example.test",
		"namedpipe://./pipe/sliver",
	}, "\n")
	req.ConnectionStrategy = "r"
	req.ReconnectSeconds = generateTestPtr[int64](7)
	req.PollTimeoutSeconds = generateTestPtr[int64](8)
	req.MaxConnectionErrors = generateTestPtr[int64](10)
	req.Evasion = true
	req.ObfuscateSymbols = generateTestPtr(true)
	req.NetGo = generateTestPtr(false)
	req.Exports = "First, Second\nThird"
	req.CanaryDomains = "alpha.test, beta.test."
	req.HTTPC2Profile = " web-profile "
	req.WGPeerTunIP = "100.64.0.2"
	req.WGKeyExchangePort = generateTestPtr[int64](1338)
	req.WGTcpCommsPort = generateTestPtr[int64](8889)
	req.LimitDomainJoined = true
	req.LimitDatetime = " 2027-01-01T00:00:00Z "
	req.LimitHostname = " host-a "
	req.LimitUsername = " alice "
	req.LimitFileExists = " C:\\marker.txt "
	req.LimitLocale = " en-US "

	cfg, err := (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GOOS != "windows" || cfg.GOARCH != "amd64" || cfg.TemplateName != "custom-template" {
		t.Errorf("target/template not normalized: %+v", cfg)
	}
	if !cfg.IsBeacon || cfg.BeaconInterval != 30*int64(time.Second) || cfg.BeaconJitter != 5*int64(time.Second) {
		t.Errorf("beacon settings = %v/%d/%d", cfg.IsBeacon, cfg.BeaconInterval, cfg.BeaconJitter)
	}
	if cfg.ReconnectInterval != 7*int64(time.Second) || cfg.PollTimeout != 8*int64(time.Second) || cfg.MaxConnectionErrors != 10 {
		t.Errorf("connection settings = %d/%d/%d", cfg.ReconnectInterval, cfg.PollTimeout, cfg.MaxConnectionErrors)
	}
	if !cfg.IncludeMTLS || !cfg.IncludeHTTP || !cfg.IncludeWG || !cfg.IncludeDNS || !cfg.IncludeNamePipe || !cfg.IncludeTCP {
		t.Errorf("not all transports mapped: %+v", cfg)
	}
	wantC2 := []string{
		"mtls://mtls.example.test:8888",
		"https://https.example.test:8443/",
		"dns://dns.example.test",
		"wg://wg.example.test:53",
		"tcppivot://pivot.example.test:9898",
		"namedpipe://./pipe/sliver",
	}
	if len(cfg.C2) != len(wantC2) {
		t.Fatalf("len(C2) = %d, want %d", len(cfg.C2), len(wantC2))
	}
	for i, want := range wantC2 {
		if cfg.C2[i].URL != want || cfg.C2[i].Priority != uint32(i) {
			t.Errorf("C2[%d] = %+v, want URL %q priority %d", i, cfg.C2[i], want, i)
		}
	}
	if !cfg.Evasion || !cfg.ObfuscateSymbols || cfg.NetGoEnabled {
		t.Errorf("hardening flags = evasion %v, obfuscation %v, NetGo %v", cfg.Evasion, cfg.ObfuscateSymbols, cfg.NetGoEnabled)
	}
	if cfg.WGPeerTunIP != "100.64.0.2" || cfg.WGKeyExchangePort != 1338 || cfg.WGTcpCommsPort != 8889 {
		t.Errorf("WireGuard settings = %q/%d/%d", cfg.WGPeerTunIP, cfg.WGKeyExchangePort, cfg.WGTcpCommsPort)
	}
	if cfg.ConnectionStrategy != "r" || cfg.HTTPC2ConfigName != "web-profile" {
		t.Errorf("strategy/profile = %q/%q", cfg.ConnectionStrategy, cfg.HTTPC2ConfigName)
	}
	if strings.Join(cfg.Exports, ",") != "First,Second,Third" {
		t.Errorf("Exports = %q", cfg.Exports)
	}
	if strings.Join(cfg.CanaryDomains, ",") != "alpha.test.,beta.test." {
		t.Errorf("CanaryDomains = %q", cfg.CanaryDomains)
	}
	if !cfg.LimitDomainJoined || cfg.LimitDatetime != "2027-01-01T00:00:00Z" || cfg.LimitHostname != "host-a" ||
		cfg.LimitUsername != "alice" || cfg.LimitFileExists != "C:\\marker.txt" || cfg.LimitLocale != "en-US" {
		t.Errorf("execution limits not mapped: %+v", cfg)
	}
}

func TestGenerateRequestFromConfigRoundTripsCompleteProfile(t *testing.T) {
	req := validGenerateRequest()
	req.Name = "complete-profile"
	req.Format = "shellcode"
	req.Beacon = true
	req.Interval = 45
	req.Jitter = 0
	req.TimingSet = true
	req.C2URL = "mtls://one.example.test:8888\nhttps://two.example.test:8443\ndns://three.example.test"
	req.TemplateName = "custom"
	req.ConnectionStrategy = "rd"
	req.ReconnectSeconds = generateTestPtr[int64](0)
	req.PollTimeoutSeconds = generateTestPtr[int64](9)
	req.MaxConnectionErrors = generateTestPtr[int64](0)
	req.Evasion = true
	req.ObfuscateSymbols = generateTestPtr(false)
	req.NetGo = generateTestPtr(false)
	req.Exports = "Main,Helper"
	req.CanaryDomains = "one.test,two.test."
	req.HTTPC2Profile = "web"
	req.WGPeerTunIP = "100.64.0.8"
	req.WGKeyExchangePort = generateTestPtr[int64](1338)
	req.WGTcpCommsPort = generateTestPtr[int64](8889)
	req.LimitDomainJoined = true
	req.LimitDatetime = "2027-01-01T00:00:00Z"
	req.LimitHostname = "host"
	req.LimitUsername = "user"
	req.LimitFileExists = "C:\\marker"
	req.LimitLocale = "en-US"
	req.Shellcode = &ShellcodeOptions{Compress: generateTestPtr(false), Entropy: 2, ExitOption: 2, Bypass: 1, Headers: 2, RunInThread: true, Unicode: true, OriginalEntryPoint: 4096}
	original, err := (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	// Deliberately store the slice out of priority order; DTO conversion must
	// restore endpoint priority without mutating the saved protobuf.
	original.C2[0], original.C2[2] = original.C2[2], original.C2[0]
	roundTrip := generateRequestFromConfig(req.Name, original)
	if roundTrip.C2URL != "mtls://one.example.test:8888\nhttps://two.example.test:8443/\ndns://three.example.test" {
		t.Fatalf("round-trip C2 priority = %q", roundTrip.C2URL)
	}
	if original.C2[0].Priority != 2 || original.C2[2].Priority != 0 {
		t.Fatal("DTO conversion mutated saved C2 order")
	}
	original.C2[0], original.C2[2] = original.C2[2], original.C2[0]
	if !roundTrip.TimingSet || roundTrip.Jitter != 0 || *roundTrip.MaxConnectionErrors != 0 || *roundTrip.ObfuscateSymbols || *roundTrip.NetGo {
		t.Fatalf("explicit zero/false options lost: %+v", roundTrip)
	}
	rebuilt, err := (&App{}).buildImplantConfig(roundTrip)
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(rebuilt, original) {
		t.Fatalf("round-trip config mismatch:\n got %+v\nwant %+v", rebuilt, original)
	}
}

func TestCloneProfileConfigPreservesOptionsForSpawn(t *testing.T) {
	original, err := (&App{}).buildImplantConfig(GenerateRequest{
		Name: "spawn-profile", GOOS: "windows", GOARCH: "amd64", Format: "shellcode",
		C2URL:              "mtls://one.example.test:8888\nhttps://two.example.test:8443",
		ConnectionStrategy: "r", Evasion: true, NetGo: generateTestPtr(false),
		LimitHostname: "host-only", WGPeerTunIP: "100.64.0.9",
		Shellcode: validShellcodeOptions(),
	})
	if err != nil {
		t.Fatal(err)
	}
	cloned, err := cloneProfileConfig("spawn-profile", original)
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(cloned, original) {
		t.Fatalf("clone differs from saved profile: %+v", cloned)
	}
	prepareAutoGenerateConfig(cloned, "linux", "arm64", true)
	if len(cloned.C2) != 2 || cloned.C2[0].URL != original.C2[0].URL || cloned.C2[1].URL != original.C2[1].URL {
		t.Fatalf("spawn dropped or reordered C2 endpoints: %+v", cloned.C2)
	}
	if cloned.ConnectionStrategy != "r" || !cloned.Evasion || cloned.NetGoEnabled || cloned.LimitHostname != "host-only" || cloned.WGPeerTunIP != "100.64.0.9" {
		t.Fatalf("spawn dropped generation options: %+v", cloned)
	}
	if cloned.GOOS != "linux" || cloned.GOARCH != "arm64" || cloned.Format != clientpb.OutputFormat_EXECUTABLE || cloned.ShellcodeConfig != nil {
		t.Fatalf("spawn target/format was not normalized on clone: %+v", cloned)
	}
	if original.GOOS != "windows" || original.Format != clientpb.OutputFormat_SHELLCODE || original.ShellcodeConfig == nil {
		t.Fatalf("spawn mutated saved profile: %+v", original)
	}
}

func TestLegacySharedAndArchiveAllowOmittedExports(t *testing.T) {
	for _, format := range []string{"shared", "archive"} {
		t.Run(format, func(t *testing.T) {
			req := validGenerateRequest()
			req.Format = format
			req.Exports = ""
			if _, err := (&App{}).buildImplantConfig(req); err != nil {
				t.Fatalf("legacy %s request without exports: %v", format, err)
			}
		})
	}
}

func TestLegacyProfileDefaultsAndIdentityAreNormalized(t *testing.T) {
	original := &clientpb.ImplantConfig{
		ID: "database-id", ImplantProfileID: "profile-id", ImplantBuilds: []*clientpb.ImplantBuild{{}},
		GOOS: "windows", GOARCH: "amd64", Format: clientpb.OutputFormat_EXECUTABLE,
		C2: []*clientpb.ImplantC2{{URL: "mtls://legacy.example.test:8888"}},
	}
	cloned, err := cloneProfileConfig("legacy", original)
	if err != nil {
		t.Fatal(err)
	}
	if cloned.ID != "" || cloned.ImplantProfileID != "" || cloned.ImplantBuilds != nil {
		t.Fatalf("database identity survived clone: %+v", cloned)
	}
	if cloned.WGKeyExchangePort != 1337 || cloned.WGTcpCommsPort != 8888 || cloned.TemplateName != "sliver" || cloned.HTTPC2ConfigName != "default" {
		t.Fatalf("legacy defaults not applied: %+v", cloned)
	}
	if original.ID != "database-id" || original.WGKeyExchangePort != 0 || original.TemplateName != "" {
		t.Fatalf("clone normalization mutated saved protobuf: %+v", original)
	}
	prepareAutoGenerateConfig(cloned, "linux", "arm64", true)
	if cloned.ID != "" || cloned.ImplantProfileID != "" || cloned.GOOS != "linux" || cloned.GOARCH != "arm64" || !cloned.IsBeacon || cloned.Format != clientpb.OutputFormat_EXECUTABLE {
		t.Fatalf("spawn did not apply overrides on sanitized clone: %+v", cloned)
	}
}

func TestLegacyProfileDTOUsesDefaultWireGuardPorts(t *testing.T) {
	legacy := &clientpb.ImplantConfig{GOOS: "windows", GOARCH: "amd64", Format: clientpb.OutputFormat_EXECUTABLE, C2: []*clientpb.ImplantC2{{URL: "mtls://legacy.example.test:8888"}}}
	req := generateRequestFromConfig("legacy", legacy)
	if req.WGKeyExchangePort != nil || req.WGTcpCommsPort != nil {
		t.Fatalf("zero legacy WG ports must remain omitted: %+v", req)
	}
	cfg, err := (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WGKeyExchangePort != 1337 || cfg.WGTcpCommsPort != 8888 {
		t.Fatalf("WG defaults = %d/%d", cfg.WGKeyExchangePort, cfg.WGTcpCommsPort)
	}
}

func TestPrepareInjectionConfigUsesShellcodeDefaults(t *testing.T) {
	for _, format := range []string{"executable", "service"} {
		t.Run(format, func(t *testing.T) {
			cfg, err := (&App{}).buildImplantConfig(GenerateRequest{
				Name: "injection", GOOS: "windows", GOARCH: "amd64", Format: format,
				C2URL: "mtls://one.example.test:8888\nhttps://two.example.test:8443", LimitHostname: "host-only",
			})
			if err != nil {
				t.Fatal(err)
			}
			prepareInjectionConfig(cfg)
			if cfg.Format != clientpb.OutputFormat_SHELLCODE || !cfg.IsShellcode || cfg.IsService || cfg.IsSharedLib || cfg.RunAtLoad {
				t.Fatalf("injection format flags = %+v", cfg)
			}
			defaults := cfg.ShellcodeConfig
			if defaults == nil || defaults.Compress != 2 || defaults.Entropy != 3 || defaults.ExitOpt != 1 || defaults.Bypass != 3 || defaults.Headers != 1 || defaults.Thread || defaults.Unicode || defaults.OEP != 0 {
				t.Fatalf("injection Shellcode defaults = %+v", defaults)
			}
			if len(cfg.C2) != 2 || cfg.LimitHostname != "host-only" {
				t.Fatalf("injection dropped saved options: %+v", cfg)
			}
		})
	}
}

func TestBuildImplantConfigFormats(t *testing.T) {
	tests := []struct {
		format        string
		want          clientpb.OutputFormat
		wantShared    bool
		wantService   bool
		wantShellcode bool
		wantRunAtLoad bool
	}{
		{format: "exe", want: clientpb.OutputFormat_EXECUTABLE},
		{format: "executable", want: clientpb.OutputFormat_EXECUTABLE},
		{format: "shared", want: clientpb.OutputFormat_SHARED_LIB, wantShared: true, wantRunAtLoad: true},
		{format: "archive", want: outputFormatGoArchive, wantShared: true},
		{format: "service", want: clientpb.OutputFormat_SERVICE, wantService: true},
		{format: "shellcode", want: clientpb.OutputFormat_SHELLCODE, wantShellcode: true},
	}
	for _, test := range tests {
		t.Run(test.format, func(t *testing.T) {
			req := validGenerateRequest()
			req.Format = test.format
			req.RunAtLoad = true
			req.Exports = "Main"
			cfg, err := (&App{}).buildImplantConfig(req)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Format != test.want || cfg.IsSharedLib != test.wantShared || cfg.IsService != test.wantService ||
				cfg.IsShellcode != test.wantShellcode || cfg.RunAtLoad != test.wantRunAtLoad {
				t.Errorf("format flags = %v/%v/%v/%v/%v", cfg.Format, cfg.IsSharedLib, cfg.IsService, cfg.IsShellcode, cfg.RunAtLoad)
			}
		})
	}
}

func TestRequestFormatFromProto(t *testing.T) {
	tests := []struct {
		format clientpb.OutputFormat
		want   string
	}{
		{format: clientpb.OutputFormat_EXECUTABLE, want: "executable"},
		{format: clientpb.OutputFormat_SHARED_LIB, want: "shared"},
		{format: clientpb.OutputFormat_SERVICE, want: "service"},
		{format: clientpb.OutputFormat_SHELLCODE, want: "shellcode"},
		{format: outputFormatGoArchive, want: "archive"},
	}
	for _, test := range tests {
		if got := requestFormatFromProto(test.format); got != test.want {
			t.Errorf("requestFormatFromProto(%d) = %q, want %q", test.format, got, test.want)
		}
	}
}

func TestPrepareAutoGenerateConfigClearsProfileFormatState(t *testing.T) {
	// Spawn normalizes the cloned saved profile before forcing an executable.
	// Start with shellcode state to verify every mutually exclusive flag clears.
	req := validGenerateRequest()
	req.Format = "shellcode"
	cfg, err := (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.IsShellcode || cfg.ShellcodeConfig == nil {
		t.Fatal("test setup did not produce shellcode profile state")
	}
	cfg.IsSharedLib = true
	cfg.IsService = true
	cfg.RunAtLoad = true

	prepareAutoGenerateConfig(cfg, "windows", "amd64", true)
	if cfg.Format != clientpb.OutputFormat_EXECUTABLE || cfg.IsSharedLib || cfg.IsService || cfg.IsShellcode || cfg.RunAtLoad || cfg.ShellcodeConfig != nil {
		t.Errorf("spawn format state was not normalized: %+v", cfg)
	}
	if cfg.BeaconInterval != 60*int64(time.Second) || cfg.BeaconJitter != 30*int64(time.Second) {
		t.Errorf("spawn beacon timing = %d/%d, want 60s/30s", cfg.BeaconInterval, cfg.BeaconJitter)
	}
}

func TestBuildImplantConfigShellcode(t *testing.T) {
	req := validGenerateRequest()
	req.Format = "shellcode"
	req.GOOS = "darwin"
	req.GOARCH = "arm64"
	req.Debug = true
	req.ObfuscateSymbols = generateTestPtr(true)
	req.Shellcode = &ShellcodeOptions{
		Compress:           generateTestPtr(false),
		Entropy:            2,
		ExitOption:         2,
		Bypass:             1,
		Headers:            2,
		RunInThread:        true,
		Unicode:            true,
		OriginalEntryPoint: 4096,
	}

	cfg, err := (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ObfuscateSymbols {
		t.Error("debug build must disable symbol obfuscation")
	}
	got := cfg.ShellcodeConfig
	if got == nil || got.Compress != 1 || got.Entropy != 2 || got.ExitOpt != 2 || got.Bypass != 1 ||
		got.Headers != 2 || !got.Thread || !got.Unicode || got.OEP != 4096 {
		t.Errorf("ShellcodeConfig = %+v", got)
	}
	if cfg.ShellcodeEncoder != clientpb.ShellcodeEncoder_NONE {
		t.Errorf("ShellcodeEncoder = %v, want NONE", cfg.ShellcodeEncoder)
	}
}

func TestBuildImplantConfigDefaultBeaconAndShellcode(t *testing.T) {
	req := validGenerateRequest()
	req.Beacon = true
	cfg, err := (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BeaconInterval != 60*int64(time.Second) || cfg.BeaconJitter != 30*int64(time.Second) {
		t.Errorf("default beacon timing = %d/%d", cfg.BeaconInterval, cfg.BeaconJitter)
	}

	req.Interval = 10
	cfg, err = (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BeaconInterval != 10*int64(time.Second) || cfg.BeaconJitter != 0 {
		t.Errorf("partial legacy beacon timing = %d/%d, want 10s/0", cfg.BeaconInterval, cfg.BeaconJitter)
	}

	req.TimingSet = true
	req.Interval = 60
	req.Jitter = 0
	cfg, err = (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BeaconInterval != 60*int64(time.Second) || cfg.BeaconJitter != 0 {
		t.Errorf("explicit beacon timing = %d/%d, want 60s/0", cfg.BeaconInterval, cfg.BeaconJitter)
	}

	req = validGenerateRequest()
	req.Format = "shellcode"
	cfg, err = (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	got := cfg.ShellcodeConfig
	if got == nil || got.Compress != 2 || got.Entropy != 3 || got.ExitOpt != 1 || got.Bypass != 3 || got.Headers != 1 || got.Thread || got.Unicode || got.OEP != 0 {
		t.Errorf("default ShellcodeConfig = %+v", got)
	}
}

func TestBuildImplantConfigRejectsInvalidInput(t *testing.T) {
	maxSeconds := int64(math.MaxInt64 / int64(time.Second))
	tests := []struct {
		name    string
		mutate  func(*GenerateRequest)
		wantErr string
	}{
		{name: "empty endpoint", mutate: func(r *GenerateRequest) { r.C2URL = " , \n" }, wantErr: "at least one c2 endpoint"},
		{name: "unsupported protocol", mutate: func(r *GenerateRequest) { r.C2URL = "ftp://example.test" }, wantErr: "unsupported c2 protocol"},
		{name: "missing host", mutate: func(r *GenerateRequest) { r.C2URL = "mtls://" }, wantErr: "requires a host"},
		{name: "zero endpoint port", mutate: func(r *GenerateRequest) { r.C2URL = "mtls://example.test:0" }, wantErr: "invalid c2 port"},
		{name: "large endpoint port", mutate: func(r *GenerateRequest) { r.C2URL = "mtls://example.test:65536" }, wantErr: "invalid c2 port"},
		{name: "named pipe target", mutate: func(r *GenerateRequest) { r.GOOS = "linux"; r.C2URL = "namedpipe://./pipe/sliver" }, wantErr: "only for windows"},
		{name: "named pipe path", mutate: func(r *GenerateRequest) { r.C2URL = "namedpipe://./not-pipe/sliver" }, wantErr: "/pipe/ path"},
		{name: "missing target", mutate: func(r *GenerateRequest) { r.GOOS = ""; r.GOARCH = "" }, wantErr: "target os and architecture"},
		{name: "format", mutate: func(r *GenerateRequest) { r.Format = "dll" }, wantErr: "unsupported output format"},
		{name: "non-windows service", mutate: func(r *GenerateRequest) { r.GOOS = "linux"; r.Format = "service" }, wantErr: "service output is supported only for windows"},
		{name: "connection strategy", mutate: func(r *GenerateRequest) { r.ConnectionStrategy = "random" }, wantErr: "connection strategy"},
		{name: "negative reconnect", mutate: func(r *GenerateRequest) { r.ReconnectSeconds = generateTestPtr[int64](-1) }, wantErr: "reconnect interval"},
		{name: "overflow reconnect", mutate: func(r *GenerateRequest) { r.ReconnectSeconds = generateTestPtr(maxSeconds + 1) }, wantErr: "reconnect interval"},
		{name: "negative poll", mutate: func(r *GenerateRequest) { r.PollTimeoutSeconds = generateTestPtr[int64](-1) }, wantErr: "poll timeout"},
		{name: "negative max errors", mutate: func(r *GenerateRequest) { r.MaxConnectionErrors = generateTestPtr[int64](-1) }, wantErr: "maximum connection errors"},
		{name: "overflow max errors", mutate: func(r *GenerateRequest) { r.MaxConnectionErrors = generateTestPtr[int64](math.MaxUint32 + 1) }, wantErr: "maximum connection errors"},
		{name: "zero wg key port", mutate: func(r *GenerateRequest) { r.WGKeyExchangePort = generateTestPtr[int64](0) }, wantErr: "wireguard key exchange port"},
		{name: "large wg tcp port", mutate: func(r *GenerateRequest) { r.WGTcpCommsPort = generateTestPtr[int64](65536) }, wantErr: "wireguard tcp communications port"},
		{name: "short beacon interval", mutate: func(r *GenerateRequest) { r.Beacon = true; r.Interval = 4 }, wantErr: "at least 5 seconds"},
		{name: "negative beacon interval", mutate: func(r *GenerateRequest) { r.Beacon = true; r.Interval = -1 }, wantErr: "beacon interval"},
		{name: "beacon jitter above interval", mutate: func(r *GenerateRequest) { r.Beacon = true; r.Interval = 10; r.Jitter = 11 }, wantErr: "cannot exceed"},
		{name: "negative beacon jitter", mutate: func(r *GenerateRequest) { r.Beacon = true; r.Interval = 10; r.Jitter = -1 }, wantErr: "beacon jitter"},
		{name: "unsupported shellcode target", mutate: func(r *GenerateRequest) { r.Format = "shellcode"; r.GOOS = "freebsd" }, wantErr: "not supported"},
		{name: "bad shellcode entropy", mutate: func(r *GenerateRequest) {
			r.Format = "shellcode"
			r.Shellcode = validShellcodeOptions()
			r.Shellcode.Entropy = 4
		}, wantErr: "shellcode entropy"},
		{name: "bad shellcode exit", mutate: func(r *GenerateRequest) {
			r.Format = "shellcode"
			r.Shellcode = validShellcodeOptions()
			r.Shellcode.ExitOption = 0
		}, wantErr: "shellcode exit option"},
		{name: "bad shellcode bypass", mutate: func(r *GenerateRequest) {
			r.Format = "shellcode"
			r.Shellcode = validShellcodeOptions()
			r.Shellcode.Bypass = 4
		}, wantErr: "shellcode bypass"},
		{name: "bad shellcode headers", mutate: func(r *GenerateRequest) {
			r.Format = "shellcode"
			r.Shellcode = validShellcodeOptions()
			r.Shellcode.Headers = 3
		}, wantErr: "shellcode headers"},
		{name: "negative shellcode oep", mutate: func(r *GenerateRequest) {
			r.Format = "shellcode"
			r.Shellcode = validShellcodeOptions()
			r.Shellcode.OriginalEntryPoint = -1
		}, wantErr: "original entry point"},
		{name: "overflow shellcode oep", mutate: func(r *GenerateRequest) {
			r.Format = "shellcode"
			r.Shellcode = validShellcodeOptions()
			r.Shellcode.OriginalEntryPoint = math.MaxUint32 + 1
		}, wantErr: "original entry point"},
		{name: "unsafe name", mutate: func(r *GenerateRequest) { r.Name = "../escape" }, wantErr: "implant name"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := validGenerateRequest()
			test.mutate(&req)
			_, err := (&App{}).buildImplantConfig(req)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), test.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, test.wantErr)
			}
		})
	}
}

func TestBuildImplantConfigSessionIgnoresBeaconTiming(t *testing.T) {
	req := validGenerateRequest()
	req.Interval = -1
	req.Jitter = -1
	cfg, err := (&App{}).buildImplantConfig(req)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IsBeacon || cfg.BeaconInterval != 0 || cfg.BeaconJitter != 0 {
		t.Errorf("session beacon settings = %v/%d/%d", cfg.IsBeacon, cfg.BeaconInterval, cfg.BeaconJitter)
	}
}

func TestGenerateAndSaveProfileValidateBeforeConnection(t *testing.T) {
	a := &App{}
	req := validGenerateRequest()
	req.C2URL = ""
	if result := a.GenerateImplant(req); !strings.Contains(result.Error, "C2 endpoint") {
		t.Errorf("GenerateImplant error = %q, want C2 validation before connection", result.Error)
	}
	req.Name = "profile"
	if err := a.SaveImplantProfile(req); err == nil || !strings.Contains(err.Error(), "C2 endpoint") {
		t.Errorf("SaveImplantProfile error = %v, want C2 validation before connection", err)
	}

	req = validGenerateRequest()
	req.Name = "../escape"
	if result := a.GenerateImplant(req); !strings.Contains(result.Error, "Implant name") {
		t.Errorf("GenerateImplant invalid-name error = %q", result.Error)
	}
	req.Name = " "
	if err := a.SaveImplantProfile(req); err == nil || err.Error() != "profile name is required" {
		t.Errorf("SaveImplantProfile empty-name error = %v", err)
	}

	req = validGenerateRequest()
	req.GOOS = "linux"
	req.Format = "service"
	if result := a.GenerateImplant(req); !strings.Contains(result.Error, "only for Windows") {
		t.Errorf("GenerateImplant non-Windows service error = %q", result.Error)
	}
	req.Name = "profile"
	if err := a.SaveImplantProfile(req); err == nil || !strings.Contains(err.Error(), "only for Windows") {
		t.Errorf("SaveImplantProfile non-Windows service error = %v", err)
	}
}
