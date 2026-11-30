package app

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ─── File Browser ────────────────────────────────────────────────────────────

type LsResult struct {
	Path  string     `json:"path"`
	Files []FileInfo `json:"files"`
	Error string     `json:"error,omitempty"`
}

type FileInfo struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
	Mode  string `json:"mode"`
}

// ChooseLocalFile opens a native single-file picker and returns the selected
// operator-local path. An empty path means the operator cancelled the dialog.
func (a *App) ChooseLocalFile(title string) (string, error) {
	openDialog := a.safeOpenFileDialog
	if a.openFileDialog != nil {
		openDialog = a.openFileDialog
	}
	if title == "" {
		title = "Select file"
	}
	return openDialog(runtime.OpenDialogOptions{Title: a.dialogText(title)})
}

// WriteRemoteTextFile creates a remote text file with the exact UTF-8 bytes of
// content. The destination may include directories, but must name a file.
func (a *App) WriteRemoteTextFile(sessionID, path, content string) error {
	if path == "" || strings.ContainsRune(path, '\x00') || strings.HasSuffix(path, "/") || strings.HasSuffix(path, `\`) {
		return fmt.Errorf("remote text file path must end in a valid basename")
	}
	switch remotePathBase(path) {
	case "", ".", "..", "/", `\`:
		return fmt.Errorf("remote text file path must end in a valid basename")
	}

	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.Upload(a.ctx, &sliverpb.UploadReq{
		Path:    path,
		Data:    []byte(content),
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) ListFiles(sessionID, path string) LsResult {
	client, err := a.requireClient()
	if err != nil {
		return LsResult{Error: err.Error()}
	}
	if path == "" {
		path = "."
	}
	resp, err := client.RPC.Ls(a.ctx, &sliverpb.LsReq{
		Path:    path,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return LsResult{Error: err.Error()}
	}
	files := make([]FileInfo, 0, len(resp.Files))
	for _, f := range resp.Files {
		files = append(files, FileInfo{Name: f.Name, IsDir: f.IsDir, Size: f.Size, Mode: f.Mode})
	}
	return LsResult{Path: resp.Path, Files: files}
}

func (a *App) MakeDirectory(sessionID, path string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.Mkdir(a.ctx, &sliverpb.MkdirReq{
		Path:    path,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// ChangeDir changes the implant's working directory (real Cd RPC) and returns
// the new absolute path.
func (a *App) ChangeDir(sessionID, path string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.Cd(a.ctx, &sliverpb.CdReq{
		Path:    path,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return "", err
	}
	return resp.Path, nil
}

// PrintWorkingDir returns the implant's current working directory (real Pwd RPC).
func (a *App) PrintWorkingDir(sessionID string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.Pwd(a.ctx, &sliverpb.PwdReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return "", err
	}
	return resp.Path, nil
}

func (a *App) MoveFile(sessionID, src, dst string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.Mv(a.ctx, &sliverpb.MvReq{
		Src:     src,
		Dst:     dst,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) CopyFile(sessionID, src, dst string) (int64, error) {
	client, err := a.requireClient()
	if err != nil {
		return 0, err
	}
	resp, err := client.RPC.Cp(a.ctx, &sliverpb.CpReq{
		Src:     src,
		Dst:     dst,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return 0, err
	}
	return resp.BytesWritten, nil
}

// ReadRemoteFile downloads a file and returns its contents as text (for `cat`).
func (a *App) ReadRemoteFile(sessionID, path string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	session, _ := a.lookupSession(client, sessionID)
	resp, err := client.RPC.Download(a.ctx, &sliverpb.DownloadReq{
		Path:             path,
		RestrictedToFile: true,
		Request:          &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return "", err
	}
	if resp.IsDir {
		return "", fmt.Errorf("%s is a directory", path)
	}
	data, err := decodeDownload(resp)
	if err != nil {
		return "", err
	}
	return decodeText(data, session.GetLocale()), nil
}

func (a *App) RemoveFile(sessionID, path string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.Rm(a.ctx, &sliverpb.RmReq{
		Path:    path,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) Chmod(sessionID, path, mode string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.Chmod(a.ctx, &sliverpb.ChmodReq{
		Path:     path,
		FileMode: mode,
		Request:  &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) Chown(sessionID, path, uid, gid string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.Chown(a.ctx, &sliverpb.ChownReq{
		Path:    path,
		Uid:     uid,
		Gid:     gid,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// Chtimes timestomps a file — sets access + modified time (unix seconds).
func (a *App) Chtimes(sessionID, path string, atime, mtime int64) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.Chtimes(a.ctx, &sliverpb.ChtimesReq{
		Path:    path,
		ATime:   atime,
		MTime:   mtime,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// Post-exploitation file operations complement the basic browser RPCs above.

// ─── Post-exploitation console commands ─────────────────────────────────────

// GrepFiles searches file contents on the target (Sliver `grep`).
func (a *App) GrepFiles(sessionID, pattern, path string, recursive bool) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	a.audit.log("grep", sessionID, fmt.Sprintf("%q in %s", pattern, path))
	resp, err := client.RPC.Grep(a.ctx, &sliverpb.GrepReq{
		SearchPattern: pattern,
		Path:          path,
		Recursive:     recursive,
		Request:       &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return "", err
	}
	if len(resp.Results) == 0 {
		return "(no matches)", nil
	}
	files := make([]string, 0, len(resp.Results))
	for f := range resp.Results {
		files = append(files, f)
	}
	sort.Strings(files)
	var b strings.Builder
	for _, f := range files {
		fr := resp.Results[f]
		if fr == nil {
			continue
		}
		for _, r := range fr.FileResults {
			fmt.Fprintf(&b, "%s:%d: %s\n", f, r.LineNumber, strings.TrimRight(r.Line, "\r\n"))
		}
	}
	if b.Len() == 0 {
		return "(no matches)", nil
	}
	return b.String(), nil
}

// MountView is one mounted volume/filesystem on the target.
type MountView struct {
	Volume     string `json:"volume"`
	Type       string `json:"type"`
	MountPoint string `json:"mountPoint"`
	Label      string `json:"label"`
	FileSystem string `json:"fileSystem"`
	UsedSpace  uint64 `json:"usedSpace"`
	FreeSpace  uint64 `json:"freeSpace"`
	TotalSpace uint64 `json:"totalSpace"`
}

// ListMounts enumerates mounted drives/filesystems (Sliver `mount`).
func (a *App) ListMounts(sessionID string) ([]MountView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.Mount(a.ctx, &sliverpb.MountReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return nil, err
	}
	out := make([]MountView, 0, len(resp.Info))
	for _, m := range resp.Info {
		out = append(out, MountView{
			Volume:     m.VolumeName,
			Type:       m.VolumeType,
			MountPoint: m.MountPoint,
			Label:      m.Label,
			FileSystem: m.FileSystem,
			UsedSpace:  m.UsedSpace,
			FreeSpace:  m.FreeSpace,
			TotalSpace: m.TotalSpace,
		})
	}
	return out, nil
}

// MemfilesList lists anonymous in-memory files held open by the implant.
func (a *App) MemfilesList(sessionID string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.MemfilesList(a.ctx, &sliverpb.MemfilesListReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return "", err
	}
	if len(resp.Files) == 0 {
		return "(no memfiles)", nil
	}
	var b strings.Builder
	for _, f := range resp.Files {
		fmt.Fprintf(&b, "%-8s %10d  %s\n", f.Mode, f.Size, f.Name)
	}
	return b.String(), nil
}

// MemfilesAdd creates a new anonymous in-memory file and returns its fd.
func (a *App) MemfilesAdd(sessionID string) (int64, error) {
	client, err := a.requireClient()
	if err != nil {
		return 0, err
	}
	a.audit.log("memfiles-add", sessionID, "")
	resp, err := client.RPC.MemfilesAdd(a.ctx, &sliverpb.MemfilesAddReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return 0, err
	}
	return resp.Fd, nil
}

// MemfilesRm removes an in-memory file by fd.
func (a *App) MemfilesRm(sessionID string, fd int64) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("memfiles-rm", sessionID, fmt.Sprintf("fd=%d", fd))
	_, err = client.RPC.MemfilesRm(a.ctx, &sliverpb.MemfilesRmReq{
		Fd:      fd,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}
