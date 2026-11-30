package app

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"google.golang.org/grpc"
)

type fileRootsRPC struct {
	rpcpb.SliverRPCClient
	sessions     []*clientpb.Session
	sessionsErr  error
	mountResult  *sliverpb.Mount
	mountErr     error
	mountCalls   int
	mountRequest *sliverpb.MountReq
	lsRoots      map[string]*sliverpb.Ls
	lsCalls      []string
}

func (r *fileRootsRPC) GetSessions(context.Context, *commonpb.Empty, ...grpc.CallOption) (*clientpb.Sessions, error) {
	if r.sessionsErr != nil {
		return nil, r.sessionsErr
	}
	return &clientpb.Sessions{Sessions: r.sessions}, nil
}

func (r *fileRootsRPC) Mount(_ context.Context, req *sliverpb.MountReq, _ ...grpc.CallOption) (*sliverpb.Mount, error) {
	r.mountCalls++
	r.mountRequest = req
	if r.mountErr != nil {
		return nil, r.mountErr
	}
	return r.mountResult, nil
}

func (r *fileRootsRPC) Ls(_ context.Context, req *sliverpb.LsReq, _ ...grpc.CallOption) (*sliverpb.Ls, error) {
	r.lsCalls = append(r.lsCalls, req.Path)
	if result := r.lsRoots[req.Path]; result != nil {
		return result, nil
	}
	return nil, errors.New("The device is not ready")
}

func TestFileBrowserRootsWindows(t *testing.T) {
	rpc := &fileRootsRPC{
		sessions: []*clientpb.Session{{ID: "target", OS: "windows"}},
		mountResult: &sliverpb.Mount{Info: []*sliverpb.MountInfo{
			{MountPoint: "D:", Label: "Data", FileSystem: "NTFS", FreeSpace: 4096},
			{MountPoint: `\\server\share`, Label: "Team", FileSystem: "SMB", FreeSpace: 1024},
			{MountPoint: `C:\`, Label: "Windows", FileSystem: "NTFS", FreeSpace: 8192},
		}},
	}
	a := &App{client: &sliverclient.Client{RPC: rpc}}

	got := a.FileBrowserRoots("target")
	want := FileBrowserRootsResult{
		OS: "windows",
		Roots: []FileRoot{
			{Name: `C:\`, Path: `C:\`, Label: "Windows", FileSystem: "NTFS", FreeSpace: 8192},
			{Name: "D:", Path: `D:\`, Label: "Data", FileSystem: "NTFS", FreeSpace: 4096},
			{Name: `\\server\share`, Path: `\\server\share`, Label: "Team", FileSystem: "SMB", FreeSpace: 1024},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FileBrowserRoots() = %#v, want %#v", got, want)
	}
	if rpc.mountCalls != 1 {
		t.Fatalf("Mount calls = %d, want 1", rpc.mountCalls)
	}
	if rpc.mountRequest.GetRequest().GetSessionID() != "target" {
		t.Errorf("Mount session ID = %q, want target", rpc.mountRequest.GetRequest().GetSessionID())
	}
}

func TestFileBrowserRootsMountFallbackUsesAvailableDrives(t *testing.T) {
	rpc := &fileRootsRPC{
		sessions: []*clientpb.Session{{ID: "target", OS: "windows"}},
		mountErr: errors.New("rpc error: code = FailedPrecondition desc = The device is not ready."),
		lsRoots: map[string]*sliverpb.Ls{
			`C:\`: {Path: `C:\`},
			`D:\`: {Path: `D:\`},
		},
	}
	a := &App{client: &sliverclient.Client{RPC: rpc}}

	got := a.FileBrowserRoots("target")
	want := FileBrowserRootsResult{OS: "windows", Roots: []FileRoot{
		{Name: `C:\`, Path: `C:\`},
		{Name: `D:\`, Path: `D:\`},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FileBrowserRoots() = %#v, want %#v", got, want)
	}
	if len(rpc.lsCalls) != 26 || rpc.lsCalls[0] != `A:\` || rpc.lsCalls[25] != `Z:\` {
		t.Fatalf("Ls probe calls = %#v, want A-Z drive roots", rpc.lsCalls)
	}
}

func TestFileBrowserRootsUnix(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		t.Run(goos, func(t *testing.T) {
			rpc := &fileRootsRPC{sessions: []*clientpb.Session{{ID: "target", OS: goos}}}
			a := &App{client: &sliverclient.Client{RPC: rpc}}

			got := a.FileBrowserRoots("target")
			want := FileBrowserRootsResult{
				OS:    goos,
				Roots: []FileRoot{{Name: "/", Path: "/"}},
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("FileBrowserRoots() = %#v, want %#v", got, want)
			}
			if rpc.mountCalls != 0 {
				t.Fatalf("Mount calls = %d, want 0 for Unix", rpc.mountCalls)
			}
		})
	}
}

func TestFileBrowserRootsErrors(t *testing.T) {
	t.Run("session query", func(t *testing.T) {
		rpc := &fileRootsRPC{sessionsErr: errors.New("sessions unavailable")}
		a := &App{client: &sliverclient.Client{RPC: rpc}}
		got := a.FileBrowserRoots("target")
		if got.Error != "sessions unavailable" || got.OS != "" || got.Roots != nil {
			t.Fatalf("FileBrowserRoots() = %#v, want session query error", got)
		}
		if rpc.mountCalls != 0 {
			t.Fatalf("Mount calls = %d, want 0", rpc.mountCalls)
		}
	})

	t.Run("unknown session", func(t *testing.T) {
		rpc := &fileRootsRPC{}
		a := &App{client: &sliverclient.Client{RPC: rpc}}
		got := a.FileBrowserRoots("missing")
		if !strings.Contains(got.Error, `session "missing" not found`) || got.Roots != nil {
			t.Fatalf("FileBrowserRoots() = %#v, want unknown-session error", got)
		}
		if rpc.mountCalls != 0 {
			t.Fatalf("Mount calls = %d, want 0", rpc.mountCalls)
		}
	})

	t.Run("mount RPC", func(t *testing.T) {
		rpc := &fileRootsRPC{
			sessions: []*clientpb.Session{{ID: "target", OS: "windows"}},
			mountErr: errors.New("mount unavailable"),
		}
		a := &App{client: &sliverclient.Client{RPC: rpc}}
		got := a.FileBrowserRoots("target")
		if got.Error != "mount unavailable" || got.OS != "windows" || got.Roots != nil {
			t.Fatalf("FileBrowserRoots() = %#v, want Mount error with OS", got)
		}
	})

	t.Run("disconnected", func(t *testing.T) {
		a := &App{}
		got := a.FileBrowserRoots("target")
		if got.Error == "" || got.Roots != nil {
			t.Fatalf("FileBrowserRoots() = %#v, want connection error", got)
		}
	})
}
