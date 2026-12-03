package app

import (
	"errors"
	"fmt"
	"math"
	"net"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"google.golang.org/protobuf/encoding/protojson"
)

// ListenerRequest is the complete set of listener options exposed to the UI.
// Only fields belonging to Kind are used; HTTPS certificate material is always
// referenced by a one-time Go-side capability token.
type ListenerRequest struct {
	Kind string `json:"kind"`
	Host string `json:"host"`
	Port uint32 `json:"port"`

	TunnelIP        string `json:"tunnelIp"`
	TCPCommsPort    uint32 `json:"tcpCommsPort"`
	KeyExchangePort uint32 `json:"keyExchangePort"`

	Domains    string `json:"domains"`
	Canaries   bool   `json:"canaries"`
	EnforceOTP bool   `json:"enforceOtp"`

	Domain                 string `json:"domain"`
	Website                string `json:"website"`
	LongPollTimeoutSeconds int64  `json:"longPollTimeoutSeconds"`
	LongPollJitterSeconds  int64  `json:"longPollJitterSeconds"`
	ACME                   bool   `json:"acme"`
	RandomizeJARM          bool   `json:"randomizeJarm"`
	CertificateToken       string `json:"certificateToken"`
	ProfileName            string `json:"profileName"`
	Compression            string `json:"compression"`
	AESKey                 string `json:"aesKey"`
	AESIV                  string `json:"aesIv"`
	RC4Key                 string `json:"rc4Key"`
}

// StartListenerResult contains the confirmed job ID and a useful inventory
// fallback. The next ListJobs call replaces it with the teamserver's record.
type StartListenerResult struct {
	Job JobView `json:"job"`
}

// StartListener validates and starts any supported listener protocol.
func (a *App) StartListener(req ListenerRequest) (StartListenerResult, error) {
	domains, longPollTimeout, longPollJitter, err := validateListenerRequest(&req)
	if err != nil {
		return StartListenerResult{}, err
	}
	client, err := a.requireClient()
	if err != nil {
		return StartListenerResult{}, err
	}

	var jobID uint32
	switch req.Kind {
	case "mtls":
		var response *clientpb.ListenerJob
		response, err = client.RPC.StartMTLSListener(a.ctx, &clientpb.MTLSListenerReq{Host: req.Host, Port: req.Port})
		if response != nil {
			jobID = response.JobID
		}
	case "wireguard":
		var response *clientpb.ListenerJob
		response, err = client.RPC.StartWGListener(a.ctx, &clientpb.WGListenerReq{
			Host: req.Host, Port: req.Port, TunIP: req.TunnelIP,
			NPort: req.TCPCommsPort, KeyPort: req.KeyExchangePort,
		})
		if response != nil {
			jobID = response.JobID
		}
	case "dns":
		var response *clientpb.ListenerJob
		response, err = client.RPC.StartDNSListener(a.ctx, &clientpb.DNSListenerReq{
			Host: req.Host, Port: req.Port, Domains: domains,
			Canaries: req.Canaries, EnforceOTP: req.EnforceOTP,
		})
		if response != nil {
			jobID = response.JobID
		}
	case "http", "https":
		request := &clientpb.HTTPListenerReq{
			Domain: req.Domain, Host: req.Host, Port: req.Port, Secure: req.Kind == "https",
			Website: req.Website, ACME: req.ACME, EnforceOTP: req.EnforceOTP,
			LongPollTimeout: longPollTimeout, LongPollJitter: longPollJitter,
			RandomizeJARM: req.RandomizeJARM,
		}
		var pair *certificatePair
		if req.CertificateToken != "" {
			pair, err = a.consumeCertificatePair(req.CertificateToken)
			if err != nil {
				return StartListenerResult{}, err
			}
			defer pair.clear()
			request.Cert = pair.cert
			request.Key = pair.key
		}
		var response *clientpb.ListenerJob
		if req.Kind == "https" {
			response, err = client.RPC.StartHTTPSListener(a.ctx, request)
		} else {
			response, err = client.RPC.StartHTTPListener(a.ctx, request)
		}
		if response != nil {
			jobID = response.JobID
		}
	case "stage":
		jobID, err = a.startStageListener(client, req)
	}
	if err != nil {
		return StartListenerResult{}, err
	}
	return StartListenerResult{Job: JobView{
		ID: jobID, Name: req.Kind, Description: "Listener starting", Protocol: req.Kind,
		Port: req.Port, Domains: domains, ProfileName: req.ProfileName,
	}}, nil
}

func validateListenerRequest(req *ListenerRequest) ([]string, int64, int64, error) {
	req.Kind = strings.ToLower(strings.TrimSpace(req.Kind))
	switch req.Kind {
	case "mtls", "wireguard", "dns", "http", "https", "stage":
	default:
		return nil, 0, 0, fmt.Errorf("unsupported listener protocol %q", req.Kind)
	}
	req.Host = strings.TrimSpace(req.Host)
	if req.Host == "" || strings.IndexFunc(req.Host, unicode.IsControl) >= 0 {
		return nil, 0, 0, fmt.Errorf("listener host is invalid")
	}
	if err := validateListenerPort(req.Port, "Listener port"); err != nil {
		return nil, 0, 0, err
	}
	if req.Kind == "wireguard" {
		tunnelIP, err := netip.ParseAddr(strings.TrimSpace(req.TunnelIP))
		if err != nil || !tunnelIP.Is4() {
			return nil, 0, 0, fmt.Errorf("WireGuard tunnel IP must be an IPv4 address")
		}
		req.TunnelIP = tunnelIP.String()
		if err := validateListenerPort(req.TCPCommsPort, "WireGuard TCP comms port"); err != nil {
			return nil, 0, 0, err
		}
		if err := validateListenerPort(req.KeyExchangePort, "WireGuard key exchange port"); err != nil {
			return nil, 0, 0, err
		}
		if req.TCPCommsPort == req.KeyExchangePort {
			return nil, 0, 0, fmt.Errorf("WireGuard key exchange and TCP comms ports must differ")
		}
	}

	var domains []string
	if req.Kind == "dns" {
		for _, domain := range strings.FieldsFunc(req.Domains, func(r rune) bool { return r == ',' || unicode.IsSpace(r) }) {
			domain = strings.TrimSpace(domain)
			if !validListenerDNSName(domain) {
				return nil, 0, 0, fmt.Errorf("invalid DNS domain %q", domain)
			}
			domains = append(domains, strings.TrimSuffix(domain, ".")+".")
		}
		if len(domains) == 0 {
			return nil, 0, 0, fmt.Errorf("at least one DNS domain is required")
		}
	}

	var timeout, jitter int64
	if req.Kind == "http" || req.Kind == "https" {
		req.Domain = strings.TrimSuffix(strings.TrimSpace(req.Domain), ".")
		if req.Domain != "" && !validListenerDNSName(req.Domain) {
			return nil, 0, 0, fmt.Errorf("listener domain is invalid")
		}
		var err error
		timeout, err = listenerSecondsToNanoseconds(req.LongPollTimeoutSeconds)
		if err != nil {
			return nil, 0, 0, err
		}
		jitter, err = listenerSecondsToNanoseconds(req.LongPollJitterSeconds)
		if err != nil {
			return nil, 0, 0, err
		}
		if req.Kind == "http" && (req.ACME || req.RandomizeJARM || req.CertificateToken != "") {
			return nil, 0, 0, fmt.Errorf("ACME, JARM randomization, and certificate capabilities require HTTPS")
		}
		if req.Kind == "https" && req.ACME && req.Domain == "" {
			return nil, 0, 0, fmt.Errorf("ACME requires a domain name")
		}
		if req.Kind == "https" && req.ACME && req.CertificateToken != "" {
			return nil, 0, 0, fmt.Errorf("choose ACME or a certificate pair, not both")
		}
	}
	if req.Kind == "stage" {
		req.ProfileName = strings.TrimSpace(req.ProfileName)
		if req.ProfileName == "" {
			return nil, 0, 0, fmt.Errorf("a stage profile is required")
		}
		if req.Compression == "" {
			req.Compression = "none"
		}
		if err := validateStageOptions(stageOptions{
			Compression: req.Compression, AESKey: req.AESKey, AESIV: req.AESIV, RC4Key: req.RC4Key,
		}); err != nil {
			return nil, 0, 0, err
		}
	}
	return domains, timeout, jitter, nil
}

func validateListenerPort(port uint32, label string) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535", label)
	}
	return nil
}

func listenerSecondsToNanoseconds(seconds int64) (int64, error) {
	if seconds < 0 || seconds > math.MaxInt64/int64(time.Second) {
		return 0, fmt.Errorf("listener durations must be non-negative whole seconds that fit in nanoseconds")
	}
	return seconds * int64(time.Second), nil
}

func validListenerDNSName(domain string) bool {
	domain = strings.TrimSuffix(strings.TrimSpace(domain), ".")
	if domain == "" || len(domain) > 253 || strings.IndexFunc(domain, unicode.IsControl) >= 0 {
		return false
	}
	for _, label := range strings.Split(domain, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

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
	ID          uint32   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Protocol    string   `json:"protocol"`
	Port        uint32   `json:"port"`
	Domains     []string `json:"domains"`
	ProfileName string   `json:"profileName"`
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
		out = append(out, JobView{
			ID: j.ID, Name: j.Name, Description: j.Description, Protocol: j.Protocol,
			Port: j.Port, Domains: append([]string(nil), j.Domains...), ProfileName: j.ProfileName,
		})
	}
	return out, nil
}

// StopJobs stops only the supplied, reviewed job IDs. It attempts every ID and
// joins failures so one missing job cannot leave the remaining selection alive.
func (a *App) StopJobs(ids []uint32) error {
	if len(ids) == 0 {
		return nil
	}
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	var failures []error
	for _, id := range ids {
		if _, err := client.RPC.KillJob(a.ctx, &clientpb.KillJobReq{ID: id}); err != nil {
			failures = append(failures, fmt.Errorf("stop job %d: %w", id, err))
		}
	}
	return errors.Join(failures...)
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
		_, err = client.RPC.StartHTTPSListener(a.ctx, &clientpb.HTTPListenerReq{Host: req.Host, Port: req.Port, Secure: true})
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
// so the Generate form can offer a dropdown that auto-fills a valid C2 URL.
func (a *App) ListenerC2Options() ([]string, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetJobs(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	return listenerC2URLs(resp.Active, client.Config.LHost), nil
}

// listenerC2URLs derives implant endpoints from listener jobs. HTTP, HTTPS and
// DNS listeners advertise their configured domain in Job.Domains; use that
// domain instead of the teamserver address, otherwise generated implants would
// call back to the operator IP and bypass the listener domain/CDN.
func listenerC2URLs(jobs []*clientpb.Job, fallbackHost string) []string {
	fallbackHost = strings.TrimSpace(fallbackHost)
	out := []string{}
	seen := map[string]bool{}
	for _, j := range jobs {
		if j == nil {
			continue
		}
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
			continue // non-C2 job (e.g. the operator/gRPC listener)
		}
		host := fallbackHost
		if scheme == "http" || scheme == "https" || scheme == "dns" {
			for _, domain := range j.Domains {
				if candidate := strings.TrimSuffix(strings.TrimSpace(domain), "."); candidate != "" {
					host = candidate
					break
				}
			}
		}
		if host == "" {
			continue
		}
		endpoint := scheme + "://" + net.JoinHostPort(host, strconv.FormatUint(uint64(j.Port), 10))
		if seen[endpoint] {
			continue
		}
		seen[endpoint] = true
		out = append(out, endpoint)
	}
	return out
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
