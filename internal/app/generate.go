package app

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ─── Implant Generation ───────────────────────────────────────────────────────

type GenerateRequest struct {
	Name      string `json:"name"`
	GOOS      string `json:"goos"`
	GOARCH    string `json:"goarch"`
	Format    string `json:"format"`
	C2URL     string `json:"c2Url"`
	Debug     bool   `json:"debug"`
	Beacon    bool   `json:"beacon"`    // generate in beacon mode instead of session mode
	Interval  int64  `json:"interval"`  // beacon check-in interval, seconds
	Jitter    int64  `json:"jitter"`    // beacon jitter, seconds
	TimingSet bool   `json:"timingSet"` // complete UI timing; preserves an explicit zero jitter

	TemplateName       string `json:"templateName"`
	ConnectionStrategy string `json:"connectionStrategy"`
	// Optional numeric and boolean fields distinguish legacy requests, which
	// omit them, from explicit zero/false values submitted by the complete UI.
	ReconnectSeconds    *int64            `json:"reconnectSeconds,omitempty"`
	PollTimeoutSeconds  *int64            `json:"pollTimeoutSeconds,omitempty"`
	MaxConnectionErrors *int64            `json:"maxConnectionErrors,omitempty"`
	Evasion             bool              `json:"evasion"`
	ObfuscateSymbols    *bool             `json:"obfuscateSymbols,omitempty"`
	NetGo               *bool             `json:"netGo,omitempty"`
	RunAtLoad           bool              `json:"runAtLoad"`
	Exports             string            `json:"exports"`
	CanaryDomains       string            `json:"canaryDomains"`
	HTTPC2Profile       string            `json:"httpC2Profile"`
	WGPeerTunIP         string            `json:"wgPeerTunIp"`
	WGKeyExchangePort   *int64            `json:"wgKeyExchangePort,omitempty"`
	WGTcpCommsPort      *int64            `json:"wgTcpCommsPort,omitempty"`
	LimitDomainJoined   bool              `json:"limitDomainJoined"`
	LimitDatetime       string            `json:"limitDatetime"`
	LimitHostname       string            `json:"limitHostname"`
	LimitUsername       string            `json:"limitUsername"`
	LimitFileExists     string            `json:"limitFileExists"`
	LimitLocale         string            `json:"limitLocale"`
	Shellcode           *ShellcodeOptions `json:"shellcode,omitempty"`
}

type ShellcodeOptions struct {
	Compress           *bool `json:"compress,omitempty"`
	Entropy            int64 `json:"entropy"`
	ExitOption         int64 `json:"exitOption"`
	Bypass             int64 `json:"bypass"`
	Headers            int64 `json:"headers"`
	RunInThread        bool  `json:"runInThread"`
	Unicode            bool  `json:"unicode"`
	OriginalEntryPoint int64 `json:"originalEntryPoint"`
}

type GenerateResult struct {
	File  string `json:"file"`
	Name  string `json:"name"`
	Error string `json:"error,omitempty"`
}

// firstHTTPC2ProfileName returns the name of the first HTTP C2 profile the
// teamserver knows about, or "" if there are none. Used to pick a valid
// HTTPC2ConfigName when generating an HTTP(S) implant.
func (a *App) firstHTTPC2ProfileName() (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	profiles, err := client.ListHTTPC2Profiles(a.ctx)
	if err != nil {
		return "", err
	}
	// Prefer one literally named "default" if present, else the first.
	for _, p := range profiles {
		if strings.EqualFold(p.Name, "default") {
			return p.Name, nil
		}
	}
	if len(profiles) > 0 {
		return profiles[0].Name, nil
	}
	return "", nil
}

func (a *App) GenerateImplant(req GenerateRequest) GenerateResult {
	name, err := normalizeGenerateName(req.Name, "Implant name")
	if err != nil {
		return GenerateResult{Error: err.Error()}
	}
	cfg, err := a.buildImplantConfig(req)
	if err != nil {
		return GenerateResult{Error: err.Error()}
	}
	client, err := a.requireClient()
	if err != nil {
		return GenerateResult{Error: err.Error()}
	}
	if strings.TrimSpace(req.HTTPC2Profile) == "" {
		if hc2, _ := a.firstHTTPC2ProfileName(); hc2 != "" {
			cfg.HTTPC2ConfigName = hc2
		}
	}
	// Build names must be unique in the teamserver DB (UNIQUE constraint on
	// implant_builds.name). If the operator left the name blank, synthesise a
	// unique one so repeated generates never collide.
	autoName := name == ""
	if autoName {
		name = fmt.Sprintf("%s-%s-%s", cfg.GOOS, cfg.GOARCH, randSuffix())
	}
	genReq := &clientpb.GenerateReq{
		Name:   name,
		Config: cfg,
	}

	// Generate, retrying with a fresh random name on a UNIQUE-constraint
	// collision (the teamserver keys implant_builds by name). Only auto-retry
	// when the operator didn't supply their own name.
	var resp *clientpb.Generate
	for attempt := 0; attempt < 5; attempt++ {
		resp, err = client.GenerateImplant(a.ctx, genReq)
		if err == nil {
			break
		}
		if !strings.Contains(err.Error(), "UNIQUE constraint") {
			return GenerateResult{Error: err.Error()}
		}
		if !autoName {
			return GenerateResult{Error: fmt.Sprintf("a build named %q already exists — delete it in the Builds panel or choose another name", name)}
		}
		genReq.Name = fmt.Sprintf("%s-%s-%s", req.GOOS, req.GOARCH, randSuffix())
	}
	if err != nil {
		return GenerateResult{Error: "build name keeps colliding after several tries — the teamserver may derive the build name from the config; delete old builds in the Builds panel and retry: " + err.Error()}
	}
	if resp.File == nil {
		return GenerateResult{Error: "server returned an empty build"}
	}
	// The build is now stored on the teamserver. We deliberately do NOT open a
	// save dialog here: doing so blocked this call (and kept the "Building…"
	// spinner up) on a modal dialog that could open behind the window. Instead we
	// return the build name and let the frontend offer "Save to disk", which
	// calls RegenerateBuild(name) on a user click — a dialog raised by a direct
	// gesture gets focus, and the spinner is already gone.
	a.audit.log("generate", genReq.Name, fmt.Sprintf("%s/%s", req.GOOS, req.GOARCH))
	return GenerateResult{Name: genReq.Name, File: genReq.Name}
}

// randSuffix returns 8 random hex chars, used to make auto-generated implant
// names unique so repeated blank-name generates never collide in the DB.
func randSuffix() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand should never fail; fall back to a nanosecond timestamp.
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// schemeOf returns the URL scheme (the part before "://"), e.g. "mtls" for
// "mtls://host:port". Returns "" if there is no scheme separator.
func schemeOf(url string) string {
	if i := strings.Index(url, "://"); i >= 0 {
		return url[:i]
	}
	return ""
}

func formatFromString(s string) clientpb.OutputFormat {
	format, err := parseOutputFormat(s)
	if err != nil {
		return clientpb.OutputFormat_EXECUTABLE
	}
	return format
}

// outputFormatGoArchive is the stable protobuf wire value for GO_ARCHIVE. The
// pinned Sliver generated code predates the symbolic constant.
const outputFormatGoArchive = clientpb.OutputFormat(5)

func parseOutputFormat(s string) (clientpb.OutputFormat, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "exe", "executable":
		return clientpb.OutputFormat_EXECUTABLE, nil
	case "shared":
		return clientpb.OutputFormat_SHARED_LIB, nil
	case "service":
		return clientpb.OutputFormat_SERVICE, nil
	case "shellcode":
		return clientpb.OutputFormat_SHELLCODE, nil
	case "archive":
		return outputFormatGoArchive, nil
	default:
		return clientpb.OutputFormat_EXECUTABLE, fmt.Errorf("unsupported output format %q", s)
	}
}

func requestFormatFromProto(format clientpb.OutputFormat) string {
	switch format {
	case clientpb.OutputFormat_SHARED_LIB:
		return "shared"
	case clientpb.OutputFormat_SERVICE:
		return "service"
	case clientpb.OutputFormat_SHELLCODE:
		return "shellcode"
	case clientpb.OutputFormat_EXECUTABLE:
		return "executable"
	case outputFormatGoArchive:
		return "archive"
	default:
		return strings.ToLower(format.String())
	}
}

func applyOutputFormat(cfg *clientpb.ImplantConfig, format clientpb.OutputFormat, runAtLoad bool) {
	cfg.Format = format
	cfg.IsSharedLib = format == clientpb.OutputFormat_SHARED_LIB || format == outputFormatGoArchive
	cfg.IsService = format == clientpb.OutputFormat_SERVICE
	cfg.IsShellcode = format == clientpb.OutputFormat_SHELLCODE
	cfg.RunAtLoad = runAtLoad && format == clientpb.OutputFormat_SHARED_LIB
	if !cfg.IsShellcode {
		cfg.ShellcodeConfig = nil
	}
	cfg.ShellcodeEncoder = clientpb.ShellcodeEncoder_NONE
}

// ─── Implant Profiles ───────────────────────────────────────────────────────────

type ProfileView GenerateRequest

// generateRequestFromConfig converts a saved protobuf profile back to the
// complete request shape consumed by Generate, Save Profile, and prefill.
// C2 priority is normalized for transport while every configured option is
// retained, including explicit zero/false values.
func generateRequestFromConfig(name string, cfg *clientpb.ImplantConfig) GenerateRequest {
	req := GenerateRequest{Name: name, TimingSet: true}
	if cfg == nil {
		return req
	}
	orderedC2 := append([]*clientpb.ImplantC2(nil), cfg.C2...)
	sort.SliceStable(orderedC2, func(i, j int) bool { return orderedC2[i].Priority < orderedC2[j].Priority })
	urls := make([]string, 0, len(orderedC2))
	for _, endpoint := range orderedC2 {
		urls = append(urls, endpoint.URL)
	}
	reconnect := cfg.ReconnectInterval / int64(time.Second)
	pollTimeout := cfg.PollTimeout / int64(time.Second)
	maxErrors := int64(cfg.MaxConnectionErrors)
	obfuscate := cfg.ObfuscateSymbols
	netGo := cfg.NetGoEnabled
	wgKeyPort := int64(cfg.WGKeyExchangePort)
	wgTCPPort := int64(cfg.WGTcpCommsPort)
	req.GOOS = cfg.GOOS
	req.GOARCH = cfg.GOARCH
	req.Format = requestFormatFromProto(cfg.Format)
	req.C2URL = strings.Join(urls, "\n")
	req.Debug = cfg.Debug
	req.Beacon = cfg.IsBeacon
	req.Interval = cfg.BeaconInterval / int64(time.Second)
	req.Jitter = cfg.BeaconJitter / int64(time.Second)
	req.TemplateName = cfg.TemplateName
	req.ConnectionStrategy = cfg.ConnectionStrategy
	req.ReconnectSeconds = &reconnect
	req.PollTimeoutSeconds = &pollTimeout
	req.MaxConnectionErrors = &maxErrors
	req.Evasion = cfg.Evasion
	req.ObfuscateSymbols = &obfuscate
	req.NetGo = &netGo
	req.RunAtLoad = cfg.RunAtLoad
	req.Exports = strings.Join(cfg.Exports, ",")
	req.CanaryDomains = strings.Join(cfg.CanaryDomains, "\n")
	req.HTTPC2Profile = cfg.HTTPC2ConfigName
	req.WGPeerTunIP = cfg.WGPeerTunIP
	// Legacy protobufs use zero for omitted WireGuard ports. Preserve that
	// distinction in the DTO so request building applies 1337/8888 instead of
	// rejecting an otherwise usable saved profile.
	if cfg.WGKeyExchangePort != 0 {
		req.WGKeyExchangePort = &wgKeyPort
	}
	if cfg.WGTcpCommsPort != 0 {
		req.WGTcpCommsPort = &wgTCPPort
	}
	req.LimitDomainJoined = cfg.LimitDomainJoined
	req.LimitDatetime = cfg.LimitDatetime
	req.LimitHostname = cfg.LimitHostname
	req.LimitUsername = cfg.LimitUsername
	req.LimitFileExists = cfg.LimitFileExists
	req.LimitLocale = cfg.LimitLocale
	if cfg.ShellcodeConfig != nil {
		compress := cfg.ShellcodeConfig.Compress == 2
		req.Shellcode = &ShellcodeOptions{
			Compress: &compress, Entropy: int64(cfg.ShellcodeConfig.Entropy),
			ExitOption: int64(cfg.ShellcodeConfig.ExitOpt), Bypass: int64(cfg.ShellcodeConfig.Bypass),
			Headers: int64(cfg.ShellcodeConfig.Headers), RunInThread: cfg.ShellcodeConfig.Thread,
			Unicode: cfg.ShellcodeConfig.Unicode, OriginalEntryPoint: int64(cfg.ShellcodeConfig.OEP),
		}
	}
	return req
}

func (a *App) ListImplantProfiles() ([]ProfileView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.ImplantProfiles(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]ProfileView, 0, len(resp.Profiles))
	for _, p := range resp.Profiles {
		out = append(out, ProfileView(generateRequestFromConfig(p.Name, p.Config)))
	}
	return out, nil
}

// SaveImplantProfile persists a new implant profile (reuses the Generate form's
// request shape).
func (a *App) SaveImplantProfile(req GenerateRequest) error {
	name, err := normalizeGenerateName(req.Name, "Profile name")
	if err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("profile name is required")
	}
	cfg, err := a.buildImplantConfig(req)
	if err != nil {
		return err
	}
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	if strings.TrimSpace(req.HTTPC2Profile) == "" {
		if hc2, _ := a.firstHTTPC2ProfileName(); hc2 != "" {
			cfg.HTTPC2ConfigName = hc2
		}
	}
	_, err = client.RPC.SaveImplantProfile(a.ctx, &clientpb.ImplantProfile{
		Name:   name,
		Config: cfg,
	})
	return err
}

// buildImplantConfig validates and maps a request without performing RPCs.
// GenerateImplant and SaveImplantProfile call it before acquiring a client so
// invalid requests cannot cause server-side effects.
func (a *App) buildImplantConfig(req GenerateRequest) (*clientpb.ImplantConfig, error) {
	if _, err := normalizeGenerateName(req.Name, "Implant name"); err != nil {
		return nil, err
	}
	goos := strings.ToLower(strings.TrimSpace(req.GOOS))
	goarch := strings.ToLower(strings.TrimSpace(req.GOARCH))
	if goos == "" || goarch == "" {
		return nil, fmt.Errorf("target OS and architecture are required")
	}
	format, err := parseOutputFormat(req.Format)
	if err != nil {
		return nil, err
	}
	if format == clientpb.OutputFormat_SERVICE && goos != "windows" {
		return nil, fmt.Errorf("service output is supported only for Windows targets")
	}
	c2, err := parseGenerateC2Endpoints(req.C2URL, goos)
	if err != nil {
		return nil, err
	}
	reconnect, err := secondsToNanoseconds(generateValueOrDefault(req.ReconnectSeconds, 60), "Reconnect interval")
	if err != nil {
		return nil, err
	}
	pollTimeout, err := secondsToNanoseconds(generateValueOrDefault(req.PollTimeoutSeconds, 360), "Poll timeout")
	if err != nil {
		return nil, err
	}
	maxErrors := generateValueOrDefault(req.MaxConnectionErrors, 1000)
	if maxErrors < 0 || maxErrors > math.MaxUint32 {
		return nil, fmt.Errorf("maximum connection errors must be between 0 and %d", uint64(math.MaxUint32))
	}
	wgKeyExchangePort, err := generatePort(generateValueOrDefault(req.WGKeyExchangePort, 1337), "WireGuard key exchange port")
	if err != nil {
		return nil, err
	}
	wgTCPCommsPort, err := generatePort(generateValueOrDefault(req.WGTcpCommsPort, 8888), "WireGuard TCP communications port")
	if err != nil {
		return nil, err
	}
	strategy := strings.TrimSpace(req.ConnectionStrategy)
	switch strategy {
	case "", "s", "r", "rd":
	default:
		return nil, fmt.Errorf("connection strategy must be one of '', 's', 'r', or 'rd'")
	}
	exports := splitGenerateList(req.Exports)
	canaries := splitGenerateList(req.CanaryDomains)
	for i := range canaries {
		if !strings.HasSuffix(canaries[i], ".") {
			canaries[i] += "."
		}
	}
	templateName := strings.TrimSpace(req.TemplateName)
	if templateName == "" {
		templateName = "sliver"
	}
	httpC2Profile := strings.TrimSpace(req.HTTPC2Profile)
	if httpC2Profile == "" {
		httpC2Profile = "default"
	}
	cfg := &clientpb.ImplantConfig{
		GOOS:                goos,
		GOARCH:              goarch,
		Debug:               req.Debug,
		Evasion:             req.Evasion,
		ObfuscateSymbols:    generateValueOrDefault(req.ObfuscateSymbols, true) && !req.Debug,
		TemplateName:        templateName,
		IsBeacon:            req.Beacon,
		C2:                  c2,
		Exports:             exports,
		CanaryDomains:       canaries,
		ConnectionStrategy:  strategy,
		ReconnectInterval:   reconnect,
		PollTimeout:         pollTimeout,
		MaxConnectionErrors: uint32(maxErrors),
		WGPeerTunIP:         strings.TrimSpace(req.WGPeerTunIP),
		WGKeyExchangePort:   wgKeyExchangePort,
		WGTcpCommsPort:      wgTCPCommsPort,
		LimitDomainJoined:   req.LimitDomainJoined,
		LimitDatetime:       strings.TrimSpace(req.LimitDatetime),
		LimitHostname:       strings.TrimSpace(req.LimitHostname),
		LimitUsername:       strings.TrimSpace(req.LimitUsername),
		LimitFileExists:     strings.TrimSpace(req.LimitFileExists),
		LimitLocale:         strings.TrimSpace(req.LimitLocale),
		HTTPC2ConfigName:    httpC2Profile,
		NetGoEnabled:        generateValueOrDefault(req.NetGo, true),
	}
	applyOutputFormat(cfg, format, req.RunAtLoad)
	for _, endpoint := range c2 {
		switch schemeOf(endpoint.URL) {
		case "mtls":
			cfg.IncludeMTLS = true
		case "http", "https":
			cfg.IncludeHTTP = true
		case "wg":
			cfg.IncludeWG = true
		case "dns":
			cfg.IncludeDNS = true
		case "namedpipe":
			cfg.IncludeNamePipe = true
		case "tcppivot":
			cfg.IncludeTCP = true
		}
	}
	if req.Beacon {
		interval := req.Interval
		jitter := req.Jitter
		if !req.TimingSet && interval == 0 && jitter == 0 {
			interval = 60
			jitter = 30
		}
		cfg.BeaconInterval, err = secondsToNanoseconds(interval, "Beacon interval")
		if err != nil {
			return nil, err
		}
		if interval < 5 {
			return nil, fmt.Errorf("beacon interval must be at least 5 seconds")
		}
		cfg.BeaconJitter, err = secondsToNanoseconds(jitter, "Beacon jitter")
		if err != nil {
			return nil, err
		}
		if jitter > interval {
			return nil, fmt.Errorf("beacon jitter cannot exceed the beacon interval")
		}
	}
	if format == clientpb.OutputFormat_SHELLCODE {
		if !supportedShellcodeTarget(goos, goarch) {
			return nil, fmt.Errorf("shellcode output is not supported for %s/%s", goos, goarch)
		}
		cfg.ShellcodeConfig, err = mapShellcodeOptions(req.Shellcode)
		if err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

var (
	generateNamePattern = regexp.MustCompile(`^[\p{L}\p{N}._-]+$`)
	c2SchemePattern     = regexp.MustCompile(`^[a-z][a-z0-9+.-]*://`)
)

func normalizeGenerateName(name, label string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(name))
	if normalized == "" {
		return "", nil
	}
	if !generateNamePattern.MatchString(normalized) {
		return "", fmt.Errorf("%s must be alphanumeric or use '.', '-', and '_' only", label)
	}
	if normalized == "." || strings.HasPrefix(normalized, "..") {
		return "", fmt.Errorf("%s cannot be '.', '..', or start with '..'", label)
	}
	return normalized, nil
}

func generateValueOrDefault[T any](value *T, fallback T) T {
	if value != nil {
		return *value
	}
	return fallback
}

func secondsToNanoseconds(seconds int64, label string) (int64, error) {
	if seconds < 0 || seconds > math.MaxInt64/int64(time.Second) {
		return 0, fmt.Errorf("%s must be a non-negative whole number of seconds that fits in nanoseconds", label)
	}
	return seconds * int64(time.Second), nil
}

func generatePort(port int64, label string) (uint32, error) {
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s must be between 1 and 65535", label)
	}
	return uint32(port), nil
}

func splitGenerateList(raw string) []string {
	values := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' })
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			result = append(result, value)
		}
	}
	return result
}

func parseGenerateC2Endpoints(raw, targetOS string) ([]*clientpb.ImplantC2, error) {
	values := splitGenerateList(raw)
	if len(values) == 0 {
		return nil, fmt.Errorf("at least one C2 endpoint is required")
	}
	endpoints := make([]*clientpb.ImplantC2, 0, len(values))
	for i, value := range values {
		normalized := strings.TrimSpace(value)
		lower := strings.ToLower(normalized)
		if strings.HasPrefix(lower, "namedpipe://") || strings.HasPrefix(lower, "named-pipe://") {
			normalized = strings.ReplaceAll(normalized, `\`, "/")
		}
		if !c2SchemePattern.MatchString(strings.ToLower(normalized)) {
			normalized = "mtls://" + normalized
		}
		parsed, err := url.Parse(normalized)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "invalid port") {
				return nil, fmt.Errorf("invalid C2 port in %q", value)
			}
			return nil, fmt.Errorf("invalid C2 endpoint %q: %w", value, err)
		}
		switch strings.ToLower(parsed.Scheme) {
		case "tcp", "tcp-pivot", "tcppivot":
			parsed.Scheme = "tcppivot"
		case "wireguard", "wg":
			parsed.Scheme = "wg"
		case "named-pipe", "namedpipe":
			parsed.Scheme = "namedpipe"
		case "mtls", "http", "https", "dns":
			parsed.Scheme = strings.ToLower(parsed.Scheme)
		default:
			return nil, fmt.Errorf("unsupported C2 protocol %q", parsed.Scheme)
		}
		if parsed.Hostname() == "" {
			return nil, fmt.Errorf("C2 endpoint requires a host: %s", value)
		}
		if port := parsed.Port(); port != "" {
			portNumber, err := strconv.ParseUint(port, 10, 16)
			if err != nil || portNumber == 0 {
				return nil, fmt.Errorf("invalid C2 port in %q", value)
			}
		}
		defaultPort := ""
		switch parsed.Scheme {
		case "mtls":
			defaultPort = "8888"
		case "wg":
			defaultPort = "53"
		case "tcppivot":
			defaultPort = "9898"
		}
		if defaultPort != "" && parsed.Port() == "" {
			parsed.Host = net.JoinHostPort(parsed.Hostname(), defaultPort)
		}
		if parsed.Scheme == "namedpipe" {
			if targetOS != "windows" {
				return nil, fmt.Errorf("named pipe C2 is supported only for Windows targets")
			}
			if !strings.HasPrefix(strings.ToLower(parsed.Path), "/pipe/") {
				return nil, fmt.Errorf("named pipe endpoints must include a /pipe/ path")
			}
		}
		if (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Path == "" {
			parsed.Path = "/"
		}
		endpoints = append(endpoints, &clientpb.ImplantC2{
			Priority: uint32(i),
			URL:      parsed.String(),
		})
	}
	return endpoints, nil
}

func supportedShellcodeTarget(goos, goarch string) bool {
	switch goos {
	case "windows":
		return goarch == "amd64" || goarch == "386"
	case "darwin":
		return goarch == "arm64"
	case "linux":
		return goarch == "amd64" || goarch == "arm64"
	default:
		return false
	}
}

func mapShellcodeOptions(options *ShellcodeOptions) (*clientpb.ShellcodeConfig, error) {
	if options == nil {
		options = &ShellcodeOptions{
			Entropy:    3,
			ExitOption: 1,
			Bypass:     3,
			Headers:    1,
		}
	}
	for _, field := range []struct {
		name  string
		value int64
		max   int64
	}{
		{name: "Shellcode entropy", value: options.Entropy, max: 3},
		{name: "Shellcode exit option", value: options.ExitOption, max: 3},
		{name: "Shellcode bypass", value: options.Bypass, max: 3},
		{name: "Shellcode headers", value: options.Headers, max: 2},
	} {
		if field.value < 1 || field.value > field.max {
			return nil, fmt.Errorf("%s must be between 1 and %d", field.name, field.max)
		}
	}
	if options.OriginalEntryPoint < 0 || options.OriginalEntryPoint > math.MaxUint32 {
		return nil, fmt.Errorf("original entry point must be between 0 and %d", uint64(math.MaxUint32))
	}
	compress := uint32(1)
	if generateValueOrDefault(options.Compress, true) {
		compress = 2
	}
	return &clientpb.ShellcodeConfig{
		Entropy:  uint32(options.Entropy),
		Compress: compress,
		ExitOpt:  uint32(options.ExitOption),
		Bypass:   uint32(options.Bypass),
		Headers:  uint32(options.Headers),
		Thread:   options.RunInThread,
		Unicode:  options.Unicode,
		OEP:      uint32(options.OriginalEntryPoint),
	}, nil
}

func (a *App) DeleteImplantProfile(name string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.DeleteImplantProfile(a.ctx, &clientpb.DeleteReq{Name: name})
	return err
}

// ─── WireGuard generation helpers ───────────────────────────────────────────

// WGClientConfigView is a generated WireGuard client config.
type WGClientConfigView struct {
	ServerPubKey     string `json:"serverPubKey"`
	ClientPrivateKey string `json:"clientPrivateKey"`
	ClientPubKey     string `json:"clientPubKey"`
	ClientIP         string `json:"clientIP"`
}

// GenerateWGClientConfig generates a new WireGuard client key/IP set.
func (a *App) GenerateWGClientConfig() (WGClientConfigView, error) {
	client, err := a.requireClient()
	if err != nil {
		return WGClientConfigView{}, err
	}
	resp, err := client.RPC.GenerateWGClientConfig(a.ctx, &commonpb.Empty{})
	if err != nil {
		return WGClientConfigView{}, err
	}
	return WGClientConfigView{
		ServerPubKey:     resp.ServerPubKey,
		ClientPrivateKey: resp.ClientPrivateKey,
		ClientPubKey:     resp.ClientPubKey,
		ClientIP:         resp.ClientIP,
	}, nil
}

// GenerateUniqueWGIP returns a fresh unique WireGuard peer IP.
func (a *App) GenerateUniqueWGIP() (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.GenerateUniqueIP(a.ctx, &commonpb.Empty{})
	if err != nil {
		return "", err
	}
	return resp.IP, nil
}

// ─── Shellcode utilities (server-side transforms) ───────────────────────────

// ConvertDLLToShellcode turns a local DLL into position-independent shellcode
// (sRDI) and saves the result via a dialog.
func (a *App) ConvertDLLToShellcode(dllPath, functionName, args string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(dllPath)
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.ShellcodeRDI(a.ctx, &clientpb.ShellcodeRDIReq{
		Data:         data,
		FunctionName: functionName,
		Arguments:    args,
	})
	if err != nil {
		return "", err
	}
	savePath, err := a.safeSaveFileDialog(runtime.SaveDialogOptions{
		DefaultFilename: strings.TrimSuffix(filepath.Base(dllPath), filepath.Ext(dllPath)) + ".bin",
		Title:           a.dialogText("Save shellcode"),
	})
	if err != nil || savePath == "" {
		return "", fmt.Errorf("save cancelled")
	}
	if werr := os.WriteFile(savePath, resp.Data, 0600); werr != nil {
		return "", werr
	}
	a.audit.log("shellcode-rdi", dllPath, savePath)
	return savePath, nil
}

// EncodeShellcode runs a local shellcode file through the shikata-ga-nai encoder
// and saves the encoded result.
func (a *App) EncodeShellcode(inPath, architecture string, iterations int) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(inPath)
	if err != nil {
		return "", err
	}
	if architecture == "" {
		architecture = "amd64"
	}
	if iterations <= 0 {
		iterations = 1
	}
	resp, err := client.RPC.ShellcodeEncoder(a.ctx, &clientpb.ShellcodeEncodeReq{
		Encoder:      clientpb.ShellcodeEncoder_SHIKATA_GA_NAI,
		Architecture: architecture,
		Iterations:   uint32(iterations),
		Data:         data,
	})
	if err != nil {
		return "", err
	}
	savePath, err := a.safeSaveFileDialog(runtime.SaveDialogOptions{
		DefaultFilename: strings.TrimSuffix(filepath.Base(inPath), filepath.Ext(inPath)) + ".enc.bin",
		Title:           a.dialogText("Save encoded shellcode"),
	})
	if err != nil || savePath == "" {
		return "", fmt.Errorf("save cancelled")
	}
	if werr := os.WriteFile(savePath, resp.Data, 0600); werr != nil {
		return "", werr
	}
	a.audit.log("shellcode-encode", inPath, savePath)
	return savePath, nil
}
