package app

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ─── Implant Generation ───────────────────────────────────────────────────────

type GenerateRequest struct {
	Name     string `json:"name"`
	GOOS     string `json:"goos"`
	GOARCH   string `json:"goarch"`
	Format   string `json:"format"`
	C2URL    string `json:"c2Url"`
	Debug    bool   `json:"debug"`
	Beacon   bool   `json:"beacon"`   // generate in beacon mode instead of session mode
	Interval int64  `json:"interval"` // beacon check-in interval, seconds
	Jitter   int64  `json:"jitter"`   // beacon jitter, seconds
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
	client, err := a.requireClient()
	if err != nil {
		return GenerateResult{Error: err.Error()}
	}
	if strings.TrimSpace(req.C2URL) == "" {
		return GenerateResult{Error: "a C2 URL is required (select a listener or enter one)"}
	}
	cfg := a.buildImplantConfig(req)
	// Build names must be unique in the teamserver DB (UNIQUE constraint on
	// implant_builds.name). If the operator left the name blank, synthesise a
	// unique one so repeated generates never collide.
	autoName := strings.TrimSpace(req.Name) == ""
	name := strings.TrimSpace(req.Name)
	if autoName {
		name = fmt.Sprintf("%s-%s-%s", req.GOOS, req.GOARCH, randSuffix())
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
	switch s {
	case "shared":
		return clientpb.OutputFormat_SHARED_LIB
	case "service":
		return clientpb.OutputFormat_SERVICE
	case "shellcode":
		return clientpb.OutputFormat_SHELLCODE
	default:
		return clientpb.OutputFormat_EXECUTABLE
	}
}

// ─── Implant Profiles ───────────────────────────────────────────────────────────

type ProfileView struct {
	Name     string `json:"name"`
	GOOS     string `json:"goos"`
	GOARCH   string `json:"goarch"`
	Format   string `json:"format"`
	C2URL    string `json:"c2Url"`
	Debug    bool   `json:"debug"`
	Beacon   bool   `json:"beacon"`
	Interval int64  `json:"interval"`
	Jitter   int64  `json:"jitter"`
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
		v := ProfileView{Name: p.Name}
		if p.Config != nil {
			v.GOOS = p.Config.GOOS
			v.GOARCH = p.Config.GOARCH
			v.Format = p.Config.Format.String()
			v.Debug = p.Config.Debug
			v.Beacon = p.Config.IsBeacon
			v.Interval = p.Config.BeaconInterval / int64(time.Second)
			v.Jitter = p.Config.BeaconJitter / int64(time.Second)
			if len(p.Config.C2) > 0 {
				v.C2URL = p.Config.C2[0].URL
			}
		}
		out = append(out, v)
	}
	return out, nil
}

// SaveImplantProfile persists a new implant profile (reuses the Generate form's
// request shape).
func (a *App) SaveImplantProfile(req GenerateRequest) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	if strings.TrimSpace(req.Name) == "" {
		return fmt.Errorf("profile name is required")
	}
	if strings.TrimSpace(req.C2URL) == "" {
		return fmt.Errorf("a C2 URL is required")
	}
	cfg := a.buildImplantConfig(req)
	_, err = client.RPC.SaveImplantProfile(a.ctx, &clientpb.ImplantProfile{
		Name:   req.Name,
		Config: cfg,
	})
	return err
}

// buildImplantConfig turns a GenerateRequest into a complete ImplantConfig with
// the correct output format, transport Include* flags derived from the C2 URL
// scheme, a valid HTTP C2 profile name, and beacon settings. Shared by
// GenerateImplant and SaveImplantProfile so profiles and builds stay consistent.
func (a *App) buildImplantConfig(req GenerateRequest) *clientpb.ImplantConfig {
	cfg := &clientpb.ImplantConfig{
		GOOS:             req.GOOS,
		GOARCH:           req.GOARCH,
		Debug:            req.Debug,
		Format:           formatFromString(req.Format),
		C2:               []*clientpb.ImplantC2{{URL: req.C2URL, Priority: 1}},
		ObfuscateSymbols: false,
		// MTLS is always compiled in as a baseline transport. The generated
		// implant's transports/session.go imports net/url, sync and sliverpb which
		// only the MTLS/HTTP transports use; an implant that ends up with none of
		// those (e.g. a TCP/named-pipe pivot, or any config where the scheme flag
		// doesn't survive to the teamserver) fails to compile with "exit status 1"
		// on those unused imports. Keeping MTLS on guarantees a buildable implant;
		// the C2 list drives what is actually dialed, so nothing extra connects.
		IncludeMTLS: true,
	}
	if req.Beacon {
		cfg.IsBeacon = true
		interval := req.Interval
		if interval <= 0 {
			interval = 60
		}
		cfg.BeaconInterval = interval * int64(time.Second)
		cfg.BeaconJitter = req.Jitter * int64(time.Second)
	}
	if hc2, _ := a.firstHTTPC2ProfileName(); hc2 != "" {
		cfg.HTTPC2ConfigName = hc2
	} else {
		cfg.HTTPC2ConfigName = "default"
	}
	switch strings.ToLower(schemeOf(req.C2URL)) {
	case "http", "https":
		cfg.IncludeHTTP = true
	case "dns":
		cfg.IncludeDNS = true
	case "wg", "wireguard":
		cfg.IncludeWG = true
	case "tcp", "tcp-pivot", "tcppivot":
		// TCP pivot implants (Sliver scheme "tcp-pivot://") ride the TCP transport.
		// Also compile in MTLS: a pivot-ONLY implant leaves the generated
		// transports/session.go with unused imports (net/url, sync, sliverpb) and
		// fails to build with "exit status 1". Including the MTLS transport keeps
		// those imports used; the C2 list still holds only the pivot URL, so
		// nothing else is ever dialed.
		cfg.IncludeTCP = true
		cfg.IncludeMTLS = true
	case "namedpipe", "named-pipe":
		cfg.IncludeNamePipe = true
		cfg.IncludeMTLS = true
	default:
		cfg.IncludeMTLS = true
	}
	if req.GOOS != "windows" && cfg.Format == clientpb.OutputFormat_SERVICE {
		cfg.Format = clientpb.OutputFormat_EXECUTABLE
	}
	return cfg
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
