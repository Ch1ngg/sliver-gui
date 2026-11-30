package app

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"google.golang.org/protobuf/encoding/protojson"
)

// StartStagerListener starts a TCP stager listener that serves a stage built
// from a saved implant profile.
func (a *App) StartStagerListener(host string, port uint32, profileName string) (uint32, error) {
	client, err := a.requireClient()
	if err != nil {
		return 0, err
	}
	resp, err := client.RPC.StartTCPStagerListener(a.ctx, &clientpb.StagerListenerReq{
		Host:        host,
		Port:        port,
		ProfileName: profileName,
	})
	if err != nil {
		return 0, err
	}
	return resp.JobID, nil
}

// ─── Listeners / Jobs ─────────────────────────────────────────────────────────

type JobView struct {
	ID       uint32 `json:"id"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Port     uint32 `json:"port"`
}

func (a *App) ListJobs() ([]JobView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetJobs(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]JobView, 0, len(resp.Active))
	for _, j := range resp.Active {
		out = append(out, JobView{ID: j.ID, Name: j.Name, Protocol: j.Protocol, Port: j.Port})
	}
	return out, nil
}

func (a *App) KillJob(jobID uint32) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.KillJob(a.ctx, &clientpb.KillJobReq{ID: jobID})
	return err
}

type StartMTLSReq struct {
	Host string `json:"host"`
	Port uint32 `json:"port"`
}

func (a *App) StartMTLSListener(req StartMTLSReq) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.StartMTLSListener(a.ctx, &clientpb.MTLSListenerReq{Host: req.Host, Port: req.Port})
	return err
}

type StartHTTPReq struct {
	Host   string `json:"host"`
	Port   uint32 `json:"port"`
	Secure bool   `json:"secure"`
}

func (a *App) StartHTTPListener(req StartHTTPReq) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	if req.Secure {
		_, err = client.RPC.StartHTTPSListener(a.ctx, &clientpb.HTTPListenerReq{Host: req.Host, Port: req.Port})
	} else {
		_, err = client.RPC.StartHTTPListener(a.ctx, &clientpb.HTTPListenerReq{Host: req.Host, Port: req.Port})
	}
	return err
}

type StartDNSReq struct {
	Domains []string `json:"domains"`
}

func (a *App) StartDNSListener(req StartDNSReq) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.StartDNSListener(a.ctx, &clientpb.DNSListenerReq{Domains: req.Domains})
	return err
}

type StartWGReq struct {
	Port    uint32 `json:"port"`
	NPort   uint32 `json:"nPort"`
	KeyPort uint32 `json:"keyPort"`
}

func (a *App) StartWGListener(req StartWGReq) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.StartWGListener(a.ctx, &clientpb.WGListenerReq{Port: req.Port, NPort: req.NPort, KeyPort: req.KeyPort})
	return err
}

// ─── C2 Profiles ─────────────────────────────────────────────────────────────

type C2ProfileView struct {
	Name string `json:"name"`
}

func (a *App) ListC2Profiles() ([]C2ProfileView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	profiles, err := client.ListHTTPC2Profiles(a.ctx)
	if err != nil {
		return nil, err
	}
	out := make([]C2ProfileView, 0, len(profiles))
	for _, p := range profiles {
		out = append(out, C2ProfileView{Name: p.Name})
	}
	return out, nil
}

// ListenerC2Options returns ready-to-use C2 URLs built from the active listeners,
// so the Generate form can offer a dropdown that auto-fills a valid C2 URL. The
// host is taken from the teamserver address the operator connected to.
func (a *App) ListenerC2Options() ([]string, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetJobs(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	host := client.Config.LHost
	out := []string{}
	for _, j := range resp.Active {
		// Job.Protocol is the transport ("tcp"/"udp"); the C2 scheme is in
		// Job.Name ("mtls"/"http"/"https"/"dns"/"wg"). Derive the scheme from the
		// name and skip non-C2 jobs (e.g. the operator/gRPC listener) so we never
		// point an implant at the teamserver's operator port.
		name := strings.ToLower(j.Name)
		var scheme string
		switch {
		case strings.Contains(name, "mtls"):
			scheme = "mtls"
		case strings.Contains(name, "https"):
			scheme = "https"
		case strings.Contains(name, "http"):
			scheme = "http"
		case strings.Contains(name, "dns"):
			scheme = "dns"
		case strings.Contains(name, "wg"), strings.Contains(name, "wireguard"):
			scheme = "wg"
		default:
			continue // not a C2 listener we can build a URL for
		}
		out = append(out, fmt.Sprintf("%s://%s:%d", scheme, host, j.Port))
	}
	return out, nil
}

// HTTPC2View summarises an HTTP C2 profile.
type HTTPC2View struct {
	Name    string `json:"name"`
	ID      string `json:"id"`
	Created int64  `json:"created"`
}

// ListHTTPC2Profiles returns the teamserver's HTTP C2 profiles.
func (a *App) ListHTTPC2Profiles() ([]HTTPC2View, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetHTTPC2Profiles(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]HTTPC2View, 0, len(resp.Configs))
	for _, c := range resp.Configs {
		out = append(out, HTTPC2View{Name: c.Name, ID: c.ID, Created: c.Created})
	}
	return out, nil
}

// ListTrafficEncoders returns the names of installed traffic (WASM) encoders.
func (a *App) ListTrafficEncoders() ([]string, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.TrafficEncoderMap(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(resp.Encoders))
	for name := range resp.Encoders {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// ListShellcodeEncoders returns the names of available shellcode encoders.
func (a *App) ListShellcodeEncoders() ([]string, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.ShellcodeEncoderMap(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(resp.Encoders))
	for name := range resp.Encoders {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// RestartJobs restarts the given listener jobs by ID (Sliver `jobs -k` + restart).
func (a *App) RestartJobs(ids []int) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	jobIDs := make([]uint32, 0, len(ids))
	for _, id := range ids {
		jobIDs = append(jobIDs, uint32(id))
	}
	a.audit.log("restart-jobs", "", fmt.Sprintf("%v", ids))
	_, err = client.RPC.RestartJobs(a.ctx, &clientpb.RestartJobReq{JobIDs: jobIDs})
	return err
}

// ─── HTTP C2 profile viewer ─────────────────────────────────────────────────

// GetHTTPC2Profile returns a full HTTP C2 profile as pretty JSON (read-only).
func (a *App) GetHTTPC2Profile(name string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.GetHTTPC2ProfileByName(a.ctx, &clientpb.C2ProfileReq{Name: name})
	if err != nil {
		return "", err
	}
	b, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(resp)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// SaveHTTPC2Profile validates an edited HTTP C2 profile (protojson) and saves it
// back to the teamserver. overwrite=true updates an existing profile; false
// creates a new one (and fails if the name already exists).
func (a *App) SaveHTTPC2Profile(profileJSON string, overwrite bool) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	var cfg clientpb.HTTPC2Config
	if uerr := protojson.Unmarshal([]byte(profileJSON), &cfg); uerr != nil {
		return fmt.Errorf("invalid profile JSON: %w", uerr)
	}
	if strings.TrimSpace(cfg.Name) == "" {
		return fmt.Errorf("profile must have a \"name\"")
	}
	a.audit.log("c2profile-save", cfg.Name, fmt.Sprintf("overwrite=%v", overwrite))
	_, err = client.RPC.SaveHTTPC2Profile(a.ctx, &clientpb.HTTPC2ConfigReq{
		Overwrite: overwrite,
		C2Config:  &cfg,
	})
	return err
}
