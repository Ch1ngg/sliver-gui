package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ─── Loot ────────────────────────────────────────────────────────────────────

type LootView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func (a *App) GetLoot() ([]LootView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.LootAll(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]LootView, 0, len(resp.Loot))
	for _, l := range resp.Loot {
		// clientpb.Loot has no Type/Credential field in v1.7.3 — only FileType.
		out = append(out, LootView{ID: l.ID, Name: l.Name, Type: l.FileType.String()})
	}
	return out, nil
}

func (a *App) DeleteLoot(lootID string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.LootRm(a.ctx, &clientpb.Loot{ID: lootID})
	return err
}

// LootFile downloads a file from a session and saves it into the teamserver's
// shared loot store (Sliver's `download --loot`). It's now available to every
// operator on the team, and survives the session.
func (a *App) LootFile(sessionID, remotePath string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	resp, err := client.RPC.Download(a.ctx, &sliverpb.DownloadReq{
		Path:             remotePath,
		RestrictedToFile: true,
		Request:          &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return err
	}
	if resp.IsDir {
		return fmt.Errorf("%s is a directory — loot a single file", remotePath)
	}
	data, err := decodeDownload(resp)
	if err != nil {
		return err
	}
	base := filepath.Base(remotePath)
	_, err = client.RPC.LootAdd(a.ctx, &clientpb.Loot{
		Name: base,
		File: &commonpb.File{Name: base, Data: data},
	})
	return err
}

type LootContentView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	FileName  string `json:"fileName"`
	Type      string `json:"type"`
	Size      int64  `json:"size"`
	Text      string `json:"text"`
	Binary    bool   `json:"binary"`
	Truncated bool   `json:"truncated"`
}

const maxLootPreview = 2 * 1024 * 1024

// FetchLoot returns a loot item's content for preview. Binary content and
// previews over 2 MiB are not placed in the response; DownloadLoot still saves
// the complete file.
func (a *App) FetchLoot(lootID string) (LootContentView, error) {
	client, err := a.requireClient()
	if err != nil {
		return LootContentView{}, err
	}
	resp, err := client.RPC.LootContent(a.ctx, &clientpb.Loot{ID: lootID})
	if err != nil {
		return LootContentView{}, err
	}
	if resp.File == nil {
		return LootContentView{}, fmt.Errorf("this loot item has no file content")
	}
	data := resp.File.Data
	view := LootContentView{
		ID:       resp.ID,
		Name:     resp.Name,
		FileName: resp.File.Name,
		Type:     resp.FileType.String(),
		Size:     int64(len(data)),
	}
	if resp.FileType == clientpb.FileType_BINARY || !utf8.Valid(data) {
		view.Binary = true
		return view, nil
	}
	if len(data) > maxLootPreview {
		view.Truncated = true
		data = data[:maxLootPreview]
	}
	view.Text = strings.ToValidUTF8(string(data), "\uFFFD")
	return view, nil
}

// DownloadLoot fetches a loot item's content from the teamserver and saves it
// locally via a native dialog (Sliver's `loot fetch`).
func (a *App) DownloadLoot(lootID string) TransferResult {
	client, err := a.requireClient()
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	resp, err := client.RPC.LootContent(a.ctx, &clientpb.Loot{ID: lootID})
	if err != nil {
		return TransferResult{Error: err.Error()}
	}
	if resp.File == nil {
		return TransferResult{Error: "this loot item has no file content"}
	}
	savePath, err := a.safeSaveFileDialog(runtime.SaveDialogOptions{
		DefaultFilename: resp.File.Name,
		Title:           a.dialogText("Save loot"),
	})
	if err != nil || savePath == "" {
		return TransferResult{Error: "save cancelled"}
	}
	if err := os.WriteFile(savePath, resp.File.Data, 0644); err != nil {
		return TransferResult{Error: err.Error()}
	}
	return TransferResult{Path: savePath, Bytes: int64(len(resp.File.Data))}
}

// ─── Loot ───────────────────────────────────────────────────────────────────

// RenameLoot changes a loot item's display name.
func (a *App) RenameLoot(id, name string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("loot-rename", id, name)
	_, err = client.RPC.LootUpdate(a.ctx, &clientpb.Loot{ID: id, Name: name})
	return err
}
