package app

import (
	"context"
	"testing"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"google.golang.org/grpc"
)

type shellSessionRPC struct {
	rpcpb.SliverRPCClient
	sessions []*clientpb.Session
}

func (r shellSessionRPC) GetSessions(context.Context, *commonpb.Empty, ...grpc.CallOption) (*clientpb.Sessions, error) {
	return &clientpb.Sessions{Sessions: r.sessions}, nil
}

func TestGetSessionTextEncoding(t *testing.T) {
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
			a := &App{client: &sliverclient.Client{RPC: shellSessionRPC{sessions: []*clientpb.Session{
				{ID: "target", Locale: tc.locale},
			}}}}
			if got := a.GetSessionTextEncoding("target"); got != tc.want {
				t.Fatalf("GetSessionTextEncoding(target) = %q, want %q for locale %q", got, tc.want, tc.locale)
			}
		})
	}
}

func TestStartInteractiveShellStreamUnknownTunnel(t *testing.T) {
	a := &App{}
	if err := a.StartInteractiveShellStream("missing"); err == nil {
		t.Fatal("StartInteractiveShellStream(missing) succeeded, want not-found error")
	}
}

func TestGetSessionTextEncodingDefaultsToUTF8(t *testing.T) {
	a := &App{}
	if got := a.GetSessionTextEncoding("missing"); got != "utf-8" {
		t.Fatalf("GetSessionTextEncoding without a client = %q, want utf-8", got)
	}

	a.client = &sliverclient.Client{RPC: shellSessionRPC{}}
	if got := a.GetSessionTextEncoding("missing"); got != "utf-8" {
		t.Fatalf("GetSessionTextEncoding for an unknown session = %q, want utf-8", got)
	}
}
