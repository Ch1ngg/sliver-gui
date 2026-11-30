package app

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"google.golang.org/grpc"
)

type fileWebsiteRPC struct {
	rpcpb.SliverRPCClient

	uploadReq   *sliverpb.UploadReq
	uploadCalls int

	websiteReq   *clientpb.Website
	websiteResp  *clientpb.Website
	websiteCalls int

	websitesResp  *clientpb.Websites
	websitesCalls int

	addContentReq   *clientpb.WebsiteAddContent
	addContentCalls int
}

func (f *fileWebsiteRPC) Upload(_ context.Context, req *sliverpb.UploadReq, _ ...grpc.CallOption) (*sliverpb.Upload, error) {
	f.uploadCalls++
	f.uploadReq = req
	return &sliverpb.Upload{Path: req.Path}, nil
}

func (f *fileWebsiteRPC) Website(_ context.Context, req *clientpb.Website, _ ...grpc.CallOption) (*clientpb.Website, error) {
	f.websiteCalls++
	f.websiteReq = req
	return f.websiteResp, nil
}

func (f *fileWebsiteRPC) Websites(_ context.Context, _ *commonpb.Empty, _ ...grpc.CallOption) (*clientpb.Websites, error) {
	f.websitesCalls++
	if f.websitesResp == nil {
		return &clientpb.Websites{}, nil
	}
	return f.websitesResp, nil
}

func (f *fileWebsiteRPC) WebsiteAddContent(_ context.Context, req *clientpb.WebsiteAddContent, _ ...grpc.CallOption) (*clientpb.Website, error) {
	f.addContentCalls++
	f.addContentReq = req
	return &clientpb.Website{Name: req.Name}, nil
}

func newFileWebsiteTestApp(rpc *fileWebsiteRPC) *App {
	return &App{ctx: context.Background(), client: &sliverclient.Client{RPC: rpc}}
}

func TestChooseLocalFileUsesSafeNativeDialog(t *testing.T) {
	a := &App{ctx: context.Background()}
	var options runtime.OpenDialogOptions
	a.openFileDialog = func(got runtime.OpenDialogOptions) (string, error) {
		options = got
		return "/tmp/报告.txt", nil
	}

	got, err := a.ChooseLocalFile("Select text file")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/tmp/报告.txt" {
		t.Fatalf("ChooseLocalFile() = %q, want selected path", got)
	}
	if options.Title != "Select text file" {
		t.Fatalf("dialog title = %q, want Select text file", options.Title)
	}
}

func TestWriteRemoteTextFileUploadsUTF8(t *testing.T) {
	rpc := &fileWebsiteRPC{}
	a := newFileWebsiteTestApp(rpc)
	content := "第一行\nsecond line 🌍\n"
	path := "/tmp/报告.txt"

	if err := a.WriteRemoteTextFile("session-id", path, content); err != nil {
		t.Fatal(err)
	}
	if rpc.uploadCalls != 1 {
		t.Fatalf("Upload calls = %d, want 1", rpc.uploadCalls)
	}
	req := rpc.uploadReq
	if req.GetRequest().GetSessionID() != "session-id" {
		t.Errorf("session ID = %q, want session-id", req.GetRequest().GetSessionID())
	}
	if req.Path != path {
		t.Errorf("path = %q, want %q", req.Path, path)
	}
	if !bytes.Equal(req.Data, []byte(content)) {
		t.Errorf("uploaded bytes = %q, want UTF-8 %q", req.Data, []byte(content))
	}
}

func TestWriteRemoteTextFileAllowsEmptyContent(t *testing.T) {
	rpc := &fileWebsiteRPC{}
	a := newFileWebsiteTestApp(rpc)
	if err := a.WriteRemoteTextFile("session-id", "empty.txt", ""); err != nil {
		t.Fatal(err)
	}
	if rpc.uploadCalls != 1 || len(rpc.uploadReq.Data) != 0 {
		t.Fatalf("empty upload = calls %d, bytes %d; want 1, 0", rpc.uploadCalls, len(rpc.uploadReq.Data))
	}
}

func TestWriteRemoteTextFileRejectsInvalidBasename(t *testing.T) {
	for _, path := range []string{"", ".", "..", "/tmp/", `C:\tmp\`} {
		t.Run(path, func(t *testing.T) {
			rpc := &fileWebsiteRPC{}
			a := newFileWebsiteTestApp(rpc)
			if err := a.WriteRemoteTextFile("session-id", path, "content"); err == nil {
				t.Fatalf("WriteRemoteTextFile(%q) succeeded, want validation error", path)
			}
			if rpc.uploadCalls != 0 {
				t.Fatalf("Upload calls = %d, want 0", rpc.uploadCalls)
			}
		})
	}
}

func TestGetWebsiteReturnsSortedMetadataWithoutContent(t *testing.T) {
	rpc := &fileWebsiteRPC{websiteResp: &clientpb.Website{
		ID:   "website-id",
		Name: "docs",
		Contents: map[string]*clientpb.WebContent{
			"/z.txt":  {Path: "/z.txt", ContentType: "text/plain; charset=utf-8", Size: 12, Content: []byte("secret-z")},
			"/a.html": {Path: "/a.html", ContentType: "text/html; charset=utf-8", Size: 34, Content: []byte("secret-a")},
		},
	}}
	a := newFileWebsiteTestApp(rpc)

	got, err := a.GetWebsite("docs")
	if err != nil {
		t.Fatal(err)
	}
	want := WebsiteDetail{
		ID:   "website-id",
		Name: "docs",
		Contents: []WebsiteContentView{
			{Path: "/a.html", ContentType: "text/html; charset=utf-8", Size: 34},
			{Path: "/z.txt", ContentType: "text/plain; charset=utf-8", Size: 12},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetWebsite() = %#v, want %#v", got, want)
	}
	if rpc.websiteReq.GetName() != "docs" {
		t.Errorf("Website request name = %q, want docs", rpc.websiteReq.GetName())
	}
	serialized, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(serialized), "secret") || strings.Contains(string(serialized), "content\"") {
		t.Fatalf("website metadata exposed content: %s", serialized)
	}
}

func TestReadWebsiteContentDecodesInternationalText(t *testing.T) {
	rpc := &fileWebsiteRPC{websiteResp: &clientpb.Website{
		Name: "docs",
		Contents: map[string]*clientpb.WebContent{
			"/utf16.txt": {Path: "/utf16.txt", Size: 6, Content: []byte{0xff, 0xfe, 0x60, 0x4f, 0x7d, 0x59}},
		},
	}}
	a := newFileWebsiteTestApp(rpc)

	got, err := a.ReadWebsiteContent("docs", "/utf16.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got != "你好" {
		t.Fatalf("ReadWebsiteContent() = %q, want 你好", got)
	}
}

func TestReadWebsiteContentEnforcesTwoMiBLimit(t *testing.T) {
	t.Run("exact limit", func(t *testing.T) {
		data := bytes.Repeat([]byte("a"), 2<<20)
		rpc := &fileWebsiteRPC{websiteResp: &clientpb.Website{Contents: map[string]*clientpb.WebContent{
			"/large.txt": {Path: "/large.txt", Size: uint64(len(data)), Content: data},
		}}}
		a := newFileWebsiteTestApp(rpc)
		got, err := a.ReadWebsiteContent("docs", "/large.txt")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2<<20 {
			t.Fatalf("decoded length = %d, want %d", len(got), 2<<20)
		}
	})

	for _, test := range []struct {
		name string
		size uint64
		data []byte
	}{
		{name: "content over limit", size: 2<<20 + 1, data: make([]byte, 2<<20+1)},
		{name: "metadata over limit", size: 2<<20 + 1, data: []byte("short")},
	} {
		t.Run(test.name, func(t *testing.T) {
			rpc := &fileWebsiteRPC{websiteResp: &clientpb.Website{Contents: map[string]*clientpb.WebContent{
				"/large.txt": {Path: "/large.txt", Size: test.size, Content: test.data},
			}}}
			a := newFileWebsiteTestApp(rpc)
			if _, err := a.ReadWebsiteContent("docs", "/large.txt"); err == nil {
				t.Fatal("ReadWebsiteContent() succeeded, want size error")
			}
		})
	}
}

func TestCreateWebsiteAddsInitialIndex(t *testing.T) {
	rpc := &fileWebsiteRPC{websitesResp: &clientpb.Websites{Websites: []*clientpb.Website{{Name: "other"}, {Name: "Docs"}}}}
	a := newFileWebsiteTestApp(rpc)
	html := "<!doctype html><meta charset=\"utf-8\"><h1>你好</h1>"

	if err := a.CreateWebsite("docs", html); err != nil {
		t.Fatal(err)
	}
	if rpc.addContentCalls != 1 {
		t.Fatalf("WebsiteAddContent calls = %d, want 1", rpc.addContentCalls)
	}
	if rpc.websitesCalls != 1 {
		t.Fatalf("Websites calls = %d, want 1", rpc.websitesCalls)
	}
	req := rpc.addContentReq
	if req.Name != "docs" {
		t.Errorf("website name = %q, want docs", req.Name)
	}
	if len(req.Contents) != 1 {
		t.Fatalf("content entries = %d, want 1", len(req.Contents))
	}
	content := req.Contents["/index.html"]
	if content == nil {
		t.Fatal("missing /index.html content")
	}
	if content.Path != "/index.html" {
		t.Errorf("content path = %q, want /index.html", content.Path)
	}
	if content.ContentType != "text/html; charset=utf-8" {
		t.Errorf("content type = %q, want text/html; charset=utf-8", content.ContentType)
	}
	if !bytes.Equal(content.Content, []byte(html)) || content.Size != uint64(len([]byte(html))) {
		t.Errorf("initial content = (%q, %d), want UTF-8 bytes and size %d", content.Content, content.Size, len([]byte(html)))
	}
}

func TestCreateWebsiteRejectsExactDuplicateWithoutOverwriting(t *testing.T) {
	rpc := &fileWebsiteRPC{websitesResp: &clientpb.Websites{Websites: []*clientpb.Website{
		{Name: "other"},
		{Name: "docs", Contents: map[string]*clientpb.WebContent{"/index.html": {Path: "/index.html", Content: []byte("original")}}},
	}}}
	a := newFileWebsiteTestApp(rpc)

	err := a.CreateWebsite(" docs ", "<h1>replacement</h1>")
	if err == nil || !strings.Contains(err.Error(), "website docs already exists") {
		t.Fatalf("CreateWebsite() error = %v, want exact-name duplicate rejection", err)
	}
	if rpc.websitesCalls != 1 {
		t.Fatalf("Websites calls = %d, want 1", rpc.websitesCalls)
	}
	if rpc.addContentCalls != 0 {
		t.Fatalf("WebsiteAddContent calls = %d, want 0; duplicate must not overwrite /index.html", rpc.addContentCalls)
	}
}

func TestCreateWebsiteRejectsEmptyNameOrContent(t *testing.T) {
	for _, test := range []struct {
		name string
		html string
	}{
		{name: "", html: "<h1>page</h1>"},
		{name: "   ", html: "<h1>page</h1>"},
		{name: "docs", html: ""},
	} {
		rpc := &fileWebsiteRPC{}
		a := newFileWebsiteTestApp(rpc)
		if err := a.CreateWebsite(test.name, test.html); err == nil {
			t.Fatalf("CreateWebsite(%q, %q) succeeded, want validation error", test.name, test.html)
		}
		if rpc.addContentCalls != 0 {
			t.Fatalf("WebsiteAddContent calls = %d, want 0", rpc.addContentCalls)
		}
	}
}
