package app

import (
	"fmt"
	"os"
	"strings"

	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ─── Registry (Windows) ──────────────────────────────────────────────────────

type RegistryKey struct {
	Name string `json:"name"`
}

type RegistryValue struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

func (a *App) RegistryListSubKeys(sessionID, hive, path string) ([]string, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.RegistryListSubKeys(a.ctx, &sliverpb.RegistrySubKeyListReq{
		Hive:    hive,
		Path:    path,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return nil, err
	}
	return resp.Subkeys, nil
}

// hiveToRegQuery maps the short hive names used in the UI to the full names
// that reg.exe expects.
var hiveToRegQuery = map[string]string{
	"HKLM": "HKEY_LOCAL_MACHINE",
	"HKCU": "HKEY_CURRENT_USER",
	"HKCR": "HKEY_CLASSES_ROOT",
	"HKU":  "HKEY_USERS",
	"HKCC": "HKEY_CURRENT_CONFIG",
}

// RegistryListValues: the RegistryListValues RPC only returns value *names*
// (RegistryValuesList.ValueNames) in v1.7.3 — no types or data. To show
// name/type/value we fall back to `reg query` via Execute and parse its output.
func (a *App) RegistryListValues(sessionID, hive, path string) ([]RegistryValue, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	fullHive := hiveToRegQuery[strings.ToUpper(hive)]
	if fullHive == "" {
		fullHive = hive
	}
	keyPath := fullHive
	if path != "" {
		keyPath = fullHive + "\\" + strings.Trim(path, "\\")
	}
	session, _ := a.lookupSession(client, sessionID)
	resp, err := client.RPC.Execute(a.ctx, &sliverpb.ExecuteReq{
		Path:    "reg.exe",
		Args:    []string{"query", keyPath},
		Output:  true,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return nil, err
	}
	out := []RegistryValue{}
	lines := strings.Split(strings.ReplaceAll(decodeText(resp.Stdout, session.GetLocale()), "\r\n", "\n"), "\n")
	for _, line := range lines {
		// Value rows are indented; reg.exe separates columns with 4 spaces.
		if !strings.HasPrefix(line, "    ") {
			continue
		}
		cols := strings.SplitN(strings.TrimLeft(line, " "), "    ", 3)
		if len(cols) < 3 {
			continue
		}
		out = append(out, RegistryValue{
			Name:  strings.TrimSpace(cols[0]),
			Type:  strings.TrimSpace(cols[1]),
			Value: strings.TrimSpace(cols[2]),
		})
	}
	return out, nil
}

func (a *App) RegistryReadValue(sessionID, hive, path, key string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.RegistryRead(a.ctx, &sliverpb.RegistryReadReq{
		Hive:    hive,
		Path:    path,
		Key:     key,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return "", err
	}
	return resp.Value, nil
}

func (a *App) RegistryWriteValue(sessionID, hive, path, key, value string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.RegistryWrite(a.ctx, &sliverpb.RegistryWriteReq{
		Hive:        hive,
		Path:        path,
		Key:         key,
		StringValue: value,
		Type:        1, // RegistryWriteReq.Type is uint32; 1 == REG_SZ
		Request:     &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) RegistryCreateKey(sessionID, hive, path, key string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.RegistryCreateKey(a.ctx, &sliverpb.RegistryCreateKeyReq{
		Hive:    hive,
		Path:    path,
		Key:     key,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) RegistryDeleteKey(sessionID, hive, path, key string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.RegistryDeleteKey(a.ctx, &sliverpb.RegistryDeleteKeyReq{
		Hive:    hive,
		Path:    path,
		Key:     key,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// RegistryReadHiveExport reads an entire registry hive off the target and saves
// the raw bytes locally via a save dialog (Sliver `reg read-hive`). Windows only.
func (a *App) RegistryReadHiveExport(sessionID, rootHive, requestedHive string) (string, error) {
	client, err := a.requireClient()
	if err != nil {
		return "", err
	}
	resp, err := client.RPC.RegistryReadHive(a.ctx, &sliverpb.RegistryReadHiveReq{
		RootHive:      rootHive,
		RequestedHive: requestedHive,
		Request:       &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return "", err
	}
	data := resp.Data
	if resp.Encoder == "gzip" {
		if dec, derr := decodeDownload(&sliverpb.Download{Encoder: "gzip", Data: data}); derr == nil {
			data = dec
		}
	}
	savePath, err := a.safeSaveFileDialog(runtime.SaveDialogOptions{
		DefaultFilename: strings.ToLower(rootHive) + ".hive",
		Title:           a.dialogText("Save registry hive"),
	})
	if err != nil || savePath == "" {
		return "", fmt.Errorf("save cancelled")
	}
	if werr := os.WriteFile(savePath, data, 0600); werr != nil {
		return "", werr
	}
	a.audit.log("reg-read-hive", sessionID, rootHive+" -> "+savePath)
	return savePath, nil
}
