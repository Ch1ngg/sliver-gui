package app

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
)

// panels.go implements the file and process browsers plus internal/external IP
// resolution.

// ─── File Browser ─────────────────────────────────────────────────────────────

type FileEntry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
	Mode  string `json:"mode"`
}

type FileBrowserResult struct {
	Path  string      `json:"path"`
	Files []FileEntry `json:"files"`
	Error string      `json:"error,omitempty"`
}

type FileRoot struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Label      string `json:"label"`
	FileSystem string `json:"fileSystem"`
	FreeSpace  uint64 `json:"freeSpace"`
}

type FileBrowserRootsResult struct {
	OS    string     `json:"os"`
	Roots []FileRoot `json:"roots"`
	Error string     `json:"error,omitempty"`
}

// FileBrowserRoots returns the target's file-system roots. Windows volumes come
// from the Mount RPC; Unix-like targets have the single root /.
func (a *App) FileBrowserRoots(sessionID string) FileBrowserRootsResult {
	client, err := a.requireClient()
	if err != nil {
		return FileBrowserRootsResult{Error: err.Error()}
	}
	session, err := a.lookupSession(client, sessionID)
	if err != nil {
		return FileBrowserRootsResult{Error: err.Error()}
	}
	if session == nil {
		return FileBrowserRootsResult{Error: fmt.Sprintf("session %q not found", sessionID)}
	}

	result := FileBrowserRootsResult{OS: session.GetOS()}
	a.audit.log("file-roots", sessionID, result.OS)
	if !strings.EqualFold(result.OS, "windows") {
		result.Roots = []FileRoot{{Name: "/", Path: "/"}}
		return result
	}

	mounts, err := a.ListMounts(sessionID)
	if err != nil {
		result.Roots = a.windowsRootsByLs(sessionID)
		if len(result.Roots) == 0 {
			result.Error = err.Error()
		}
		return result
	}
	result.Roots = make([]FileRoot, 0, len(mounts))
	for _, mount := range mounts {
		result.Roots = append(result.Roots, FileRoot{
			Name:       mount.MountPoint,
			Path:       windowsFileRootPath(mount.MountPoint),
			Label:      mount.Label,
			FileSystem: mount.FileSystem,
			FreeSpace:  mount.FreeSpace,
		})
	}
	sort.Slice(result.Roots, func(i, j int) bool {
		return result.Roots[i].Path < result.Roots[j].Path
	})
	return result
}

func windowsFileRootPath(path string) string {
	if len(path) == 2 && path[1] == ':' &&
		((path[0] >= 'A' && path[0] <= 'Z') || (path[0] >= 'a' && path[0] <= 'z')) {
		return path + `\`
	}
	return path
}

// windowsRootsByLs is a fallback for Windows Mount failing when any volume is
// offline (for example an empty card reader). Probe drive roots independently so
// one unavailable device does not hide every usable drive.
func (a *App) windowsRootsByLs(sessionID string) []FileRoot {
	client, err := a.requireClient()
	if err != nil {
		return nil
	}
	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	ctx, cancel := context.WithTimeout(baseCtx, 10*time.Second)
	defer cancel()
	roots := make([]FileRoot, 0, 4)
	for drive := 'A'; drive <= 'Z' && ctx.Err() == nil; drive++ {
		root := string(drive) + `:\`
		resp, err := client.RPC.Ls(ctx, &sliverpb.LsReq{
			Path:    root,
			Request: &commonpb.Request{SessionID: sessionID},
		})
		if err != nil || resp == nil {
			continue
		}
		roots = append(roots, FileRoot{Name: root, Path: root})
	}
	if len(roots) == 0 {
		return nil
	}
	return roots
}

// FileBrowserList lists files at a path for the visual file browser.
func (a *App) FileBrowserList(sessionID, path string) FileBrowserResult {
	client, err := a.requireClient()
	if err != nil {
		return FileBrowserResult{Error: err.Error()}
	}
	if path == "" {
		path = "."
	}
	a.audit.log("file-browse", sessionID, path)

	resp, err := client.RPC.Ls(a.ctx, &sliverpb.LsReq{
		Path:    path,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return FileBrowserResult{Error: err.Error()}
	}

	files := make([]FileEntry, 0, len(resp.Files))
	for _, f := range resp.Files {
		files = append(files, FileEntry{
			Name:  f.Name,
			IsDir: f.IsDir,
			Size:  f.Size,
			Mode:  f.Mode,
		})
	}
	return FileBrowserResult{Path: resp.Path, Files: files}
}

// FileBrowserDelete removes a file/directory.
func (a *App) FileBrowserDelete(sessionID, path string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("file-delete", sessionID, path)
	_, err = client.RPC.Rm(a.ctx, &sliverpb.RmReq{
		Path:      path,
		Recursive: true,
		Request:   &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// ─── Process Browser ──────────────────────────────────────────────────────────

type ProcessEntry struct {
	PID        int32  `json:"pid"`
	PPID       int32  `json:"ppid"`
	Executable string `json:"executable"`
	Owner      string `json:"owner"`
	Arch       string `json:"arch"`
	SessionID  string `json:"sessionID"`
}

type ProcessBrowserResult struct {
	Processes []ProcessEntry `json:"processes"`
	Error     string         `json:"error,omitempty"`
}

// ProcessBrowserList lists all processes for the visual process browser.
func (a *App) ProcessBrowserList(sessionID string) ProcessBrowserResult {
	client, err := a.requireClient()
	if err != nil {
		return ProcessBrowserResult{Error: err.Error()}
	}
	a.audit.log("process-browse", sessionID, "")

	resp, err := client.RPC.Ps(a.ctx, &sliverpb.PsReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return ProcessBrowserResult{Error: err.Error()}
	}

	procs := make([]ProcessEntry, 0, len(resp.Processes))
	for _, p := range resp.Processes {
		procs = append(procs, ProcessEntry{
			PID:        p.Pid,
			PPID:       p.Ppid,
			Executable: p.Executable,
			Owner:      p.Owner,
			Arch:       p.Architecture,
			SessionID:  sessionID,
		})
	}
	return ProcessBrowserResult{Processes: procs}
}

// ProcessBrowserKill kills a remote process.
func (a *App) ProcessBrowserKill(sessionID string, pid int32) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("process-kill", sessionID, fmt.Sprintf("PID %d", pid))
	_, err = client.RPC.Terminate(a.ctx, &sliverpb.TerminateReq{
		Pid:     pid,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// ─── Internal/External IP Resolution ──────────────────────────────────────────

type AgentIPs struct {
	InternalIP string `json:"internalIP"`
	ExternalIP string `json:"externalIP"`
	Error      string `json:"error,omitempty"`
}

// GetAgentIPs returns the internal (private) and external (public/remote) IPs
// for an agent. Internal is pulled from ifconfig; external is the peer address.
func (a *App) GetAgentIPs(sessionID string) AgentIPs {
	client, err := a.requireClient()
	if err != nil {
		return AgentIPs{Error: err.Error()}
	}

	// Get internal IPs from ifconfig
	resp, err := client.RPC.Ifconfig(a.ctx, &sliverpb.IfconfigReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})

	internalIP := ""
	if err == nil && resp != nil {
		for _, iface := range resp.NetInterfaces {
			for _, addr := range iface.IPAddresses {
				ip := strings.Split(addr, "/")[0]
				if isPrivateIP(ip) && internalIP == "" {
					internalIP = ip
				}
			}
		}
	}

	// Get external IP from the session's remote address (handles IPv4 and IPv6)
	externalIP := ""
	sessions, _ := client.ListSessions(a.ctx)
	for _, s := range sessions {
		if s.ID == sessionID {
			host, _, err := net.SplitHostPort(s.RemoteAddress)
			if err != nil {
				// Fallback: might be bare IP without port
				host = s.RemoteAddress
			}
			externalIP = host
			break
		}
	}

	return AgentIPs{InternalIP: internalIP, ExternalIP: externalIP}
}

func isPrivateIP(ip string) bool {
	privates := []string{"10.", "172.16.", "172.17.", "172.18.", "172.19.",
		"172.20.", "172.21.", "172.22.", "172.23.", "172.24.", "172.25.",
		"172.26.", "172.27.", "172.28.", "172.29.", "172.30.", "172.31.",
		"192.168.", "169.254."}
	for _, prefix := range privates {
		if strings.HasPrefix(ip, prefix) {
			return true
		}
	}
	return false
}
