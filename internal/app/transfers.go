package app

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ProcessDump dumps a process's memory and saves it via a native dialog.
func (a *App) ProcessDump(sessionID string, pid int32) TransferResult {
	client, err := a.requireClient()
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	resp, err := client.RPC.ProcessDump(a.ctx, &sliverpb.ProcessDumpReq{
		Pid:     pid,
		Timeout: 30,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	savePath, err := a.safeSaveFileDialog(runtime.SaveDialogOptions{
		DefaultFilename: fmt.Sprintf("procdump_%d.dmp", pid),
		Title:           a.dialogText("Save process dump"),
	})
	if err != nil || savePath == "" {
		return TransferResult{Error: "save cancelled"}
	}
	if err := os.WriteFile(savePath, resp.Data, 0644); err != nil {
		return TransferResult{Error: err.Error()}
	}
	return TransferResult{Path: savePath, Bytes: int64(len(resp.Data))}
}

// ─── File Transfers ──────────────────────────────────────────────────────────

type TransferResult struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
	Error string `json:"error,omitempty"`
}

// remotePathBase returns the final remote path element using both Unix and
// Windows separators, independently of the operator's host operating system.
func remotePathBase(remotePath string) string {
	return path.Base(strings.ReplaceAll(remotePath, `\`, "/"))
}

func (a *App) DownloadFile(sessionID, remotePath string) TransferResult {
	client, err := a.requireClient()
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	resp, err := client.RPC.Download(a.ctx, &sliverpb.DownloadReq{
		Path:             remotePath,
		RestrictedToFile: true,
		Request:          &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	data, err := decodeDownload(resp)
	if err != nil {
		return TransferResult{Error: "decode: " + err.Error()}
	}
	savePath, err := a.safeSaveFileDialog(runtime.SaveDialogOptions{
		DefaultFilename: remotePathBase(remotePath),
		Title:           a.dialogText("Save downloaded file"),
	})
	if err != nil || savePath == "" {
		return TransferResult{Error: "save cancelled"}
	}
	if err := os.WriteFile(savePath, data, 0644); err != nil {
		return TransferResult{Error: err.Error()}
	}
	return TransferResult{Path: savePath, Bytes: int64(len(data))}
}

// decodeDownload returns the file bytes from a Download response, transparently
// gunzipping when the implant gzip-encoded the payload (resp.Encoder == "gzip").
func decodeDownload(resp *sliverpb.Download) ([]byte, error) {
	if resp.Encoder == "gzip" {
		gz, err := gzip.NewReader(bytes.NewReader(resp.Data))
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		return io.ReadAll(gz)
	}
	return resp.Data, nil
}

func (a *App) UploadFile(sessionID, remotePath string) TransferResult {
	client, err := a.requireClient()
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	localPath, err := a.safeOpenFileDialog(runtime.OpenDialogOptions{
		Title: a.dialogText("Select file to upload"),
	})
	if err != nil || localPath == "" {
		return TransferResult{Error: "upload cancelled"}
	}
	data, err := os.ReadFile(localPath)
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	target := remotePath
	if target == "" {
		target = filepath.Base(localPath)
	}
	_, err = client.RPC.Upload(a.ctx, &sliverpb.UploadReq{
		Path:    target,
		Data:    data,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	return TransferResult{Path: target, Bytes: int64(len(data))}
}

// UploadFileFrom uploads a specific local file (on the operator machine) to a
// remote path — CLI-style `upload <local> <remote>`, no file dialog.
func (a *App) UploadFileFrom(sessionID, localPath, remotePath string) TransferResult {
	client, err := a.requireClient()
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	data, err := os.ReadFile(localPath)
	if err != nil {
		return TransferResult{Error: "read local file: " + err.Error()}
	}
	target := remotePath
	if target == "" {
		target = filepath.Base(localPath)
	}
	_, err = client.RPC.Upload(a.ctx, &sliverpb.UploadReq{
		Path:    target,
		Data:    data,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	return TransferResult{Path: target, Bytes: int64(len(data))}
}

// DownloadFileTo downloads a remote file straight to a local path — CLI-style
// `download <remote> <local>`, no save dialog.
func (a *App) DownloadFileTo(sessionID, remotePath, localPath string) TransferResult {
	client, err := a.requireClient()
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	resp, err := client.RPC.Download(a.ctx, &sliverpb.DownloadReq{
		Path:             remotePath,
		RestrictedToFile: true,
		Request:          &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	data, err := decodeDownload(resp)
	if err != nil {
		return TransferResult{Error: "decode: " + err.Error()}
	}
	if err := os.WriteFile(localPath, data, 0644); err != nil {
		return TransferResult{Error: "write local file: " + err.Error()}
	}
	return TransferResult{Path: localPath, Bytes: int64(len(data))}
}
