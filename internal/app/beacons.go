package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"google.golang.org/protobuf/proto"
)

// ReconfigureBeacon changes a live beacon's check-in interval/jitter (seconds).
// Applied on the beacon's next check-in.
func (a *App) ReconfigureBeacon(beaconID string, interval, jitter int64) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.Reconfigure(a.ctx, &sliverpb.ReconfigureReq{
		BeaconInterval: interval * int64(time.Second),
		BeaconJitter:   jitter * int64(time.Second),
		Request:        &commonpb.Request{BeaconID: beaconID, Async: true},
	})
	return err
}

// InteractiveBeacon asks a beacon to open an interactive session on next check-in.
func (a *App) InteractiveBeacon(beaconID string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.OpenSession(a.ctx, &sliverpb.OpenSession{
		Request: &commonpb.Request{BeaconID: beaconID, Async: true},
	})
	return err
}

// ─── Beacons ─────────────────────────────────────────────────────────────────

type BeaconView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Hostname    string `json:"hostname"`
	Username    string `json:"username"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Transport   string `json:"transport"`
	RemoteAddr  string `json:"remoteAddress"`
	PID         int32  `json:"pid"`
	Interval    int64  `json:"interval"`
	Jitter      int64  `json:"jitter"`
	LastCheckin string `json:"lastCheckin"`
	NextCheckin string `json:"nextCheckin"`
	IsDead      bool   `json:"isDead"`
}

func (a *App) ListBeacons() ([]BeaconView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetBeacons(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]BeaconView, 0, len(resp.Beacons))
	for _, b := range resp.Beacons {
		out = append(out, BeaconView{
			ID:          b.ID,
			Name:        b.Name,
			Hostname:    b.Hostname,
			Username:    b.Username,
			OS:          b.OS,
			Arch:        b.Arch,
			Transport:   b.Transport,
			RemoteAddr:  b.RemoteAddress,
			PID:         b.PID,
			Interval:    b.Interval,
			Jitter:      b.Jitter,
			LastCheckin: time.Unix(b.LastCheckin, 0).Format("15:04:05"),
			NextCheckin: time.Unix(b.NextCheckin, 0).Format("15:04:05"),
			IsDead:      b.IsDead,
		})
	}
	return out, nil
}

func (a *App) KillBeacon(beaconID string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.RmBeacon(a.ctx, &clientpb.Beacon{ID: beaconID})
	return err
}

// ─── Beacon Task Execution ───────────────────────────────────────────────────
//
// Beacons use a task-queue model: commands are enqueued and the implant picks
// them up on its next check-in. Results come back asynchronously. We poll for
// task completion with a timeout.

type BeaconTaskResult struct {
	TaskID string `json:"taskId"`
	Status string `json:"status"` // "pending", "completed", "error"
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Error  string `json:"error,omitempty"`
}

// ExecuteBeaconCommand queues a shell command on a beacon and polls for the result.
func (a *App) ExecuteBeaconCommand(beaconID, command string) BeaconTaskResult {
	client, err := a.requireClient()
	if err != nil {
		return BeaconTaskResult{Error: err.Error()}
	}

	// Determine OS for shell path selection.
	beacons, _ := client.RPC.GetBeacons(a.ctx, &commonpb.Empty{})
	var beaconOS, beaconLocale string
	if beacons != nil {
		for _, b := range beacons.Beacons {
			if b.ID == beaconID {
				beaconOS = strings.ToLower(b.OS)
				beaconLocale = b.Locale
				break
			}
		}
	}

	var exePath string
	var args []string
	if strings.Contains(beaconOS, "windows") {
		exePath = "cmd.exe"
		args = []string{"/c", command}
	} else {
		exePath = "/bin/sh"
		args = []string{"-c", command}
	}

	resp, err := client.RPC.Execute(a.ctx, &sliverpb.ExecuteReq{
		Path:    exePath,
		Args:    args,
		Output:  true,
		Request: &commonpb.Request{BeaconID: beaconID, Async: true},
	})
	if err != nil {
		return BeaconTaskResult{Error: err.Error()}
	}

	// For beacon mode, the Execute RPC returns immediately with a task ID in
	// resp.Response. We need to poll for the task result.
	if resp.Response != nil && resp.Response.TaskID != "" {
		taskID := resp.Response.TaskID
		return a.pollBeaconTask(beaconID, taskID, beaconLocale)
	}

	// If the response came back directly (shouldn't happen for beacons, but handle it)
	return BeaconTaskResult{
		Status: "completed",
		Stdout: decodeText(resp.Stdout, beaconLocale),
		Stderr: decodeText(resp.Stderr, beaconLocale),
	}
}

// pollBeaconTask waits for a beacon task to complete, polling every 2 seconds up to 5 minutes.
func (a *App) pollBeaconTask(beaconID, taskID string, localeHint ...string) BeaconTaskResult {
	if taskID == "" {
		return BeaconTaskResult{Status: "pending", TaskID: "", Error: "task queued — will execute on next beacon check-in"}
	}

	client, err := a.requireClient()
	if err != nil {
		return BeaconTaskResult{TaskID: taskID, Status: "pending", Error: "disconnected while waiting"}
	}

	// Poll for up to 5 minutes (beacon intervals can be long)
	deadline := time.Now().Add(5 * time.Minute)
	for time.Now().Before(deadline) {
		tasks, err := client.RPC.GetBeaconTasks(a.ctx, &clientpb.Beacon{ID: beaconID})
		if err != nil {
			return BeaconTaskResult{TaskID: taskID, Status: "pending", Error: fmt.Sprintf("poll error: %v — task still queued", err)}
		}
		for _, t := range tasks.Tasks {
			if t.ID == taskID {
				if t.State == "completed" {
					// Try to unmarshal the response as an Execute response
					stdout, stderr := parseExecuteResponse(t.Response, localeHint...)
					return BeaconTaskResult{
						TaskID: taskID,
						Status: "completed",
						Stdout: stdout,
						Stderr: stderr,
					}
				}
				if t.State == "failed" || t.State == "canceled" {
					return BeaconTaskResult{
						TaskID: taskID,
						Status: "error",
						Error:  fmt.Sprintf("task %s", t.State),
					}
				}
			}
		}
		time.Sleep(2 * time.Second)
	}

	return BeaconTaskResult{
		TaskID: taskID,
		Status: "pending",
		Error:  "task still pending — beacon has not checked in yet. It will execute on the next check-in.",
	}
}

// parseExecuteResponse tries to extract stdout/stderr from a serialized Execute
// protobuf response. Falls back to decoding the response as command text.
func parseExecuteResponse(data []byte, localeHint ...string) (stdout, stderr string) {
	if len(data) == 0 {
		return "(no output)", ""
	}
	// Try protobuf unmarshal using proto.Unmarshal
	var execResp sliverpb.Execute
	if err := proto.Unmarshal(data, &execResp); err == nil {
		return decodeText(execResp.Stdout, localeHint...), decodeText(execResp.Stderr, localeHint...)
	}
	// Fallback: decode the raw bytes as command text.
	return decodeText(data, localeHint...), ""
}

// ExecuteBeaconCommandAsync queues a command on a beacon and polls for the result
// with a configurable timeout. This is the primary method the frontend uses.
// It polls every 2s for up to 5 minutes waiting for the beacon to check in.
func (a *App) ExecuteBeaconCommandAsync(beaconID, command string) BeaconTaskResult {
	client, err := a.requireClient()
	if err != nil {
		return BeaconTaskResult{Error: err.Error()}
	}

	beacons, _ := client.RPC.GetBeacons(a.ctx, &commonpb.Empty{})
	var beaconOS, beaconLocale string
	if beacons != nil {
		for _, b := range beacons.Beacons {
			if b.ID == beaconID {
				beaconOS = strings.ToLower(b.OS)
				beaconLocale = b.Locale
				break
			}
		}
	}

	var exePath string
	var args []string
	if strings.Contains(beaconOS, "windows") {
		exePath = "cmd.exe"
		args = []string{"/c", command}
	} else {
		exePath = "/bin/sh"
		args = []string{"-c", command}
	}

	resp, err := client.RPC.Execute(a.ctx, &sliverpb.ExecuteReq{
		Path:    exePath,
		Args:    args,
		Output:  true,
		Request: &commonpb.Request{BeaconID: beaconID, Async: true},
	})
	if err != nil {
		return BeaconTaskResult{Error: err.Error()}
	}

	taskID := ""
	if resp.Response != nil {
		taskID = resp.Response.TaskID
	}

	// Return immediately with the task ID. The frontend polls GetBeaconTasks for
	// the result so the console never blocks waiting for a beacon check-in.
	if taskID != "" {
		return BeaconTaskResult{Status: "pending", TaskID: taskID}
	}

	// No task ID means the response came back directly (rare for beacons).
	if resp.Stdout != nil || resp.Stderr != nil {
		return BeaconTaskResult{
			Status: "completed",
			Stdout: decodeText(resp.Stdout, beaconLocale),
			Stderr: decodeText(resp.Stderr, beaconLocale),
		}
	}

	return BeaconTaskResult{Status: "pending", Error: "command queued - waiting for beacon check-in"}
}

// GetBeaconTaskResults retrieves all task results for a beacon.
type BeaconTaskView struct {
	ID          string `json:"id"`
	State       string `json:"state"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	CompletedAt string `json:"completedAt"`
	Response    string `json:"response"`
}

// targetBeaconLocale returns optional target metadata for output decoding.
// Failure to retrieve it leaves encoding detection and the safe fallback intact.
func (a *App) targetBeaconLocale(rpc rpcpb.SliverRPCClient, beaconID string) string {
	if beaconID == "" {
		return ""
	}
	beacons, err := rpc.GetBeacons(a.ctx, &commonpb.Empty{})
	if err != nil || beacons == nil {
		return ""
	}
	for _, beacon := range beacons.Beacons {
		if beacon.ID == beaconID {
			return beacon.Locale
		}
	}
	return ""
}

func (a *App) GetBeaconTasks(beaconID string) ([]BeaconTaskView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetBeaconTasks(a.ctx, &clientpb.Beacon{ID: beaconID})
	if err != nil {
		return nil, err
	}
	locale := a.targetBeaconLocale(client.RPC, beaconID)
	out := make([]BeaconTaskView, 0, len(resp.Tasks))
	for _, t := range resp.Tasks {
		created := ""
		if t.CreatedAt > 0 {
			created = time.Unix(t.CreatedAt, 0).Format("15:04:05")
		}
		completed := ""
		if t.CompletedAt > 0 {
			completed = time.Unix(t.CompletedAt, 0).Format("15:04:05")
		}
		// Parse the response bytes into readable text
		response := ""
		if len(t.Response) > 0 && t.State == "completed" {
			stdout, stderr := parseExecuteResponse(t.Response, locale)
			response = stdout
			if stderr != "" {
				response += "\n[stderr] " + stderr
			}
		} else if len(t.Response) > 0 {
			response = decodeText(t.Response, locale)
		}
		out = append(out, BeaconTaskView{
			ID:          t.ID,
			State:       t.State,
			Description: t.Description,
			CreatedAt:   created,
			CompletedAt: completed,
			Response:    response,
		})
	}
	return out, nil
}

// GetBeaconTaskResult fetches a single beacon task's full content. GetBeaconTasks
// only returns task summaries (no Response body) — the actual output requires the
// GetBeaconTaskContent RPC. The frontend poller calls this to display results.
func (a *App) GetBeaconTaskResult(taskID string) (BeaconTaskView, error) {
	client, err := a.requireClient()
	if err != nil {
		return BeaconTaskView{}, err
	}
	t, err := client.RPC.GetBeaconTaskContent(a.ctx, &clientpb.BeaconTask{ID: taskID})
	if err != nil {
		return BeaconTaskView{}, err
	}
	locale := a.targetBeaconLocale(client.RPC, t.BeaconID)
	v := BeaconTaskView{ID: t.ID, State: t.State, Description: t.Description}
	if t.CreatedAt > 0 {
		v.CreatedAt = time.Unix(t.CreatedAt, 0).Format("15:04:05")
	}
	if t.CompletedAt > 0 {
		v.CompletedAt = time.Unix(t.CompletedAt, 0).Format("15:04:05")
	}
	if len(t.Response) > 0 {
		stdout, stderr := parseExecuteResponse(t.Response, locale)
		v.Response = stdout
		if stderr != "" {
			v.Response += "\n[stderr] " + stderr
		}
	}
	return v, nil
}

// CancelBeaconTask cancels a queued (not-yet-sent) beacon task.
func (a *App) CancelBeaconTask(taskID string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("cancel-task", taskID, "")
	_, err = client.RPC.CancelBeaconTask(a.ctx, &clientpb.BeaconTask{ID: taskID})
	return err
}
