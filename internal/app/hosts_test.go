package app

import (
	"context"
	"testing"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"google.golang.org/grpc"
)

type fakeHostsRPC struct {
	rpcpb.SliverRPCClient
	hosts   *clientpb.AllHosts
	removed *clientpb.IOC
}

func (f *fakeHostsRPC) Hosts(_ context.Context, _ *commonpb.Empty, _ ...grpc.CallOption) (*clientpb.AllHosts, error) {
	return f.hosts, nil
}

func (f *fakeHostsRPC) HostIOCRm(_ context.Context, ioc *clientpb.IOC, _ ...grpc.CallOption) (*commonpb.Empty, error) {
	f.removed = ioc
	return &commonpb.Empty{}, nil
}

func newHostsTestApp(rpc *fakeHostsRPC) *App {
	return &App{ctx: context.Background(), client: &sliverclient.Client{RPC: rpc}}
}

func TestListHostsIncludesIOCs(t *testing.T) {
	app := newHostsTestApp(&fakeHostsRPC{hosts: &clientpb.AllHosts{Hosts: []*clientpb.Host{{
		ID:           "host-1",
		Hostname:     "workstation",
		OSVersion:    "Windows 11",
		HostUUID:     "uuid-1",
		Locale:       "en-US",
		FirstContact: 1700000000,
		IOCs: []*clientpb.IOC{
			{ID: "ioc-1", Path: `C:\temp\a.exe`, FileHash: "hash-a"},
			{ID: "ioc-2", Path: `C:\temp\b.dll`, FileHash: "hash-b"},
		},
	}}}})
	hosts, err := app.ListHosts()
	if err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 1 || hosts[0].Hostname != "workstation" {
		t.Fatalf("hosts = %#v", hosts)
	}
	if len(hosts[0].IOCs) != 2 || hosts[0].IOCs[0].Path != `C:\temp\a.exe` || hosts[0].IOCs[1].FileHash != "hash-b" {
		t.Fatalf("IOCs = %#v", hosts[0].IOCs)
	}
	if hosts[0].FirstSeen == "" {
		t.Errorf("FirstSeen was not formatted")
	}
}

func TestRemoveHostIOCPassesIdentity(t *testing.T) {
	rpc := &fakeHostsRPC{}
	app := newHostsTestApp(rpc)
	if err := app.RemoveHostIOC("ioc-1", `C:\temp\a.exe`, "hash-a"); err != nil {
		t.Fatal(err)
	}
	if rpc.removed == nil || rpc.removed.ID != "ioc-1" || rpc.removed.Path != `C:\temp\a.exe` || rpc.removed.FileHash != "hash-a" {
		t.Fatalf("removed IOC = %#v", rpc.removed)
	}
}
