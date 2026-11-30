package app

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"io"
	"reflect"
	"testing"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"google.golang.org/protobuf/proto"
)

func TestBuildStagePayloadSizePrefixAndCompression(t *testing.T) {
	source := []byte{0x00, 0x01, 0x7f, 0xff}
	original := append([]byte(nil), source...)
	framed, err := buildStagePayload(source, stageOptions{Compression: "none"})
	if err != nil {
		t.Fatal(err)
	}
	defer zeroBytes(framed)
	if binary.LittleEndian.Uint32(framed[:4]) != uint32(len(source)) || !bytes.Equal(framed[4:], original) {
		t.Fatalf("raw frame = %x", framed)
	}
	if !bytes.Equal(source, original) {
		t.Fatal("stage builder mutated its source")
	}

	repeated := bytes.Repeat([]byte("repeatable stage payload "), 32)
	tests := []struct {
		compression string
		decode      func([]byte) ([]byte, error)
	}{
		{compression: "gzip", decode: func(data []byte) ([]byte, error) {
			reader, err := gzip.NewReader(bytes.NewReader(data))
			if err != nil {
				return nil, err
			}
			defer reader.Close()
			return io.ReadAll(reader)
		}},
		{compression: "zlib", decode: func(data []byte) ([]byte, error) {
			reader, err := zlib.NewReader(bytes.NewReader(data))
			if err != nil {
				return nil, err
			}
			defer reader.Close()
			return io.ReadAll(reader)
		}},
		{compression: "deflate", decode: func(data []byte) ([]byte, error) {
			reader := flate.NewReader(bytes.NewReader(data))
			defer reader.Close()
			return io.ReadAll(reader)
		}},
	}
	for _, test := range tests {
		t.Run(test.compression, func(t *testing.T) {
			framed, err := buildStagePayload(repeated, stageOptions{Compression: test.compression})
			if err != nil {
				t.Fatal(err)
			}
			defer zeroBytes(framed)
			body := framed[4:]
			if binary.LittleEndian.Uint32(framed[:4]) != uint32(len(body)) {
				t.Fatal("incorrect compressed payload size")
			}
			if len(body) >= len(repeated) {
				t.Fatalf("compressed size = %d, source size = %d", len(body), len(repeated))
			}
			decoded, err := test.decode(body)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(decoded, repeated) {
				t.Fatal("compression round trip changed stage")
			}
		})
	}
}

func TestBuildStagePayloadAESAndRC4(t *testing.T) {
	source := bytes.Repeat([]byte("secret stage payload "), 16)
	framed, err := buildStagePayload(source, stageOptions{
		Compression: "gzip", AESKey: "0123456789abcdef", AESIV: "fedcba9876543210",
	})
	if err != nil {
		t.Fatal(err)
	}
	body := framed[4:]
	iv, ciphertext := body[:aes.BlockSize], body[aes.BlockSize:]
	if string(iv) != "fedcba9876543210" {
		t.Fatalf("IV = %q", iv)
	}
	block, err := aes.NewCipher([]byte("0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	compressed := append([]byte(nil), ciphertext...)
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(compressed, compressed)
	padding := int(compressed[len(compressed)-1])
	compressed = compressed[:len(compressed)-padding]
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, source) {
		t.Fatal("AES/CBC did not encrypt the compressed payload")
	}
	zeroBytes(framed)
	zeroBytes(compressed)

	framed, err = buildStagePayload([]byte("payload"), stageOptions{Compression: "none", AESKey: "0123456789abcdef"})
	if err != nil {
		t.Fatal(err)
	}
	if string(framed[4:20]) != "0000000000000000" {
		t.Fatalf("default IV = %q", framed[4:20])
	}
	zeroBytes(framed)

	framed, err = buildStagePayload([]byte("Plaintext"), stageOptions{Compression: "none", RC4Key: "Key"})
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(framed[4:]); got != "bbf316e8d940af0ad3" {
		t.Fatalf("RC4 vector = %s", got)
	}
	zeroBytes(framed)
}

func TestBuildStagePayloadRejectsInvalidEncryption(t *testing.T) {
	tests := []stageOptions{
		{Compression: "none", AESKey: "0123456789abcdef", RC4Key: "rc4"},
		{Compression: "none", AESKey: "short"},
		{Compression: "none", AESKey: "0123456789abcdef", AESIV: "short"},
		{Compression: "none", AESIV: "0000000000000000"},
		{Compression: "none", RC4Key: string(make([]byte, 257))},
		{Compression: "unknown"},
	}
	for _, options := range tests {
		if _, err := buildStagePayload([]byte("payload"), options); err == nil {
			t.Fatalf("options %+v succeeded, want error", options)
		}
	}
}

func TestStartStageListenerClonesFullProfileAndClearsPayloads(t *testing.T) {
	source := bytes.Repeat([]byte("stage fixture "), 20)
	profileConfig := &clientpb.ImplantConfig{
		ID: "database-config", ImplantProfileID: "database-profile",
		ImplantBuilds: []*clientpb.ImplantBuild{{ID: "database-build", Name: "old-build"}},
		GOOS:          "windows", GOARCH: "amd64", Debug: true, ObfuscateSymbols: true,
		TemplateName: "custom", ConnectionStrategy: "rd", ReconnectInterval: 123,
		C2:            []*clientpb.ImplantC2{{URL: "mtls://implant.example:8888", Priority: 3}},
		CanaryDomains: []string{"canary.example"}, Exports: []string{"Run"},
	}
	original := proto.Clone(profileConfig).(*clientpb.ImplantConfig)
	rpc := &fakeListenerRPC{
		profiles: &clientpb.ImplantProfiles{Profiles: []*clientpb.ImplantProfile{{Name: "stage-profile", Config: profileConfig}}},
		generate: &clientpb.Generate{File: &commonpb.File{Name: "stage.bin", Data: source}},
	}
	app := newListenerTestApp(rpc)
	result, err := app.StartListener(ListenerRequest{
		Kind: "stage", Host: " 127.0.0.1 ", Port: 8443, ProfileName: "stage-profile",
		Compression: "gzip", AESKey: "0123456789abcdef", AESIV: "fedcba9876543210",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Job.ID != 16 || result.Job.ProfileName != "stage-profile" {
		t.Fatalf("stage result = %+v", result.Job)
	}
	if rpc.generateReq.Name != "" || rpc.generateReq.Config == profileConfig {
		t.Fatal("generation did not use an unnamed cloned profile config")
	}
	generatedConfig := rpc.generateReq.Config
	if generatedConfig.ID != "" || generatedConfig.ImplantProfileID != "" || generatedConfig.ImplantBuilds != nil {
		t.Fatalf("database identity was retained: %+v", generatedConfig)
	}
	if generatedConfig.GOOS != "windows" || generatedConfig.GOARCH != "amd64" || !generatedConfig.Debug ||
		generatedConfig.TemplateName != "custom" || generatedConfig.ConnectionStrategy != "rd" ||
		generatedConfig.ReconnectInterval != 123 || !reflect.DeepEqual(generatedConfig.C2, original.C2) ||
		!reflect.DeepEqual(generatedConfig.CanaryDomains, original.CanaryDomains) || !reflect.DeepEqual(generatedConfig.Exports, original.Exports) {
		t.Fatalf("full profile config was not preserved: %+v", generatedConfig)
	}
	if !proto.Equal(profileConfig, original) {
		t.Fatal("saved profile config was mutated")
	}
	if rpc.stageReq.Protocol != clientpb.StageProtocol_TCP || rpc.stageReq.Host != "127.0.0.1" ||
		rpc.stageReq.Port != 8443 || rpc.stageReq.ProfileName != "stage-profile" {
		t.Fatalf("stager request = %+v", rpc.stageReq)
	}
	if binary.LittleEndian.Uint32(rpc.stageData[:4]) != uint32(len(rpc.stageData)-4) {
		t.Fatal("stager payload has incorrect size prefix")
	}
	body := rpc.stageData[4:]
	if string(body[:16]) != "fedcba9876543210" {
		t.Fatal("stager payload does not prefix the AES IV")
	}
	if !allZero(source) || !allZero(rpc.generated) || !allZero(rpc.stageDataAlias) {
		t.Fatal("generated or staged sensitive buffer was not cleared")
	}
}
