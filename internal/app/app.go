package app

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"google.golang.org/protobuf/proto"
)

type App struct {
	ctx         context.Context
	mu          sync.Mutex
	client      *sliverclient.Client
	eventCancel context.CancelFunc

	certificateMu    sync.Mutex
	certificatePairs map[string]*certificatePair
	openFileDialog   func(runtime.OpenDialogOptions) (string, error)

	languageMu sync.RWMutex
	language   string

	// Advanced tunneling state (SOCKS5 + port forwarding).
	// Guarded by advMu, NOT mu, so we never deadlock with requireClient().
	advMu    sync.Mutex
	socks    map[string]*socksProxyHandle // sessionID -> active socks proxy
	portfwds map[string][]*portfwdHandle  // sessionID -> active port forwards
	shells   map[string]*shellHandle      // tunnelID -> interactive shell

	audit *auditLogger // operator action log (~/.sliver-gui/audit.log)

	armoryMu          sync.Mutex
	armoryCatalog     []armoryCatalogEntry
	armoryBundles     []ArmoryBundle
	armoryRefreshedAt string
	armorySourceErrs  map[string]string
}

func NewApp() *App {
	return &App{
		socks:    map[string]*socksProxyHandle{},
		portfwds: map[string][]*portfwdHandle{},
		shells:   map[string]*shellHandle{},
		audit:    newAuditLogger(),
		language: "en",
	}
}

// SetLanguage updates the single backend UI-language preference used by native
// dialogs, application-owned errors and generated reports.
func (a *App) SetLanguage(lang string) error {
	if lang != "en" && lang != "zh-CN" {
		return fmt.Errorf("unsupported language %q", lang)
	}
	a.languageMu.Lock()
	a.language = lang
	a.languageMu.Unlock()
	return nil
}

func (a *App) currentLanguage() string {
	a.languageMu.RLock()
	lang := a.language
	a.languageMu.RUnlock()
	if lang == "" {
		return "en"
	}
	return lang
}

func localizedText(lang, en, zhCN string) string {
	if lang == "zh-CN" {
		return zhCN
	}
	return en
}

type connectionError struct {
	message string
	cause   error
}

func (e *connectionError) Error() string { return e.message }

func (e *connectionError) Unwrap() error { return e.cause }

func localizeConnectionError(lang string, err error) error {
	if err == nil {
		return nil
	}
	return &connectionError{message: localizeConnectionMessage(lang, err.Error()), cause: err}
}

func localizeConnectionMessage(lang, message string) string {
	if lang != "zh-CN" {
		return message
	}
	prefixes := []struct {
		en string
		zh string
	}{
		{"read config", "读取配置失败"},
		{"parse config", "解析配置失败"},
		{"load client cert/key", "加载客户端证书/密钥失败"},
		{"failed to parse teamserver CA certificate", "解析 teamserver CA 证书失败"},
		{"no server certificate received", "未收到服务器证书"},
		{"parse server cert", "解析服务器证书失败"},
		{"server cert verification failed", "服务器证书验证失败"},
	}
	for _, prefix := range prefixes {
		if message == prefix.en {
			return prefix.zh
		}
		if strings.HasPrefix(message, prefix.en+": ") {
			detail := strings.TrimPrefix(message, prefix.en+": ")
			return prefix.zh + "：" + localizeConnectionMessage(lang, detail)
		}
	}
	if strings.HasPrefix(message, "dial ") {
		detail := strings.TrimPrefix(message, "dial ")
		target, nested, found := strings.Cut(detail, ": ")
		if found {
			return "连接 " + target + " 失败：" + localizeConnectionMessage(lang, nested)
		}
		return "连接失败：" + detail
	}
	return message
}

func (a *App) uiText(en, zhCN string) string {
	return localizedText(a.currentLanguage(), en, zhCN)
}

var dialogTranslations = map[string]string{
	"Select Sliver operator config (.cfg)":    "选择 Sliver 操作员配置（.cfg）",
	"Sliver Config (*.cfg)":                   "Sliver 配置（*.cfg）",
	"Save process dump":                       "保存进程转储",
	"Save downloaded file":                    "保存下载的文件",
	"Select file to upload":                   "选择要上传的文件",
	"Select file to add to website":           "选择要添加到网站的文件",
	"Save regenerated implant":                "保存重新生成的植入体",
	"Save loot":                               "保存战利品",
	"Select shellcode (.bin)":                 "选择 shellcode（.bin）",
	"Select reflective DLL":                   "选择反射加载 DLL",
	"Select .NET assembly (.exe)":             "选择 .NET 程序集（.exe）",
	"Select DLL / shared library to sideload": "选择要侧加载的 DLL / 共享库",
	"Save registry hive":                      "保存注册表 Hive",
	"Save shellcode":                          "保存 shellcode",
	"Choose PEM Certificate":                  "选择 PEM 证书",
	"PEM Certificate (*.pem, *.crt, *.cer)":   "PEM 证书（*.pem、*.crt、*.cer）",
	"Choose PEM Private Key":                  "选择 PEM 私钥",
	"PEM Private Key (*.pem, *.key)":          "PEM 私钥（*.pem、*.key）",
	"Select GeoIP database (.mmdb)":           "选择 GeoIP 数据库（.mmdb）",
	"MaxMind database (*.mmdb)":               "MaxMind 数据库（*.mmdb）",
	"Save encoded shellcode":                  "保存编码后的 shellcode",
	"Save HTTP C2 profile JSON":               "保存 HTTP C2 配置 JSON",
	"HTTP C2 Profile (*.json)":                "HTTP C2 配置（*.json）",
	"Select HTTP C2 profile JSON":             "选择 HTTP C2 配置 JSON",
	"Select extension folder":                 "选择扩展目录",
	"Select extension archive (.tar.gz)":      "选择扩展压缩包（.tar.gz）",
}

func (a *App) dialogText(en string) string {
	zhCN := dialogTranslations[en]
	if zhCN == "" && strings.HasPrefix(en, "Select replacement for ") {
		zhCN = "选择用于替换 " + strings.TrimPrefix(en, "Select replacement for ") + " 的文件"
	}
	if zhCN == "" {
		return en
	}
	return a.uiText(en, zhCN)
}

// Startup adapts the unexported Wails lifecycle hook for the root facade.
func Startup(a *App, ctx context.Context) { a.startup(ctx) }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// Shutdown adapts the unexported Wails lifecycle hook for the root facade.
func Shutdown(a *App, ctx context.Context) { a.shutdown(ctx) }

func (a *App) shutdown(ctx context.Context) {
	a.clearCertificatePairs()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.eventCancel != nil {
		a.eventCancel()
	}
	if a.client != nil {
		a.client.Close()
	}
}

// ─── Connection ───────────────────────────────────────────────────────────────

// safeOpenDirectoryDialog wraps runtime.OpenDirectoryDialog with a nil-ctx
// check and panic recovery.
func (a *App) safeOpenDirectoryDialog(opts runtime.OpenDialogOptions) (res string, err error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application context not initialized")
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("directory dialog error: %v", r)
		}
	}()
	return runtime.OpenDirectoryDialog(a.ctx, opts)
}

// safeOpenFileDialog wraps runtime.OpenFileDialog with a nil-ctx check and panic
// recovery to prevent app crashes if native OS file dialogs fail on Windows/Linux.
func (a *App) safeOpenFileDialog(opts runtime.OpenDialogOptions) (res string, err error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application context not initialized")
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("file dialog error: %v", r)
		}
	}()
	return runtime.OpenFileDialog(a.ctx, opts)
}

// safeSaveFileDialog wraps runtime.SaveFileDialog with a nil-ctx check and panic
// recovery to prevent app crashes if native OS file dialogs fail on Windows/Linux.
func (a *App) safeSaveFileDialog(opts runtime.SaveDialogOptions) (res string, err error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application context not initialized")
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("file dialog error: %v", r)
		}
	}()
	return runtime.SaveFileDialog(a.ctx, opts)
}

func (a *App) PickConfigFile() (string, error) {
	return a.safeOpenFileDialog(runtime.OpenDialogOptions{
		Title:   a.dialogText("Select Sliver operator config (.cfg)"),
		Filters: []runtime.FileFilter{{DisplayName: a.dialogText("Sliver Config (*.cfg)"), Pattern: "*.cfg"}},
	})
}
func (a *App) ChooseLocalDirectory(title string) (string, error) {
	return a.safeOpenDirectoryDialog(runtime.OpenDialogOptions{Title: a.dialogText(title)})
}

type ConnectResult struct {
	Connected    bool   `json:"connected"`
	OperatorName string `json:"operatorName"`
	Teamserver   string `json:"teamserver"`
	Error        string `json:"error,omitempty"`
}

func (a *App) Connect(configPath string) ConnectResult {
	lang := a.currentLanguage()
	cfg, err := sliverclient.LoadConfig(configPath)
	if err != nil {
		return ConnectResult{Error: localizeConnectionError(lang, err).Error()}
	}
	client, err := sliverclient.Connect(*cfg)
	if err != nil {
		return ConnectResult{Error: localizeConnectionError(lang, err).Error()}
	}
	a.clearCertificatePairs()
	a.mu.Lock()
	if a.client != nil {
		a.client.Close()
	}
	if a.eventCancel != nil {
		a.eventCancel()
	}
	a.client = client
	a.mu.Unlock()

	a.startEventStream()

	server := fmt.Sprintf("%s:%d", cfg.LHost, cfg.LPort)
	a.audit.setIdentity(cfg.Operator, server)
	a.audit.log("connect", server, "operator "+cfg.Operator)

	return ConnectResult{
		Connected:    true,
		OperatorName: cfg.Operator,
		Teamserver:   server,
	}
}

func (a *App) Disconnect() {
	a.clearCertificatePairs()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.eventCancel != nil {
		a.eventCancel()
		a.eventCancel = nil
	}
	if a.client != nil {
		a.client.Close()
		a.client = nil
	}
}

func (a *App) requireClient() (*sliverclient.Client, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client == nil {
		return nil, fmt.Errorf("not connected to a teamserver")
	}
	return a.client, nil
}

// ─── Event Stream ─────────────────────────────────────────────────────────────

func (a *App) startEventStream() {
	a.mu.Lock()
	streamCtx, cancel := context.WithCancel(a.ctx)
	a.eventCancel = cancel
	client := a.client
	a.mu.Unlock()

	go func() {
		stream, err := client.RPC.Events(streamCtx, &commonpb.Empty{})
		if err != nil {
			runtime.EventsEmit(a.ctx, "sliver:disconnected", err.Error())
			return
		}
		for {
			event, err := stream.Recv()
			if err != nil {
				// The teamserver stream died — signal the frontend so it can
				// show the reconnect overlay. Suppress if this was a clean
				//, operator-initiated Disconnect() (context cancelled).
				if streamCtx.Err() == nil {
					runtime.EventsEmit(a.ctx, "sliver:disconnected", err.Error())
				}
				return
			}
			payload := eventPayload(event)
			runtime.EventsEmit(a.ctx, "sliver:event", payload)
		}
	}()
}

func eventPayload(event *clientpb.Event) map[string]interface{} {
	data := ""
	dataKind := "none"
	if len(event.Data) > 0 {
		// Bytes are binary by default. Only event types with a documented plain
		// text payload may expose display data; protobuf and unknown events do not.
		dataKind = "binary"
		switch event.EventType {
		// Sliver constructs these Data payloads from names, UUID strings,
		// human-readable progress, or WireGuard configuration text.
		case "client-toast",
			"canary", "watchtower",
			"build", "build-completed", "profile", "website", "loot-added",
			"external-build", "external-acknowledge", "external-build-failed", "external-build-completed",
			"crackstation-connected", "crackstation-disconnected",
			"wireguard-newpeer", "multiplayer-wireguard-newpeer", "multiplayer-wireguard-removed":
			data = decodeText(event.Data)
			dataKind = "text"
		}
	}
	payload := map[string]interface{}{
		"type":     event.EventType,
		"data":     data,
		"dataKind": dataKind,
	}
	if event.Session != nil {
		payload["session"] = map[string]interface{}{
			"id":       event.Session.ID,
			"hostname": event.Session.Hostname,
			"username": event.Session.Username,
			"os":       event.Session.OS,
			"arch":     event.Session.Arch,
			"locale":   event.Session.Locale,
		}
	}
	if event.EventType == "beacon-registered" {
		// Registration data is protobuf, not display text. Never expose the raw
		// bytes through the event's human-readable data field.
		var beacon clientpb.Beacon
		if err := proto.Unmarshal(event.Data, &beacon); err == nil {
			payload["session"] = map[string]interface{}{
				"id":       beacon.ID,
				"hostname": beacon.Hostname,
				"username": beacon.Username,
				"os":       beacon.OS,
				"arch":     beacon.Arch,
				"locale":   beacon.Locale,
			}
		}
	}
	if event.Job != nil {
		payload["job"] = map[string]interface{}{
			"id":   event.Job.ID,
			"name": event.Job.Name,
		}
	}
	return payload
}

// ─── Version ─────────────────────────────────────────────────────────────────

type VersionInfo struct {
	Major    int32  `json:"major"`
	Minor    int32  `json:"minor"`
	Patch    int32  `json:"patch"`
	Commit   string `json:"commit"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Compiled string `json:"compiled"`
}

func (a *App) GetVersion() (VersionInfo, error) {
	client, err := a.requireClient()
	if err != nil {
		return VersionInfo{}, err
	}
	resp, err := client.RPC.GetVersion(a.ctx, &commonpb.Empty{})
	if err != nil {
		return VersionInfo{}, err
	}
	return VersionInfo{
		Major:    resp.Major,
		Minor:    resp.Minor,
		Patch:    resp.Patch,
		Commit:   resp.Commit,
		OS:       resp.OS,
		Arch:     resp.Arch,
		Compiled: time.Unix(resp.CompiledAt, 0).UTC().Format("2006-01-02"),
	}, nil
}
