package app

import (
	"context"
	"testing"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

type fakeExecuteChildrenRPC struct {
	rpcpb.SliverRPCClient
	req       *sliverpb.ExecuteChildrenReq
	execResp  *sliverpb.ExecuteChildren
	taskResp  *clientpb.BeaconTask
	taskCalls int
}

func (f *fakeExecuteChildrenRPC) ExecuteChildren(_ context.Context, req *sliverpb.ExecuteChildrenReq, _ ...grpc.CallOption) (*sliverpb.ExecuteChildren, error) {
	f.req = req
	return f.execResp, nil
}

func (f *fakeExecuteChildrenRPC) GetBeaconTaskContent(_ context.Context, _ *clientpb.BeaconTask, _ ...grpc.CallOption) (*clientpb.BeaconTask, error) {
	f.taskCalls++
	return f.taskResp, nil
}

func newExecuteChildrenTestApp(rpc *fakeExecuteChildrenRPC) *App {
	return &App{ctx: context.Background(), client: &sliverclient.Client{RPC: rpc}}
}

func TestExecuteChildrenForSession(t *testing.T) {
	rpc := &fakeExecuteChildrenRPC{execResp: &sliverpb.ExecuteChildren{Children: []*sliverpb.ExecuteChild{
		{Pid: 22, Path: "/bin/sleep", Args: []string{"9"}, StartTime: 200, Exited: true, ExitCode: 0, Stdout: "later"},
		{Pid: 11, Path: "/bin/echo", Args: []string{"hello"}, StartTime: 100, Stdout: "hello\n"},
	}}}
	app := newExecuteChildrenTestApp(rpc)
	children, err := app.ExecuteChildren("session-1", false)
	if err != nil {
		t.Fatal(err)
	}
	if rpc.req == nil || rpc.req.Request == nil {
		t.Fatal("missing ExecuteChildren request")
	}
	if rpc.req.Request.SessionID != "session-1" || rpc.req.Request.BeaconID != "" || rpc.req.Request.Async {
		t.Fatalf("request = %#v", rpc.req.Request)
	}
	if len(children) != 2 || children[0].PID != 11 || children[1].PID != 22 {
		t.Fatalf("children = %#v, want sorted by start time", children)
	}
	if children[1].State != "exited" || children[1].ExitCode != 0 || children[0].Stdout != "hello\n" {
		t.Errorf("converted children = %#v", children)
	}
	if children[0].Started == "-" {
		t.Errorf("start time was not formatted")
	}
}

func TestExecuteChildrenForBeaconWaitsForTask(t *testing.T) {
	payload, err := proto.Marshal(&sliverpb.ExecuteChildren{Children: []*sliverpb.ExecuteChild{{
		Pid: 7, Path: "cmd.exe", Args: []string{"/c", "whoami"}, StartTime: 1700000000, Stdout: "user\n",
	}}})
	if err != nil {
		t.Fatal(err)
	}
	rpc := &fakeExecuteChildrenRPC{
		execResp: &sliverpb.ExecuteChildren{Response: &commonpb.Response{Async: true, TaskID: "task-1"}},
		taskResp: &clientpb.BeaconTask{ID: "task-1", State: "completed", Response: payload},
	}
	app := newExecuteChildrenTestApp(rpc)
	children, err := app.ExecuteChildren("beacon-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if rpc.req.Request.BeaconID != "beacon-1" || rpc.req.Request.SessionID != "" || !rpc.req.Request.Async {
		t.Fatalf("request = %#v", rpc.req.Request)
	}
	if rpc.taskCalls != 1 {
		t.Fatalf("GetBeaconTaskContent calls = %d, want 1", rpc.taskCalls)
	}
	if len(children) != 1 || children[0].PID != 7 || children[0].Stdout != "user\n" || children[0].State != "running" {
		t.Fatalf("children = %#v", children)
	}
}

func TestExecuteChildrenRejectsFailedBeaconTask(t *testing.T) {
	rpc := &fakeExecuteChildrenRPC{
		execResp: &sliverpb.ExecuteChildren{Response: &commonpb.Response{Async: true, TaskID: "task-2"}},
		taskResp: &clientpb.BeaconTask{ID: "task-2", State: "canceled"},
	}
	app := newExecuteChildrenTestApp(rpc)
	if _, err := app.ExecuteChildren("beacon-1", true); err == nil {
		t.Fatal("ExecuteChildren() succeeded, want canceled task error")
	}
}
