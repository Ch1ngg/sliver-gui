package app

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"google.golang.org/protobuf/proto"
)

// ExecuteChildView is one tracked background execute child on an implant.
type ExecuteChildView struct {
	PID      int32    `json:"pid"`
	Path     string   `json:"path"`
	Args     []string `json:"args"`
	State    string   `json:"state"`
	ExitCode int32    `json:"exitCode"`
	Started  string   `json:"started"`
	Stdout   string   `json:"stdout"`
	Stderr   string   `json:"stderr"`
	Error    string   `json:"error,omitempty"`
}

// ExecuteChildren lists the background processes started through `execute` and
// still tracked by the implant. Beacon calls are queued and awaited using the
// task queue.
func (a *App) ExecuteChildren(targetID string, beacon bool) ([]ExecuteChildView, error) {
	targetID = strings.TrimSpace(targetID)
	if targetID == "" {
		return nil, fmt.Errorf("target id is required")
	}
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	req := &sliverpb.ExecuteChildrenReq{Request: &commonpb.Request{}}
	if beacon {
		req.Request.BeaconID = targetID
		req.Request.Async = true
	} else {
		req.Request.SessionID = targetID
	}
	a.audit.log("execute-children", targetID, fmt.Sprintf("beacon=%v", beacon))
	resp, err := client.RPC.ExecuteChildren(a.ctx, req)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, fmt.Errorf("empty execute children response")
	}
	if beacon && resp.Response != nil && resp.Response.Async && resp.Response.TaskID != "" {
		return a.awaitExecuteChildrenTask(client, resp.Response.TaskID)
	}
	return executeChildViews(resp.Children), nil
}

func (a *App) awaitExecuteChildrenTask(client *sliverclient.Client, taskID string) ([]ExecuteChildView, error) {
	deadline := time.Now().Add(5 * time.Minute)
	for {
		task, err := client.RPC.GetBeaconTaskContent(a.ctx, &clientpb.BeaconTask{ID: taskID})
		if err != nil {
			return nil, err
		}
		switch task.State {
		case "completed":
			var resp sliverpb.ExecuteChildren
			if err := proto.Unmarshal(task.Response, &resp); err != nil {
				return nil, fmt.Errorf("decode execute children task: %w", err)
			}
			return executeChildViews(resp.Children), nil
		case "failed", "canceled":
			return nil, fmt.Errorf("execute children task %s", task.State)
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("execute children task still pending — the beacon has not checked in yet")
		}
		time.Sleep(2 * time.Second)
	}
}

func executeChildViews(children []*sliverpb.ExecuteChild) []ExecuteChildView {
	ordered := append([]*sliverpb.ExecuteChild(nil), children...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].StartTime < ordered[j].StartTime
	})
	out := make([]ExecuteChildView, 0, len(ordered))
	for _, child := range ordered {
		if child == nil {
			continue
		}
		state := "running"
		if child.Exited {
			state = "exited"
		}
		started := "-"
		if child.StartTime > 0 {
			started = time.Unix(child.StartTime, 0).Local().Format("2006-01-02 15:04:05")
		}
		out = append(out, ExecuteChildView{
			PID:      child.Pid,
			Path:     child.Path,
			Args:     append([]string(nil), child.Args...),
			State:    state,
			ExitCode: child.ExitCode,
			Started:  started,
			Stdout:   child.Stdout,
			Stderr:   child.Stderr,
			Error:    child.Error,
		})
	}
	return out
}
