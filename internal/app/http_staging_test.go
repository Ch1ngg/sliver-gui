package app

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"google.golang.org/grpc"
)

type fakeHTTPStagingRPC struct {
	rpcpb.SliverRPCClient

	builds *clientpb.ImplantBuilds
	jobs   *clientpb.Jobs

	buildCalls int
	jobCalls   int
	stageReqs  []*clientpb.ImplantStageReq
}

func (f *fakeHTTPStagingRPC) ImplantBuilds(context.Context, *commonpb.Empty, ...grpc.CallOption) (*clientpb.ImplantBuilds, error) {
	f.buildCalls++
	return f.builds, nil
}

func (f *fakeHTTPStagingRPC) GetJobs(context.Context, *commonpb.Empty, ...grpc.CallOption) (*clientpb.Jobs, error) {
	f.jobCalls++
	return f.jobs, nil
}

func (f *fakeHTTPStagingRPC) StageImplantBuild(_ context.Context, req *clientpb.ImplantStageReq, _ ...grpc.CallOption) (*commonpb.Empty, error) {
	f.stageReqs = append(f.stageReqs, &clientpb.ImplantStageReq{Build: append([]string{}, req.Build...)})
	return &commonpb.Empty{}, nil
}

func newHTTPStagingTestApp(rpc *fakeHTTPStagingRPC) *App {
	return &App{
		ctx: context.Background(),
		client: &sliverclient.Client{
			RPC:    rpc,
			Config: sliverclient.OperatorConfig{LHost: "192.0.2.10"},
		},
	}
}

func TestGetBuildHistoryIncludesStagingMetadata(t *testing.T) {
	rpc := &fakeHTTPStagingRPC{builds: &clientpb.ImplantBuilds{
		Configs: map[string]*clientpb.ImplantConfig{
			"alpha": {GOOS: "linux", GOARCH: "amd64", Format: clientpb.OutputFormat_EXECUTABLE, IsBeacon: true, C2: []*clientpb.ImplantC2{{URL: "https://c2.example"}}},
			"beta":  {GOOS: "windows", GOARCH: "386", Format: clientpb.OutputFormat_SHARED_LIB},
		},
		ResourceIDs: map[string]*clientpb.ResourceID{
			"alpha": {Name: "alpha", Value: 123456},
		},
		Staged: map[string]bool{"alpha": true, "beta": false},
	}}

	builds, err := newHTTPStagingTestApp(rpc).GetBuildHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(builds) != 2 {
		t.Fatalf("build count = %d, want 2", len(builds))
	}
	byName := make(map[string]BuildView, len(builds))
	for _, build := range builds {
		byName[build.Name] = build
	}
	alpha := byName["alpha"]
	if !alpha.Staged || alpha.ResourceID != 123456 {
		t.Errorf("alpha staging metadata = staged %v, ResourceID %d", alpha.Staged, alpha.ResourceID)
	}
	if !reflect.DeepEqual(alpha.C2URLs, []string{"https://c2.example"}) || alpha.GOOS != "linux" || alpha.GOARCH != "amd64" || alpha.Mode != "beacon" {
		t.Errorf("existing build fields changed: %+v", alpha)
	}
	beta := byName["beta"]
	if beta.Staged || beta.ResourceID != 0 || beta.Mode != "session" {
		t.Errorf("beta staging metadata = staged %v, ResourceID %d", beta.Staged, beta.ResourceID)
	}
}

func TestSetStagedBuildsUsesExactReplaceAllSelection(t *testing.T) {
	tests := []struct {
		name  string
		names []string
	}{
		{name: "selected names", names: []string{"second", "first", "second"}},
		{name: "empty selection unstages everything", names: []string{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rpc := &fakeHTTPStagingRPC{}
			if err := newHTTPStagingTestApp(rpc).SetStagedBuilds(test.names); err != nil {
				t.Fatal(err)
			}
			if len(rpc.stageReqs) != 1 {
				t.Fatalf("StageImplantBuild calls = %d, want 1", len(rpc.stageReqs))
			}
			if got := rpc.stageReqs[0].Build; !reflect.DeepEqual(got, test.names) {
				t.Fatalf("StageImplantBuild build list = %#v, want exact %#v", got, test.names)
			}
		})
	}
}

func TestListHTTPStagingBuildsURLsFromActiveHTTPJobs(t *testing.T) {
	rpc := &fakeHTTPStagingRPC{
		builds: &clientpb.ImplantBuilds{
			Configs: map[string]*clientpb.ImplantConfig{
				"staged":   {GOOS: "linux"},
				"unstaged": {GOOS: "windows"},
			},
			ResourceIDs: map[string]*clientpb.ResourceID{
				"staged":   {Value: 42},
				"unstaged": {Value: 99},
			},
			Staged: map[string]bool{"staged": true, "unstaged": false},
		},
		jobs: &clientpb.Jobs{Active: []*clientpb.Job{
			{ID: 1, Name: "https", Protocol: "tcp", Port: 443, Domains: []string{"two.example", "one.example"}},
			{ID: 2, Name: "http", Protocol: "tcp", Port: 8080},
			{ID: 3, Name: "mtls", Protocol: "tcp", Port: 8888, Domains: []string{"not-http.example"}},
			{ID: 4, Name: "dns", Protocol: "udp", Port: 53, Domains: []string{"also-not-http.example"}},
		}},
	}

	cards, err := newHTTPStagingTestApp(rpc).ListHTTPStaging()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 {
		t.Fatalf("staging card count = %d, want 1: %+v", len(cards), cards)
	}
	card := cards[0]
	if card.Name != "staged" || card.ResourceID != 42 || card.Error != "" {
		t.Fatalf("staging card = %+v", card)
	}
	want := []string{
		"http://192.0.2.10:8080/stage?id=42",
		"https://one.example:443/stage?id=42",
		"https://two.example:443/stage?id=42",
	}
	if !reflect.DeepEqual(card.URLs, want) {
		t.Fatalf("staging URLs = %#v, want %#v", card.URLs, want)
	}
	for _, rawURL := range card.URLs {
		parsed, err := url.Parse(rawURL)
		if err != nil {
			t.Fatalf("invalid staging URL %q: %v", rawURL, err)
		}
		if parsed.Path != "/stage" || parsed.Query().Get("id") != "42" {
			t.Errorf("staging URL path/query = %q / %q", parsed.Path, parsed.RawQuery)
		}
		if _, err := strconv.ParseUint(parsed.Query().Get("id"), 10, 64); err != nil {
			t.Errorf("ResourceID query is not numeric: %v", err)
		}
	}
	if rpc.buildCalls != 1 || rpc.jobCalls != 1 || len(rpc.stageReqs) != 0 {
		t.Fatalf("read-only RPC counts = builds %d, jobs %d, stage %d", rpc.buildCalls, rpc.jobCalls, len(rpc.stageReqs))
	}
}

func TestListHTTPStagingRequiresResourceIDPerBuild(t *testing.T) {
	rpc := &fakeHTTPStagingRPC{
		builds: &clientpb.ImplantBuilds{
			Configs: map[string]*clientpb.ImplantConfig{
				"missing": {},
				"valid":   {},
				"zero":    {},
			},
			ResourceIDs: map[string]*clientpb.ResourceID{
				"valid": {Value: 7},
				"zero":  {Value: 0},
			},
			Staged: map[string]bool{"missing": true, "valid": true, "zero": true},
		},
		jobs: &clientpb.Jobs{Active: []*clientpb.Job{{Name: "http", Port: 80}}},
	}

	cards, err := newHTTPStagingTestApp(rpc).ListHTTPStaging()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 3 {
		t.Fatalf("staging card count = %d, want 3", len(cards))
	}
	byName := make(map[string]HTTPStagingView, len(cards))
	for _, card := range cards {
		byName[card.Name] = card
	}
	for _, name := range []string{"missing", "zero"} {
		card := byName[name]
		if !strings.Contains(card.Error, "ResourceID") {
			t.Errorf("%s error = %q, want ResourceID-required error", name, card.Error)
		}
		if len(card.URLs) != 0 {
			t.Errorf("%s produced URLs without a ResourceID: %#v", name, card.URLs)
		}
	}
	if got := byName["valid"]; got.Error != "" || !reflect.DeepEqual(got.URLs, []string{"http://192.0.2.10:80/stage?id=7"}) {
		t.Errorf("valid card = %+v", got)
	}
	if cards[0].Name != "missing" || cards[1].Name != "valid" || cards[2].Name != "zero" {
		t.Errorf("cards are not deterministic by name: %+v", cards)
	}
}

func TestListHTTPStagingDoesNotInventURLsWithoutHTTPJobs(t *testing.T) {
	rpc := &fakeHTTPStagingRPC{
		builds: &clientpb.ImplantBuilds{
			Configs:     map[string]*clientpb.ImplantConfig{"staged": {}},
			ResourceIDs: map[string]*clientpb.ResourceID{"staged": {Value: 11}},
			Staged:      map[string]bool{"staged": true},
		},
		jobs: &clientpb.Jobs{Active: []*clientpb.Job{
			{Name: "mtls", Port: 8888, Domains: []string{"mtls.example"}},
			{Name: "wg", Port: 51820, Domains: []string{"wg.example"}},
		}},
	}

	cards, err := newHTTPStagingTestApp(rpc).ListHTTPStaging()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 {
		t.Fatalf("staging card count = %d, want 1", len(cards))
	}
	if cards[0].ResourceID != 11 || len(cards[0].URLs) != 0 {
		t.Fatalf("non-HTTP jobs produced staging metadata %+v", cards[0])
	}
	for _, rawURL := range cards[0].URLs {
		if strings.Contains(rawURL, "mtls") || strings.Contains(rawURL, "wg") {
			t.Errorf("non-HTTP staging URL %q", rawURL)
		}
	}
	if len(rpc.stageReqs) != 0 {
		t.Fatal(fmt.Sprintf("ListHTTPStaging mutated staging: %+v", rpc.stageReqs))
	}
}
