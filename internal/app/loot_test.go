package app

import (
	"bytes"
	"context"
	"testing"

	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	"google.golang.org/grpc"
)

type fakeLootRPC struct {
	rpcpb.SliverRPCClient
	loot *clientpb.Loot
}

func (f *fakeLootRPC) LootContent(_ context.Context, _ *clientpb.Loot, _ ...grpc.CallOption) (*clientpb.Loot, error) {
	return f.loot, nil
}

func newLootTestApp(rpc *fakeLootRPC) *App {
	return &App{ctx: context.Background(), client: &sliverclient.Client{RPC: rpc}}
}

func TestFetchLootReturnsTextPreview(t *testing.T) {
	app := newLootTestApp(&fakeLootRPC{loot: &clientpb.Loot{
		ID: "loot-1", Name: "notes", FileType: clientpb.FileType_TEXT,
		File: &commonpb.File{Name: "notes.txt", Data: []byte("hello\nworld")},
	}})
	got, err := app.FetchLoot("loot-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "loot-1" || got.Name != "notes" || got.FileName != "notes.txt" {
		t.Fatalf("metadata = %#v", got)
	}
	if got.Binary || got.Truncated || got.Text != "hello\nworld" || got.Size != 11 {
		t.Fatalf("content = %#v", got)
	}
}

func TestFetchLootMarksBinaryContent(t *testing.T) {
	app := newLootTestApp(&fakeLootRPC{loot: &clientpb.Loot{
		ID: "loot-2", Name: "blob", FileType: clientpb.FileType_BINARY,
		File: &commonpb.File{Name: "blob.bin", Data: []byte{0x00, 0xff, 0x01}},
	}})
	got, err := app.FetchLoot("loot-2")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Binary || got.Text != "" || got.Size != 3 {
		t.Fatalf("content = %#v", got)
	}
}

func TestFetchLootTruncatesLargeTextPreview(t *testing.T) {
	data := bytes.Repeat([]byte("a"), maxLootPreview+10)
	app := newLootTestApp(&fakeLootRPC{loot: &clientpb.Loot{
		ID: "loot-3", Name: "large", FileType: clientpb.FileType_TEXT,
		File: &commonpb.File{Name: "large.txt", Data: data},
	}})
	got, err := app.FetchLoot("loot-3")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Truncated || len(got.Text) != maxLootPreview || got.Size != int64(len(data)) {
		t.Fatalf("content = truncated=%v text=%d size=%d", got.Truncated, len(got.Text), got.Size)
	}
}

func TestFetchLootRejectsMissingFile(t *testing.T) {
	app := newLootTestApp(&fakeLootRPC{loot: &clientpb.Loot{ID: "loot-4", Name: "empty"}})
	if _, err := app.FetchLoot("loot-4"); err == nil {
		t.Fatal("FetchLoot() succeeded, want missing file error")
	}
}
