package app

import "testing"

func TestInteractiveShellEncoding(t *testing.T) {
	tests := []struct {
		name   string
		locale string
		want   string
	}{
		{name: "default UTF-8", locale: "", want: "utf-8"},
		{name: "explicit UTF-8", locale: "en_US.UTF-8", want: "utf-8"},
		{name: "Simplified Chinese", locale: "zh-CN", want: "gb18030"},
		{name: "Traditional Chinese", locale: "zh-TW", want: "big5"},
		{name: "Japanese", locale: "ja-JP", want: "shift_jis"},
		{name: "Japanese EUC", locale: "ja_JP.EUC-JP", want: "euc-jp"},
		{name: "Korean", locale: "ko-KR", want: "euc-kr"},
		{name: "Cyrillic", locale: "ru-RU", want: "windows-1251"},
		{name: "Western European", locale: "de-DE", want: "windows-1252"},
		{name: "Central European", locale: "pl-PL", want: "windows-1250"},
		{name: "Greek", locale: "el-GR", want: "windows-1253"},
		{name: "Turkish", locale: "tr-TR", want: "windows-1254"},
		{name: "Baltic", locale: "lv-LV", want: "windows-1257"},
		{name: "Hebrew", locale: "he-IL", want: "windows-1255"},
		{name: "Arabic", locale: "ar-EG", want: "windows-1256"},
		{name: "Thai", locale: "th-TH", want: "windows-874"},
		{name: "Vietnamese", locale: "vi-VN", want: "windows-1258"},
		{name: "unknown locale defaults to UTF-8", locale: "und", want: "utf-8"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := &App{shells: map[string]*shellHandle{
				"42": {tunnelID: 42, sessionID: "target", locale: tc.locale},
			}}
			if got := a.InteractiveShellEncoding("42"); got != tc.want {
				t.Fatalf("InteractiveShellEncoding(42) = %q, want %q for locale %q", got, tc.want, tc.locale)
			}
		})
	}
}

func TestInteractiveShellEncodingUnknownTunnelDefaultsToUTF8(t *testing.T) {
	a := &App{}
	if got := a.InteractiveShellEncoding("missing"); got != "utf-8" {
		t.Fatalf("InteractiveShellEncoding(missing) = %q, want utf-8", got)
	}
}
