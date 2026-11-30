package app

import (
	"context"
	"testing"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"google.golang.org/grpc"
)

type shellSessionRPC struct {
	rpcpb.SliverRPCClient
	sessions          []*clientpb.Session
	executeResponse   *sliverpb.Execute
	assemblyResponse  *sliverpb.ExecuteAssembly
	wasmResponse      *sliverpb.ExecWasmExtension
	extensionResponse *sliverpb.CallExtension
	downloadResponse  *sliverpb.Download
}

func (r shellSessionRPC) GetSessions(context.Context, *commonpb.Empty, ...grpc.CallOption) (*clientpb.Sessions, error) {
	return &clientpb.Sessions{Sessions: r.sessions}, nil
}

func (r shellSessionRPC) Execute(context.Context, *sliverpb.ExecuteReq, ...grpc.CallOption) (*sliverpb.Execute, error) {
	return r.executeResponse, nil
}

func (r shellSessionRPC) ExecuteWindows(context.Context, *sliverpb.ExecuteWindowsReq, ...grpc.CallOption) (*sliverpb.Execute, error) {
	return r.executeResponse, nil
}

func (r shellSessionRPC) ExecuteAssembly(context.Context, *sliverpb.ExecuteAssemblyReq, ...grpc.CallOption) (*sliverpb.ExecuteAssembly, error) {
	return r.assemblyResponse, nil
}

func (r shellSessionRPC) ExecWasmExtension(context.Context, *sliverpb.ExecWasmExtensionReq, ...grpc.CallOption) (*sliverpb.ExecWasmExtension, error) {
	return r.wasmResponse, nil
}

func (r shellSessionRPC) RegisterExtension(context.Context, *sliverpb.RegisterExtensionReq, ...grpc.CallOption) (*sliverpb.RegisterExtension, error) {
	return &sliverpb.RegisterExtension{}, nil
}

func (r shellSessionRPC) CallExtension(context.Context, *sliverpb.CallExtensionReq, ...grpc.CallOption) (*sliverpb.CallExtension, error) {
	return r.extensionResponse, nil
}

func (r shellSessionRPC) Download(context.Context, *sliverpb.DownloadReq, ...grpc.CallOption) (*sliverpb.Download, error) {
	return r.downloadResponse, nil
}

func TestGetSessionTextEncoding(t *testing.T) {
	tests := []struct {
		name   string
		goos   string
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
		{name: "Unix English IETF remains UTF-8", goos: "linux", locale: "en-US", want: "utf-8"},
		{name: "Unix Japanese IETF remains UTF-8", goos: "linux", locale: "ja-JP", want: "utf-8"},
		{name: "Unix Chinese IETF remains UTF-8", goos: "linux", locale: "zh-CN", want: "utf-8"},
		{name: "macOS Japanese IETF remains UTF-8", goos: "darwin", locale: "ja-JP", want: "utf-8"},
		{name: "Unix explicit legacy codeset", goos: "linux", locale: "ja_JP.EUC-JP", want: "euc-jp"},
		{name: "Windows explicit GBK codeset", goos: "windows", locale: "zh_CN.GBK", want: "gbk"},
		{name: "unknown locale defaults to UTF-8", locale: "und", want: "utf-8"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			goos := tc.goos
			if goos == "" {
				goos = "windows"
			}
			a := &App{client: &sliverclient.Client{RPC: shellSessionRPC{sessions: []*clientpb.Session{
				{ID: "target", OS: goos, Locale: tc.locale},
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
