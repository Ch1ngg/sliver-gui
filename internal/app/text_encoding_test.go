package app

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"golang.org/x/text/encoding/htmlindex"
	textunicode "golang.org/x/text/encoding/unicode"
	"google.golang.org/protobuf/proto"
)

func encodeTextFixture(t *testing.T, name, text string) []byte {
	t.Helper()
	enc, err := htmlindex.Get(name)
	if err != nil {
		t.Fatalf("htmlindex.Get(%q): %v", name, err)
	}
	encoded, err := enc.NewEncoder().Bytes([]byte(text))
	if err != nil {
		t.Fatalf("encode %q as %s: %v", text, name, err)
	}
	return encoded
}

func encodeUTF16Fixture(t *testing.T, endianness textunicode.Endianness, text string) []byte {
	t.Helper()
	enc := textunicode.UTF16(endianness, textunicode.IgnoreBOM)
	encoded, err := enc.NewEncoder().Bytes([]byte(text))
	if err != nil {
		t.Fatalf("encode UTF-16 fixture: %v", err)
	}
	bom := []byte{0xff, 0xfe}
	if endianness == textunicode.BigEndian {
		bom = []byte{0xfe, 0xff}
	}
	return append(bom, encoded...)
}

func TestDecodeTextInternational(t *testing.T) {
	tests := []struct {
		name   string
		codec  string
		locale string
		text   string
	}{
		{
			name:   "GB18030 Chinese dir",
			codec:  "gb18030",
			locale: "zh_CN.GB18030",
			text: " 驱动器 C 中的卷是 系统\r\n 卷的序列号是 1234-ABCD\r\n\r\n" +
				" C:\\Users\\测试 的目录\r\n2026/11/30  10:20    <DIR>          文档𠀀\r\n",
		},
		{
			name:   "Big5",
			codec:  "big5",
			locale: "zh_TW.Big5",
			text:   "C:\\Users\\使用者 的目錄\r\n2026/11/30 上午 10:20    <DIR>          文件與圖片\r\n這是一段繁體中文目錄輸出。",
		},
		{
			name:   "Shift JIS",
			codec:  "shift_jis",
			locale: "ja_JP.Shift_JIS",
			text:   "C:\\Users\\ユーザー のディレクトリ\r\n2026/11/30  10:20    <DIR>          ドキュメント\r\n日本語のファイル名とディレクトリ一覧です。",
		},
		{
			name:   "EUC JP",
			codec:  "euc-jp",
			locale: "ja_JP.EUC-JP",
			text:   "日本語のディレクトリ一覧です。ファイル名、ドキュメント、ユーザー、画像と音楽。",
		},
		{
			name:   "EUC KR",
			codec:  "euc-kr",
			locale: "ko_KR.EUC-KR",
			text:   "C:\\사용자\\홍길동 디렉터리\r\n2026-11-30 오전 10:20    <DIR>          문서\r\n한국어 파일 이름과 디렉터리 목록입니다.",
		},
		{
			name:   "Windows 1251",
			codec:  "windows-1251",
			locale: "ru_RU.CP1251",
			text:   "Содержимое папки: C:\\Пользователи\\Иван\r\n30.11.2026  10:20    <DIR>          Документы\r\nЭто русский текст со списком файлов и каталогов.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			encoded := encodeTextFixture(t, tc.codec, tc.text)
			if utf8.Valid(encoded) {
				t.Fatal("legacy fixture unexpectedly is valid UTF-8")
			}
			if got := decodeText(encoded); got != tc.text {
				t.Errorf("detected decode mismatch\n got: %q\nwant: %q", got, tc.text)
			}
			if got := decodeText(encoded, tc.locale); got != tc.text {
				t.Errorf("locale-assisted decode mismatch\n got: %q\nwant: %q", got, tc.text)
			}
		})
	}
}

func TestDecodeTextLocalePrecedesDetection(t *testing.T) {
	tests := []struct {
		name   string
		codec  string
		text   string
		locale string
	}{
		{name: "explicit GBK codeset", codec: "gbk", text: "中文", locale: "zh_CN.GBK"},
		{name: "IETF Simplified Chinese", codec: "gbk", text: "中文", locale: "zh-CN"},
		{name: "IETF Traditional Chinese", codec: "big5", text: "中文", locale: "zh-TW"},
		{name: "IETF Japanese", codec: "shift_jis", text: "日本語", locale: "ja-JP"},
		{name: "IETF Korean", codec: "euc-kr", text: "한국어", locale: "ko-KR"},
		{name: "IETF Russian", codec: "windows-1251", text: "Привет", locale: "ru-RU"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			encoded := encodeTextFixture(t, tc.codec, tc.text)
			for range 32 {
				if got := decodeText(encoded, tc.locale); got != tc.text {
					t.Fatalf("decodeText(%s %q, %s) = %q, want %q", tc.codec, tc.text, tc.locale, got, tc.text)
				}
			}
		})
	}
}

func newSessionLocaleTestApp(rpc shellSessionRPC) *App {
	rpc.sessions = []*clientpb.Session{{ID: "target", OS: "windows", Arch: "amd64", Locale: "zh-CN"}}
	return &App{client: &sliverclient.Client{RPC: rpc}}
}

func TestRunExecuteUsesSessionLocale(t *testing.T) {
	a := newSessionLocaleTestApp(shellSessionRPC{
		executeResponse: &sliverpb.Execute{
			Stdout: encodeTextFixture(t, "gbk", "中文"),
			Stderr: encodeTextFixture(t, "gbk", "错误"),
		},
	})
	result := a.RunExecute("target", "cmd.exe", nil)
	if result.Error != "" {
		t.Fatalf("RunExecute returned error %q", result.Error)
	}
	if result.Stdout != "中文" || result.Stderr != "错误" {
		t.Fatalf("RunExecute output = (%q, %q), want (中文, 错误)", result.Stdout, result.Stderr)
	}
}

func TestSessionOutputConsumersUseLocale(t *testing.T) {
	shortText := func() []byte { return encodeTextFixture(t, "gbk", "中文") }

	t.Run("Windows advanced execute", func(t *testing.T) {
		a := newSessionLocaleTestApp(shellSessionRPC{executeResponse: &sliverpb.Execute{
			Stdout: shortText(), Stderr: encodeTextFixture(t, "gbk", "错误"),
		}})
		result := a.ExecuteWindowsAdvanced("target", "cmd.exe", nil, false, false, 0)
		if result.Stdout != "中文" || result.Stderr != "错误" {
			t.Fatalf("ExecuteWindowsAdvanced output = (%q, %q)", result.Stdout, result.Stderr)
		}
	})

	t.Run("WASM extension", func(t *testing.T) {
		a := newSessionLocaleTestApp(shellSessionRPC{wasmResponse: &sliverpb.ExecWasmExtension{
			Stdout: shortText(), Stderr: encodeTextFixture(t, "gbk", "错误"),
		}})
		result := a.ExecWasmExtension("target", "demo", nil)
		if result.Stdout != "中文" || result.Stderr != "错误" {
			t.Fatalf("ExecWasmExtension output = (%q, %q)", result.Stdout, result.Stderr)
		}
	})

	t.Run("assembly", func(t *testing.T) {
		a := newSessionLocaleTestApp(shellSessionRPC{assemblyResponse: &sliverpb.ExecuteAssembly{Output: shortText()}})
		localPath := filepath.Join(t.TempDir(), "assembly.exe")
		if err := os.WriteFile(localPath, []byte("assembly"), 0o600); err != nil {
			t.Fatal(err)
		}
		result := a.ExecuteAssembly("target", localPath, "")
		if result.Output != "中文" {
			t.Fatalf("ExecuteAssembly output = %q, want 中文", result.Output)
		}
	})

	t.Run("registry", func(t *testing.T) {
		a := newSessionLocaleTestApp(shellSessionRPC{executeResponse: &sliverpb.Execute{
			Stdout: encodeTextFixture(t, "gbk", "    中文    REG_SZ    错误\r\n"),
		}})
		values, err := a.RegistryListValues("target", "HKLM", "Software")
		if err != nil {
			t.Fatal(err)
		}
		if len(values) != 1 || values[0].Name != "中文" || values[0].Value != "错误" {
			t.Fatalf("RegistryListValues = %#v", values)
		}
	})

	t.Run("remote text cat", func(t *testing.T) {
		a := newSessionLocaleTestApp(shellSessionRPC{downloadResponse: &sliverpb.Download{Data: shortText()}})
		output, err := a.ReadRemoteFile("target", `C:\text.txt`)
		if err != nil {
			t.Fatal(err)
		}
		if output != "中文" {
			t.Fatalf("ReadRemoteFile output = %q, want 中文", output)
		}
	})

	t.Run("extension", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		root := filepath.Join(home, ".sliver-client", "extensions", "demo")
		if err := os.MkdirAll(root, 0o700); err != nil {
			t.Fatal(err)
		}
		manifest := `{"name":"demo","command_name":"demo","entrypoint":"run","files":[{"os":"windows","arch":"amd64","path":"demo.dll"}]}`
		if err := os.WriteFile(filepath.Join(root, "extension.json"), []byte(manifest), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "demo.dll"), []byte("dll"), 0o600); err != nil {
			t.Fatal(err)
		}
		a := newSessionLocaleTestApp(shellSessionRPC{extensionResponse: &sliverpb.CallExtension{Output: shortText()}})
		output, err := a.RunExtension("target", "demo", nil)
		if err != nil {
			t.Fatal(err)
		}
		if output != "中文" {
			t.Fatalf("RunExtension output = %q, want 中文", output)
		}
	})
}

func TestDecodeTextUTF8AndUTF16(t *testing.T) {
	utf8Text := "目录 Documents ドキュメント 문서 Документы 🌍✨\x00\n"
	if got := decodeText([]byte(utf8Text)); got != utf8Text {
		t.Errorf("valid UTF-8 changed: got %q, want %q", got, utf8Text)
	}
	utf8BOM := "\ufeff" + utf8Text
	if got := decodeText([]byte(utf8BOM)); got != utf8BOM {
		t.Errorf("valid UTF-8 BOM changed: got %q, want %q", got, utf8BOM)
	}

	text := "目录とドキュメント 및 문서 Документы"
	for _, tc := range []struct {
		name       string
		endianness textunicode.Endianness
	}{
		{name: "little endian", endianness: textunicode.LittleEndian},
		{name: "big endian", endianness: textunicode.BigEndian},
	} {
		t.Run(tc.name, func(t *testing.T) {
			encoded := encodeUTF16Fixture(t, tc.endianness, text)
			if got := decodeText(encoded); got != text {
				t.Errorf("UTF-16 decode = %q, want %q", got, text)
			}
		})
	}
}

func TestDecodeTextMalformedProducesValidUTF8(t *testing.T) {
	for _, input := range [][]byte{
		{0xff},
		{0x80, 0x81, 0x82, 0xff},
		[]byte("valid prefix\xffvalid suffix"),
		{0xff, 0xfe, 0x41},
	} {
		if got := decodeText(input); !utf8.ValidString(got) {
			t.Errorf("decodeText(% x) returned invalid UTF-8 %q", input, got)
		}
	}
}

func TestLocaleToEncoding(t *testing.T) {
	tests := map[string]string{
		"":               "utf-8",
		"C.UTF-8":        "utf-8",
		"en_US.UTF-8":    "utf-8",
		"zh_CN":          "gb18030",
		"zh_TW":          "big5",
		"zh-Hant-HK":     "big5",
		"ja_JP":          "shift_jis",
		"ko_KR":          "euc-kr",
		"ru_RU":          "windows-1251",
		"pl_PL":          "windows-1250",
		"el_GR":          "windows-1253",
		"tr_TR":          "windows-1254",
		"he_IL":          "windows-1255",
		"ar_EG":          "windows-1256",
		"lv_LV":          "windows-1257",
		"vi_VN":          "windows-1258",
		"th_TH":          "windows-874",
		"de_DE":          "windows-1252",
		"ja_JP.EUC-JP":   "euc-jp",
		"ru_RU.KOI8-R":   "koi8-r",
		"zh_CN.GB2312":   "gbk",
		"unknown locale": "utf-8",
	}
	for locale, want := range tests {
		if got := localeToEncoding(locale); got != want {
			t.Errorf("localeToEncoding(%q) = %q, want %q", locale, got, want)
		}
	}
}

func TestParseExecuteResponseDecodesInternationalText(t *testing.T) {
	stdoutText := "驱动器 C 中的卷是 系统\r\n C:\\Users\\测试 的目录\r\n" +
		"2026/11/30  10:20    <DIR>          中文目录输出与文档列表\r\n"
	stderrText := "Ошибка чтения каталога"
	data, err := proto.Marshal(&sliverpb.Execute{
		Stdout: encodeTextFixture(t, "gbk", stdoutText),
		Stderr: encodeTextFixture(t, "windows-1251", stderrText),
	})
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr := parseExecuteResponse(data)
	if stdout != stdoutText || stderr != stderrText {
		t.Fatalf("parseExecuteResponse = (%q, %q), want (%q, %q)", stdout, stderr, stdoutText, stderrText)
	}
}

func TestEventPayloadBeaconRegistration(t *testing.T) {
	beacon := &clientpb.Beacon{
		ID:       "beacon-id",
		Hostname: "工作站-東京",
		Username: "用户/사용자/Иван",
		OS:       "windows",
		Arch:     "amd64",
		Locale:   "zh_CN.GB18030",
	}
	data, err := proto.Marshal(beacon)
	if err != nil {
		t.Fatal(err)
	}
	payload := eventPayload(&clientpb.Event{EventType: "beacon-registered", Data: data})
	if got := payload["data"]; got != "" {
		t.Errorf("beacon data contains raw payload: %q", got)
	}
	if got := payload["dataKind"]; got != "binary" {
		t.Errorf("beacon dataKind = %q, want binary", got)
	}
	session, ok := payload["session"].(map[string]interface{})
	if !ok {
		t.Fatalf("beacon session payload has type %T", payload["session"])
	}
	want := map[string]interface{}{
		"id": beacon.ID, "hostname": beacon.Hostname, "username": beacon.Username,
		"os": beacon.OS, "arch": beacon.Arch, "locale": beacon.Locale,
	}
	for key, expected := range want {
		if got := session[key]; got != expected {
			t.Errorf("session[%q] = %q, want %q", key, got, expected)
		}
	}
}

func TestEventPayloadMalformedBeaconDoesNotExposeBinary(t *testing.T) {
	raw := []byte{0xff, 0xff, 0xff, 0x80, 0x00}
	payload := eventPayload(&clientpb.Event{EventType: "beacon-registered", Data: raw})
	if got := payload["data"]; got != "" {
		t.Errorf("malformed beacon data = %q, want empty safe fallback", got)
	}
	if got := payload["dataKind"]; got != "binary" {
		t.Errorf("malformed beacon dataKind = %q, want binary", got)
	}
	if _, ok := payload["session"]; ok {
		t.Errorf("malformed beacon unexpectedly produced session metadata: %#v", payload["session"])
	}
}

func TestEventPayloadPreservesOtherEvents(t *testing.T) {
	event := &clientpb.Event{
		EventType: "session-connected",
		Session: &clientpb.Session{
			ID: "session-id", Hostname: "host", Username: "user", OS: "linux", Arch: "amd64", Locale: "en_US.UTF-8",
		},
		Job: &clientpb.Job{ID: 7, Name: "job"},
	}
	payload := eventPayload(event)
	if payload["type"] != event.EventType || payload["data"] != "" || payload["dataKind"] != "none" {
		t.Errorf("basic event fields changed: %#v", payload)
	}
	session := payload["session"].(map[string]interface{})
	if session["locale"] != event.Session.Locale {
		t.Errorf("session locale = %q, want %q", session["locale"], event.Session.Locale)
	}
	job := payload["job"].(map[string]interface{})
	if job["id"] != event.Job.ID || job["name"] != event.Job.Name {
		t.Errorf("job payload changed: %#v", job)
	}
}

func TestEventPayloadExplicitTextData(t *testing.T) {
	text := "解码失败：\ufffd\n完成 ✓"
	for _, eventType := range []string{
		"client-toast",
		"canary", "watchtower",
		"build", "build-completed", "profile", "website", "loot-added",
		"external-build", "external-acknowledge", "external-build-failed", "external-build-completed",
		"crackstation-connected", "crackstation-disconnected",
		"wireguard-newpeer", "multiplayer-wireguard-newpeer", "multiplayer-wireguard-removed",
	} {
		t.Run(eventType, func(t *testing.T) {
			payload := eventPayload(&clientpb.Event{EventType: eventType, Data: []byte(text)})
			if payload["dataKind"] != "text" || payload["data"] != text {
				t.Fatalf("text event payload = %#v, want exact text and dataKind text", payload)
			}
		})
	}
}

func TestEventPayloadBinaryDataNeverBecomesDisplayText(t *testing.T) {
	// This is valid protobuf (field 1, length 13) made entirely from bytes that
	// the previous frontend heuristic could mistake for printable text.
	raw := append([]byte{0x0a, 0x0d}, []byte("abcdefghijklm")...)
	for _, eventType := range []string{"beacon-taskresult", "ai-conversation", "crack-status", "crack-benchmark", "session-connected", "unknown-event"} {
		t.Run(eventType, func(t *testing.T) {
			payload := eventPayload(&clientpb.Event{EventType: eventType, Data: raw})
			if payload["dataKind"] != "binary" || payload["data"] != "" {
				t.Fatalf("binary event payload = %#v, want empty data and dataKind binary", payload)
			}
		})
	}
}

func TestEventPayloadTrafficEncoderProgressIsBinary(t *testing.T) {
	raw, err := proto.Marshal(&clientpb.TrafficEncoderTests{TotalTests: 1})
	if err != nil {
		t.Fatalf("marshal TrafficEncoderTests: %v", err)
	}
	if len(raw) == 0 {
		t.Fatal("TrafficEncoderTests fixture unexpectedly empty")
	}
	payload := eventPayload(&clientpb.Event{EventType: "traffic-encoder-test-progress", Data: raw})
	if payload["dataKind"] != "binary" || payload["data"] != "" {
		t.Fatalf("traffic encoder progress payload = %#v, want empty data and dataKind binary", payload)
	}
}
