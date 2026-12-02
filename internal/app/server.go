package app

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ─── Regenerate / Hosts (server) ───────────────────────────────────────────────

// RegenerateBuild re-downloads a previously built implant by name and saves it.
func (a *App) RegenerateBuild(name string) TransferResult {
	client, err := a.requireClient()
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	resp, err := client.RPC.Regenerate(a.ctx, &clientpb.RegenerateReq{ImplantName: name})
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	if resp.File == nil {
		return TransferResult{Error: "no stored build for " + name}
	}
	defaultName := resp.File.Name
	if defaultName == "" {
		defaultName = name
	}
	savePath, err := a.safeSaveFileDialog(runtime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Title:           a.dialogText("Save regenerated implant"),
	})
	if err != nil || savePath == "" {
		return TransferResult{Error: "save cancelled"}
	}
	if err := os.WriteFile(savePath, resp.File.Data, 0755); err != nil {
		return TransferResult{Error: err.Error()}
	}
	return TransferResult{Path: savePath, Bytes: int64(len(resp.File.Data))}
}

type HostIOCView struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	FileHash string `json:"fileHash"`
}

type HostView struct {
	ID        string        `json:"id"`
	Hostname  string        `json:"hostname"`
	OS        string        `json:"os"`
	UUID      string        `json:"uuid"`
	Locale    string        `json:"locale"`
	FirstSeen string        `json:"firstSeen"`
	IOCs      []HostIOCView `json:"iocs"`
}

func (a *App) ListHosts() ([]HostView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.Hosts(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]HostView, 0, len(resp.Hosts))
	for _, h := range resp.Hosts {
		fs := ""
		if h.FirstContact > 0 {
			fs = time.Unix(h.FirstContact, 0).Format("2006-01-02 15:04")
		}
		iocs := make([]HostIOCView, 0, len(h.IOCs))
		for _, ioc := range h.IOCs {
			if ioc == nil {
				continue
			}
			iocs = append(iocs, HostIOCView{ID: ioc.ID, Path: ioc.Path, FileHash: ioc.FileHash})
		}
		out = append(out, HostView{ID: h.ID, Hostname: h.Hostname, OS: h.OSVersion, UUID: h.HostUUID, Locale: h.Locale, FirstSeen: fs, IOCs: iocs})
	}
	return out, nil
}

func (a *App) DeleteHost(hostID string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.HostRm(a.ctx, &clientpb.Host{ID: hostID})
	return err
}

// ─── Build History ────────────────────────────────────────────────────────────

type BuildView struct {
	Name       string   `json:"name"`
	GOOS       string   `json:"goos"`
	GOARCH     string   `json:"goarch"`
	Format     string   `json:"format"`
	Debug      bool     `json:"debug"`
	Mode       string   `json:"mode"`
	C2URLs     []string `json:"c2Urls"`
	Staged     bool     `json:"staged"`
	ResourceID uint64   `json:"resourceId"`
}

func (a *App) GetBuildHistory() ([]BuildView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.ImplantBuilds(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]BuildView, 0, len(resp.Configs))
	for name, cfg := range resp.Configs {
		urls := make([]string, 0, len(cfg.C2))
		for _, c := range cfg.C2 {
			urls = append(urls, c.URL)
		}
		mode := "session"
		if cfg.IsBeacon {
			mode = "beacon"
		}
		out = append(out, BuildView{
			Name:       name,
			GOOS:       cfg.GOOS,
			GOARCH:     cfg.GOARCH,
			Format:     requestFormatFromProto(cfg.Format),
			Debug:      cfg.Debug,
			Mode:       mode,
			C2URLs:     urls,
			Staged:     resp.Staged[name],
			ResourceID: buildResourceID(resp, name),
		})
	}
	return out, nil
}

func buildResourceID(builds *clientpb.ImplantBuilds, name string) uint64 {
	if resource := builds.ResourceIDs[name]; resource != nil {
		return resource.Value
	}
	return 0
}

// HTTPStagingView describes one staged build and its downloadable first-stage URLs.
// Error is scoped to this build so a missing ResourceID does not hide valid cards.
type HTTPStagingView struct {
	Name       string   `json:"name"`
	ResourceID uint64   `json:"resourceId"`
	URLs       []string `json:"urls"`
	Error      string   `json:"error,omitempty"`
}

// SetStagedBuilds replaces the complete staging allowlist. In particular, an
// empty selection is sent to the server so every previously staged build is cleared.
func (a *App) SetStagedBuilds(names []string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.StageImplantBuild(a.ctx, &clientpb.ImplantStageReq{
		Build: append([]string{}, names...),
	})
	return err
}

// ListHTTPStaging returns read-only staging cards using only active HTTP(S)
// listener jobs. Any path reaches Sliver's stager handler; /stage keeps the URL
// explicit while the numeric id query selects the staged ResourceID.
func (a *App) ListHTTPStaging() ([]HTTPStagingView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	builds, err := client.RPC.ImplantBuilds(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	jobs, err := client.RPC.GetJobs(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(builds.Configs))
	for name := range builds.Configs {
		if builds.Staged[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	out := make([]HTTPStagingView, 0, len(names))
	for _, name := range names {
		card := HTTPStagingView{
			Name:       name,
			ResourceID: buildResourceID(builds, name),
			URLs:       make([]string, 0),
		}
		if card.ResourceID == 0 {
			card.Error = fmt.Sprintf("staged build %q has no ResourceID", name)
			out = append(out, card)
			continue
		}

		for _, job := range jobs.Active {
			if job == nil || job.Port == 0 {
				continue
			}
			scheme := strings.ToLower(strings.TrimSpace(job.Name))
			if scheme != "http" && scheme != "https" {
				continue
			}

			hosts := make([]string, 0, len(job.Domains))
			for _, domain := range job.Domains {
				if host := strings.TrimSpace(domain); host != "" {
					hosts = append(hosts, host)
				}
			}
			if len(hosts) == 0 {
				if host := strings.TrimSpace(client.Config.LHost); host != "" {
					hosts = append(hosts, host)
				}
			}
			for _, host := range hosts {
				stagingURL := url.URL{
					Scheme: scheme,
					Host:   net.JoinHostPort(host, strconv.FormatUint(uint64(job.Port), 10)),
					Path:   "/stage",
				}
				query := url.Values{}
				query.Set("id", strconv.FormatUint(card.ResourceID, 10))
				stagingURL.RawQuery = query.Encode()
				card.URLs = append(card.URLs, stagingURL.String())
			}
		}
		sort.Strings(card.URLs)
		out = append(out, card)
	}
	return out, nil
}

// DeleteBuild removes a saved implant build from the teamserver by name. Useful
// for clearing a stale record (e.g. a build that saved server-side but failed to
// download) that would otherwise trip the UNIQUE name constraint on regenerate.
func (a *App) DeleteBuild(name string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.DeleteImplantBuild(a.ctx, &clientpb.DeleteReq{Name: name})
	return err
}

// ─── Operators ────────────────────────────────────────────────────────────────

type OperatorView struct {
	Name   string `json:"name"`
	Online bool   `json:"online"`
}

func (a *App) ListOperators() ([]OperatorView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	ops, err := client.ListOperators(a.ctx)
	if err != nil {
		return nil, err
	}
	out := make([]OperatorView, 0, len(ops))
	for _, o := range ops {
		out = append(out, OperatorView{Name: o.Name, Online: o.Online})
	}
	return out, nil
}

// ─── Server-level views ─────────────────────────────────────────────────────

// CertView is a certificate row from the teamserver's CA store.
type CertView struct {
	CN           string `json:"cn"`
	Type         string `json:"type"`
	KeyAlgorithm string `json:"keyAlgorithm"`
	ValidStart   string `json:"validStart"`
	ValidExpiry  string `json:"validExpiry"`
	Created      string `json:"created"`
	ID           string `json:"id"`
}

// ListCertificates returns the teamserver's issued certificates.
func (a *App) ListCertificates() ([]CertView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetCertificateInfo(a.ctx, &clientpb.CertificatesReq{})
	if err != nil {
		return nil, err
	}
	out := make([]CertView, 0, len(resp.Info))
	for _, c := range resp.Info {
		out = append(out, CertView{
			CN:           c.CN,
			Type:         c.Type,
			KeyAlgorithm: c.KeyAlgorithm,
			ValidStart:   c.ValidityStart,
			ValidExpiry:  c.ValidityExpiry,
			Created:      c.CreationTime,
			ID:           c.ID,
		})
	}
	return out, nil
}

// CompilerTargetView is one supported (goos, goarch, format) build target.
type CompilerTargetView struct {
	GOOS   string `json:"goos"`
	GOARCH string `json:"goarch"`
	Format string `json:"format"`
}

// CompilerView describes the teamserver's build capabilities.
type CompilerView struct {
	GOOS           string               `json:"goos"`
	GOARCH         string               `json:"goarch"`
	Targets        []CompilerTargetView `json:"targets"`
	CrossCompilers []string             `json:"crossCompilers"`
}

// GetCompilerInfo reports the teamserver OS/arch and which targets it can build.
func (a *App) GetCompilerInfo() (CompilerView, error) {
	client, err := a.requireClient()
	if err != nil {
		return CompilerView{}, err
	}
	resp, err := client.RPC.GetCompiler(a.ctx, &commonpb.Empty{})
	if err != nil {
		return CompilerView{}, err
	}
	cv := CompilerView{GOOS: resp.GOOS, GOARCH: resp.GOARCH}
	for _, t := range resp.Targets {
		cv.Targets = append(cv.Targets, CompilerTargetView{
			GOOS: t.GOOS, GOARCH: t.GOARCH, Format: requestFormatFromProto(t.Format),
		})
	}
	for _, cc := range resp.CrossCompilers {
		cv.CrossCompilers = append(cv.CrossCompilers, cc.TargetGOOS+"/"+cc.TargetGOARCH)
	}
	return cv, nil
}

// BuilderView is a registered external builder.
type BuilderView struct {
	Name         string `json:"name"`
	OperatorName string `json:"operatorName"`
	GOOS         string `json:"goos"`
	GOARCH       string `json:"goarch"`
	Templates    string `json:"templates"`
}

// ListBuilders returns external build servers registered with the teamserver.
func (a *App) ListBuilders() ([]BuilderView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.Builders(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]BuilderView, 0, len(resp.Builders))
	for _, b := range resp.Builders {
		out = append(out, BuilderView{
			Name:         b.Name,
			OperatorName: b.OperatorName,
			GOOS:         b.GOOS,
			GOARCH:       b.GOARCH,
			Templates:    strings.Join(b.Templates, ", "),
		})
	}
	return out, nil
}

// ListCAInfo returns the teamserver's certificate-authority certificates.
func (a *App) ListCAInfo() ([]CertView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetCertificateAuthorityInfo(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]CertView, 0, len(resp.Info))
	for _, c := range resp.Info {
		out = append(out, CertView{
			CN: c.CN, Type: c.Type, KeyAlgorithm: c.KeyAlgorithm,
			ValidStart: c.ValidityStart, ValidExpiry: c.ValidityExpiry,
			Created: c.CreationTime, ID: c.ID,
		})
	}
	return out, nil
}

// ─── Threat-monitoring (VirusTotal etc.) ────────────────────────────────────

// MonitorProviderView is one configured monitoring provider.
type MonitorProviderView struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// StartMonitor starts the teamserver's implant/threat monitor loop.
func (a *App) StartMonitor() error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("monitor-start", "", "")
	resp, err := client.RPC.MonitorStart(a.ctx, &commonpb.Empty{})
	if err != nil {
		return err
	}
	if resp != nil && resp.Err != "" {
		return fmt.Errorf("%s", resp.Err)
	}
	return nil
}

// StopMonitor stops the monitor loop.
func (a *App) StopMonitor() error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("monitor-stop", "", "")
	_, err = client.RPC.MonitorStop(a.ctx, &commonpb.Empty{})
	return err
}

// ListMonitorConfig lists configured monitoring providers.
func (a *App) ListMonitorConfig() ([]MonitorProviderView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.MonitorListConfig(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]MonitorProviderView, 0, len(resp.Providers))
	for _, p := range resp.Providers {
		out = append(out, MonitorProviderView{ID: p.ID, Type: p.Type})
	}
	return out, nil
}

// ─── Host database ──────────────────────────────────────────────────────────

// RemoveHostIOC removes an indicator-of-compromise entry from a host record.
func (a *App) RemoveHostIOC(iocID, path, fileHash string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("host-ioc-rm", iocID, path)
	_, err = client.RPC.HostIOCRm(a.ctx, &clientpb.IOC{ID: iocID, Path: path, FileHash: fileHash})
	return err
}

// ─── Monitoring provider config ─────────────────────────────────────────────

// AddMonitorConfig registers a threat-monitoring provider (e.g. VirusTotal).
func (a *App) AddMonitorConfig(providerType, apiKey, apiPassword string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("monitor-add", providerType, "")
	resp, err := client.RPC.MonitorAddConfig(a.ctx, &clientpb.MonitoringProvider{
		Type: providerType, APIKey: apiKey, APIPassword: apiPassword,
	})
	if err != nil {
		return err
	}
	if resp != nil && resp.Err != "" {
		return fmt.Errorf("%s", resp.Err)
	}
	return nil
}

// DelMonitorConfig removes a monitoring provider by ID.
func (a *App) DelMonitorConfig(id string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("monitor-del", id, "")
	_, err = client.RPC.MonitorDelConfig(a.ctx, &clientpb.MonitoringProvider{ID: id})
	return err
}

// ─── Builder Streaming (placeholder — streams are complex in Wails) ───────────

// GetBuilders lists external builders connected to the teamserver.
func (a *App) GetBuilders() ([]map[string]interface{}, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.Builders(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	var result []map[string]interface{}
	for _, b := range resp.Builders {
		result = append(result, map[string]interface{}{
			"name":     b.Name,
			"operator": b.OperatorName,
			"goos":     b.GOOS,
			"goarch":   b.GOARCH,
			"targets":  b.CrossCompilers,
		})
	}
	return result, nil
}
