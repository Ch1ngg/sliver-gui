package app

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"google.golang.org/grpc"
)

type fakeListenerRPC struct {
	rpcpb.SliverRPCClient
	calls int

	mtlsReq *clientpb.MTLSListenerReq
	wgReq   *clientpb.WGListenerReq
	dnsReq  *clientpb.DNSListenerReq
	httpReq *clientpb.HTTPListenerReq

	httpsCert      []byte
	httpsKey       []byte
	httpsCertAlias []byte
	httpsKeyAlias  []byte

	jobs   *clientpb.Jobs
	killed []uint32

	profiles    *clientpb.ImplantProfiles
	generateReq *clientpb.GenerateReq
	generate    *clientpb.Generate
	generated   []byte

	stageReq       *clientpb.StagerListenerReq
	stageData      []byte
	stageDataAlias []byte
}

func (f *fakeListenerRPC) StartMTLSListener(_ context.Context, req *clientpb.MTLSListenerReq, _ ...grpc.CallOption) (*clientpb.ListenerJob, error) {
	f.calls++
	f.mtlsReq = req
	return &clientpb.ListenerJob{JobID: 11}, nil
}

func (f *fakeListenerRPC) StartWGListener(_ context.Context, req *clientpb.WGListenerReq, _ ...grpc.CallOption) (*clientpb.ListenerJob, error) {
	f.calls++
	f.wgReq = req
	return &clientpb.ListenerJob{JobID: 12}, nil
}

func (f *fakeListenerRPC) StartDNSListener(_ context.Context, req *clientpb.DNSListenerReq, _ ...grpc.CallOption) (*clientpb.ListenerJob, error) {
	f.calls++
	f.dnsReq = req
	return &clientpb.ListenerJob{JobID: 13}, nil
}

func (f *fakeListenerRPC) StartHTTPListener(_ context.Context, req *clientpb.HTTPListenerReq, _ ...grpc.CallOption) (*clientpb.ListenerJob, error) {
	f.calls++
	f.httpReq = req
	return &clientpb.ListenerJob{JobID: 14}, nil
}

func (f *fakeListenerRPC) StartHTTPSListener(_ context.Context, req *clientpb.HTTPListenerReq, _ ...grpc.CallOption) (*clientpb.ListenerJob, error) {
	f.calls++
	f.httpReq = req
	f.httpsCertAlias = req.Cert
	f.httpsKeyAlias = req.Key
	f.httpsCert = append([]byte(nil), req.Cert...)
	f.httpsKey = append([]byte(nil), req.Key...)
	return &clientpb.ListenerJob{JobID: 15}, nil
}

func (f *fakeListenerRPC) GetJobs(_ context.Context, _ *commonpb.Empty, _ ...grpc.CallOption) (*clientpb.Jobs, error) {
	f.calls++
	if f.jobs == nil {
		return &clientpb.Jobs{}, nil
	}
	return f.jobs, nil
}

func (f *fakeListenerRPC) KillJob(_ context.Context, req *clientpb.KillJobReq, _ ...grpc.CallOption) (*clientpb.KillJob, error) {
	f.calls++
	f.killed = append(f.killed, req.ID)
	return &clientpb.KillJob{Success: true}, nil
}

func (f *fakeListenerRPC) ImplantProfiles(_ context.Context, _ *commonpb.Empty, _ ...grpc.CallOption) (*clientpb.ImplantProfiles, error) {
	f.calls++
	if f.profiles == nil {
		return &clientpb.ImplantProfiles{}, nil
	}
	return f.profiles, nil
}

func (f *fakeListenerRPC) Generate(_ context.Context, req *clientpb.GenerateReq, _ ...grpc.CallOption) (*clientpb.Generate, error) {
	f.calls++
	f.generateReq = req
	if f.generate != nil && f.generate.File != nil {
		f.generated = f.generate.File.Data
	}
	return f.generate, nil
}

func (f *fakeListenerRPC) StartTCPStagerListener(_ context.Context, req *clientpb.StagerListenerReq, _ ...grpc.CallOption) (*clientpb.StagerListener, error) {
	f.calls++
	f.stageReq = req
	f.stageDataAlias = req.Data
	f.stageData = append([]byte(nil), req.Data...)
	return &clientpb.StagerListener{JobID: 16}, nil
}

func newListenerTestApp(rpc *fakeListenerRPC) *App {
	return &App{
		ctx:              context.Background(),
		client:           &sliverclient.Client{RPC: rpc},
		certificatePairs: make(map[string]*certificatePair),
	}
}

func TestStartListenerMapsProtocols(t *testing.T) {
	tests := []struct {
		name  string
		req   ListenerRequest
		jobID uint32
		check func(*testing.T, *fakeListenerRPC)
	}{
		{
			name:  "mtls",
			req:   ListenerRequest{Kind: "mtls", Host: " 127.0.0.1 ", Port: 8888},
			jobID: 11,
			check: func(t *testing.T, rpc *fakeListenerRPC) {
				if rpc.mtlsReq.Host != "127.0.0.1" || rpc.mtlsReq.Port != 8888 {
					t.Fatalf("mTLS request = %+v", rpc.mtlsReq)
				}
			},
		},
		{
			name: "wireguard",
			req: ListenerRequest{Kind: "wireguard", Host: " 0.0.0.0 ", Port: 53, TunnelIP: " 100.64.0.1 ",
				TCPCommsPort: 8888, KeyExchangePort: 1337},
			jobID: 12,
			check: func(t *testing.T, rpc *fakeListenerRPC) {
				want := &clientpb.WGListenerReq{Host: "0.0.0.0", Port: 53, TunIP: "100.64.0.1", NPort: 8888, KeyPort: 1337}
				if !reflect.DeepEqual(rpc.wgReq, want) {
					t.Fatalf("WG request = %+v, want %+v", rpc.wgReq, want)
				}
			},
		},
		{
			name: "dns",
			req: ListenerRequest{Kind: "dns", Host: " 0.0.0.0 ", Port: 53,
				Domains: "example.com, two.example.\nthree.example", Canaries: true, EnforceOTP: true},
			jobID: 13,
			check: func(t *testing.T, rpc *fakeListenerRPC) {
				want := []string{"example.com.", "two.example.", "three.example."}
				if !reflect.DeepEqual(rpc.dnsReq.Domains, want) || !rpc.dnsReq.Canaries || !rpc.dnsReq.EnforceOTP || rpc.dnsReq.Host != "0.0.0.0" || rpc.dnsReq.Port != 53 {
					t.Fatalf("DNS request = %+v", rpc.dnsReq)
				}
			},
		},
		{
			name: "http",
			req: ListenerRequest{Kind: "http", Host: " 0.0.0.0 ", Port: 80, Domain: "www.example.com.",
				Website: " landing ", EnforceOTP: true, LongPollTimeoutSeconds: 2, LongPollJitterSeconds: 3},
			jobID: 14,
			check: func(t *testing.T, rpc *fakeListenerRPC) {
				want := &clientpb.HTTPListenerReq{Domain: "www.example.com", Host: "0.0.0.0", Port: 80,
					Website: " landing ", EnforceOTP: true, LongPollTimeout: 2 * int64(time.Second), LongPollJitter: 3 * int64(time.Second)}
				if !reflect.DeepEqual(rpc.httpReq, want) {
					t.Fatalf("HTTP request = %+v, want %+v", rpc.httpReq, want)
				}
			},
		},
		{
			name: "https acme and jarm",
			req: ListenerRequest{Kind: "https", Host: "0.0.0.0", Port: 443, Domain: "www.example.com",
				Website: "landing", EnforceOTP: true, LongPollTimeoutSeconds: 1, LongPollJitterSeconds: 2,
				ACME: true, RandomizeJARM: true},
			jobID: 15,
			check: func(t *testing.T, rpc *fakeListenerRPC) {
				if !rpc.httpReq.Secure || !rpc.httpReq.ACME || !rpc.httpReq.RandomizeJARM || !rpc.httpReq.EnforceOTP ||
					rpc.httpReq.LongPollTimeout != int64(time.Second) || rpc.httpReq.LongPollJitter != 2*int64(time.Second) {
					t.Fatalf("HTTPS request = %+v", rpc.httpReq)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rpc := &fakeListenerRPC{}
			result, err := newListenerTestApp(rpc).StartListener(test.req)
			if err != nil {
				t.Fatal(err)
			}
			if result.Job.ID != test.jobID || result.Job.Port != test.req.Port || result.Job.Name != test.req.Kind {
				t.Fatalf("result = %+v", result.Job)
			}
			if rpc.calls != 1 {
				t.Fatalf("RPC calls = %d, want 1", rpc.calls)
			}
			test.check(t, rpc)
		})
	}
}

func TestStartListenerRejectsInvalidInputBeforeRPC(t *testing.T) {
	valid := map[string]ListenerRequest{
		"mtls":      {Kind: "mtls", Host: "0.0.0.0", Port: 8888},
		"wireguard": {Kind: "wireguard", Host: "0.0.0.0", Port: 53, TunnelIP: "100.64.0.1", TCPCommsPort: 8888, KeyExchangePort: 1337},
		"dns":       {Kind: "dns", Host: "0.0.0.0", Port: 53, Domains: "example.com"},
		"http":      {Kind: "http", Host: "0.0.0.0", Port: 80},
		"https":     {Kind: "https", Host: "0.0.0.0", Port: 443},
		"stage":     {Kind: "stage", Host: "0.0.0.0", Port: 8443, ProfileName: "stage", Compression: "none"},
	}
	tests := []struct {
		name   string
		kind   string
		mutate func(*ListenerRequest)
	}{
		{name: "protocol", kind: "mtls", mutate: func(r *ListenerRequest) { r.Kind = "bogus" }},
		{name: "empty host", kind: "mtls", mutate: func(r *ListenerRequest) { r.Host = " " }},
		{name: "control host", kind: "mtls", mutate: func(r *ListenerRequest) { r.Host = "bad\x00host" }},
		{name: "zero port", kind: "mtls", mutate: func(r *ListenerRequest) { r.Port = 0 }},
		{name: "large port", kind: "mtls", mutate: func(r *ListenerRequest) { r.Port = 65536 }},
		{name: "WG tunnel", kind: "wireguard", mutate: func(r *ListenerRequest) { r.TunnelIP = "not-an-ip" }},
		{name: "WG auxiliary port", kind: "wireguard", mutate: func(r *ListenerRequest) { r.TCPCommsPort = 0 }},
		{name: "WG duplicate ports", kind: "wireguard", mutate: func(r *ListenerRequest) { r.KeyExchangePort = r.TCPCommsPort }},
		{name: "DNS missing domain", kind: "dns", mutate: func(r *ListenerRequest) { r.Domains = " , " }},
		{name: "DNS invalid domain", kind: "dns", mutate: func(r *ListenerRequest) { r.Domains = "-bad.example" }},
		{name: "HTTP invalid domain", kind: "http", mutate: func(r *ListenerRequest) { r.Domain = "bad..example" }},
		{name: "HTTP negative timeout", kind: "http", mutate: func(r *ListenerRequest) { r.LongPollTimeoutSeconds = -1 }},
		{name: "HTTP overflowing jitter", kind: "http", mutate: func(r *ListenerRequest) { r.LongPollJitterSeconds = 1 << 62 }},
		{name: "HTTP certificate", kind: "http", mutate: func(r *ListenerRequest) { r.CertificateToken = "secret-capability" }},
		{name: "HTTPS ACME and certificate", kind: "https", mutate: func(r *ListenerRequest) { r.ACME = true; r.Domain = "example.com"; r.CertificateToken = "token" }},
		{name: "HTTPS ACME without domain", kind: "https", mutate: func(r *ListenerRequest) { r.ACME = true }},
		{name: "stage missing profile", kind: "stage", mutate: func(r *ListenerRequest) { r.ProfileName = " " }},
		{name: "stage compression", kind: "stage", mutate: func(r *ListenerRequest) { r.Compression = "brotli" }},
		{name: "stage AES and RC4", kind: "stage", mutate: func(r *ListenerRequest) { r.AESKey = "0123456789abcdef"; r.RC4Key = "key" }},
		{name: "stage AES key", kind: "stage", mutate: func(r *ListenerRequest) { r.AESKey = "short" }},
		{name: "stage IV without key", kind: "stage", mutate: func(r *ListenerRequest) { r.AESIV = "0000000000000000" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := valid[test.kind]
			test.mutate(&req)
			rpc := &fakeListenerRPC{}
			if _, err := newListenerTestApp(rpc).StartListener(req); err == nil {
				t.Fatal("StartListener succeeded, want validation error")
			}
			if rpc.calls != 0 {
				t.Fatalf("RPC calls = %d, want 0", rpc.calls)
			}
		})
	}
}

func TestLegacyListenerMethodsRemainCompatible(t *testing.T) {
	rpc := &fakeListenerRPC{}
	app := newListenerTestApp(rpc)
	if err := app.StartDNSListener(StartDNSReq{Domains: []string{"legacy.example"}}); err != nil {
		t.Fatal(err)
	}
	if rpc.dnsReq.Host != "" || rpc.dnsReq.Port != 0 || !reflect.DeepEqual(rpc.dnsReq.Domains, []string{"legacy.example"}) {
		t.Fatalf("legacy DNS request changed: %+v", rpc.dnsReq)
	}
	if err := app.StartHTTPListener(StartHTTPReq{Host: "0.0.0.0", Port: 443, Secure: true}); err != nil {
		t.Fatal(err)
	}
	if !rpc.httpReq.Secure {
		t.Fatal("legacy HTTPS request did not set Secure")
	}
}

func TestListJobsAndStopJobsUseExactFieldsAndIDs(t *testing.T) {
	rpc := &fakeListenerRPC{jobs: &clientpb.Jobs{Active: []*clientpb.Job{{
		ID: 7, Name: "dns", Description: "authoritative DNS", Protocol: "udp", Port: 53,
		Domains: []string{"example.com."}, ProfileName: "profile-7",
	}}}}
	app := newListenerTestApp(rpc)
	jobs, err := app.ListJobs()
	if err != nil {
		t.Fatal(err)
	}
	want := []JobView{{ID: 7, Name: "dns", Description: "authoritative DNS", Protocol: "udp", Port: 53,
		Domains: []string{"example.com."}, ProfileName: "profile-7"}}
	if !reflect.DeepEqual(jobs, want) {
		t.Fatalf("jobs = %+v, want %+v", jobs, want)
	}
	if err := app.StopJobs([]uint32{9, 3, 9}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rpc.killed, []uint32{9, 3, 9}) {
		t.Fatalf("stopped IDs = %v", rpc.killed)
	}
}

func TestCertificatePairNativeSelectionValidationAndSingleUse(t *testing.T) {
	certPEM, keyPEM := makeCertificatePair(t)
	expectedCert := bytes.Clone(certPEM)
	expectedKey := bytes.Clone(keyPEM)
	_, otherKey := makeCertificatePair(t)
	dir := t.TempDir()
	certPath := filepath.Join(dir, "listener-cert.pem")
	keyPath := filepath.Join(dir, "listener-key.pem")
	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}

	rpc := &fakeListenerRPC{}
	app := newListenerTestApp(rpc)
	paths := []string{certPath, keyPath}
	app.openFileDialog = func(runtime.OpenDialogOptions) (string, error) {
		path := paths[0]
		paths = paths[1:]
		return path, nil
	}
	selection, err := app.ChooseCertificatePair()
	if err != nil {
		t.Fatal(err)
	}
	if selection.Token == "" || selection.CertificateName != "listener-cert.pem" || selection.KeyName != "listener-key.pem" {
		t.Fatalf("selection = %+v", selection)
	}
	serialized, err := json.Marshal(selection)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(serialized), "PRIVATE KEY") || strings.Contains(string(serialized), "BEGIN CERTIFICATE") {
		t.Fatalf("secret returned to frontend: %s", serialized)
	}

	app.certificateMu.Lock()
	pair := app.certificatePairs[selection.Token]
	app.certificateMu.Unlock()
	if pair == nil {
		t.Fatal("certificate pair was not retained in Go")
	}
	result, err := app.StartListener(ListenerRequest{Kind: "https", Host: "0.0.0.0", Port: 443, CertificateToken: selection.Token})
	if err != nil {
		t.Fatal(err)
	}
	if result.Job.ID != 15 || !bytes.Equal(rpc.httpsCert, expectedCert) || !bytes.Equal(rpc.httpsKey, expectedKey) {
		t.Fatalf("HTTPS certificate mapping failed: %+v", rpc.httpReq)
	}
	if !allZero(pair.cert) || !allZero(pair.key) || !allZero(rpc.httpsCertAlias) || !allZero(rpc.httpsKeyAlias) {
		t.Fatal("certificate or private key buffer was not cleared")
	}
	if _, err := app.StartListener(ListenerRequest{Kind: "https", Host: "0.0.0.0", Port: 443, CertificateToken: selection.Token}); err == nil {
		t.Fatal("expired one-time certificate token was accepted twice")
	}
	if rpc.calls != 1 {
		t.Fatalf("HTTPS RPC calls = %d, want 1", rpc.calls)
	}

	invalidCert := bytes.Clone(expectedCert)
	invalidKey := bytes.Clone(otherKey)
	if _, err := app.storeCertificatePair(invalidCert, invalidKey, "cert", "key", time.Minute); err == nil {
		t.Fatal("mismatched certificate and key were accepted")
	}
	if !allZero(invalidCert) || !allZero(invalidKey) {
		t.Fatal("invalid certificate buffers were not cleared")
	}
}

func TestCertificatePairExpiryAndDisconnectClearSecrets(t *testing.T) {
	certPEM, keyPEM := makeCertificatePair(t)
	app := newListenerTestApp(&fakeListenerRPC{})
	selection, err := app.storeCertificatePair(certPEM, keyPEM, "cert", "key", 15*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		app.certificateMu.Lock()
		_, present := app.certificatePairs[selection.Token]
		app.certificateMu.Unlock()
		if !present {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("certificate capability did not expire")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !allZero(certPEM) || !allZero(keyPEM) {
		t.Fatal("expiry did not clear certificate buffers")
	}

	certPEM, keyPEM = makeCertificatePair(t)
	selection, err = app.storeCertificatePair(certPEM, keyPEM, "cert", "key", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	app.Disconnect()
	if !allZero(certPEM) || !allZero(keyPEM) {
		t.Fatal("disconnect did not clear certificate buffers")
	}
	app.certificateMu.Lock()
	_, present := app.certificatePairs[selection.Token]
	app.certificateMu.Unlock()
	if present {
		t.Fatal("disconnect retained certificate capability")
	}
}

func TestListenerC2URLsPrefersListenerDomains(t *testing.T) {
	jobs := []*clientpb.Job{
		{Name: "https", Port: 443, Domains: []string{"c2.example.com."}},
		{Name: "https", Port: 443, Domains: []string{"c2.example.com"}},
		{Name: "http", Port: 80, Domains: []string{""}},
		{Name: "mtls", Port: 8888},
		{Name: "dns", Port: 53, Domains: []string{"dns.example.com."}},
		{Name: "grpc", Port: 31337},
	}
	got := listenerC2URLs(jobs, "203.0.113.9")
	want := []string{
		"https://c2.example.com:443",
		"http://203.0.113.9:80",
		"mtls://203.0.113.9:8888",
		"dns://dns.example.com:53",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("listenerC2URLs() = %#v, want %#v", got, want)
	}

	ipv6 := listenerC2URLs([]*clientpb.Job{{Name: "mtls", Port: 8888}}, "2001:db8::1")
	if !reflect.DeepEqual(ipv6, []string{"mtls://[2001:db8::1]:8888"}) {
		t.Fatalf("IPv6 fallback = %#v", ipv6)
	}
}

func makeCertificatePair(t *testing.T) ([]byte, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "listener.test"},
		NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
}

func allZero(data []byte) bool {
	for _, value := range data {
		if value != 0 {
			return false
		}
	}
	return true
}
