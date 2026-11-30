package app

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rc4"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"runtime"
	"sliver-gui/internal/sliverclient"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"google.golang.org/protobuf/proto"
)

type stageOptions struct {
	Compression string
	AESKey      string
	AESIV       string
	RC4Key      string
}

func validateStageOptions(options stageOptions) error {
	switch options.Compression {
	case "", "none", "gzip", "zlib", "deflate":
	default:
		return fmt.Errorf("unsupported stage compression %q", options.Compression)
	}
	if options.AESKey != "" && options.RC4Key != "" {
		return fmt.Errorf("AES and RC4 encryption cannot be used together")
	}
	if options.AESKey != "" {
		keyLength := len([]byte(options.AESKey))
		if keyLength != 16 && keyLength != 32 {
			return fmt.Errorf("AES key must be exactly 16 or 32 UTF-8 bytes")
		}
		iv := options.AESIV
		if iv == "" {
			iv = "0000000000000000"
		}
		if len([]byte(iv)) != aes.BlockSize {
			return fmt.Errorf("AES IV must be exactly 16 UTF-8 bytes")
		}
	} else if options.AESIV != "" {
		return fmt.Errorf("an AES IV requires an AES key")
	}
	if length := len([]byte(options.RC4Key)); length > 256 {
		return fmt.Errorf("RC4 key must be between 1 and 256 UTF-8 bytes")
	}
	return nil
}

// buildStagePayload applies the reference transform order: compression, then
// optional encryption, then a four-byte little-endian prefix containing the
// transformed payload length.
func buildStagePayload(source []byte, options stageOptions) ([]byte, error) {
	if err := validateStageOptions(options); err != nil {
		return nil, err
	}
	payload, err := compressStagePayload(source, options.Compression)
	if err != nil {
		return nil, err
	}
	defer func() { zeroBytes(payload) }()

	if options.AESKey != "" {
		encrypted, encryptErr := encryptStageAES(payload, options.AESKey, options.AESIV)
		zeroBytes(payload)
		payload = encrypted
		if encryptErr != nil {
			return nil, encryptErr
		}
	}
	if options.RC4Key != "" {
		encrypted, encryptErr := encryptStageRC4(payload, options.RC4Key)
		zeroBytes(payload)
		payload = encrypted
		if encryptErr != nil {
			return nil, encryptErr
		}
	}
	if uint64(len(payload)) > math.MaxUint32 {
		return nil, fmt.Errorf("stage payload exceeds the 32-bit size prefix")
	}
	framed := make([]byte, 4+len(payload))
	binary.LittleEndian.PutUint32(framed[:4], uint32(len(payload)))
	copy(framed[4:], payload)
	return framed, nil
}

func compressStagePayload(source []byte, compression string) (payload []byte, err error) {
	if compression == "" || compression == "none" {
		return bytes.Clone(source), nil
	}
	var output bytes.Buffer
	succeeded := false
	defer func() {
		if !succeeded {
			zeroBytes(output.Bytes())
		}
	}()
	var writer io.WriteCloser
	switch compression {
	case "gzip":
		writer = gzip.NewWriter(&output)
	case "zlib":
		writer = zlib.NewWriter(&output)
	case "deflate":
		writer, err = flate.NewWriter(&output, flate.BestCompression)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported stage compression %q", compression)
	}
	if _, err = writer.Write(source); err != nil {
		_ = writer.Close()
		return nil, err
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	succeeded = true
	return output.Bytes(), nil
}

func encryptStageAES(source []byte, keyText, ivText string) ([]byte, error) {
	key := []byte(keyText)
	iv := []byte(ivText)
	if len(iv) == 0 {
		iv = []byte("0000000000000000")
	}
	defer zeroBytes(key)
	defer zeroBytes(iv)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("AES IV must be exactly 16 UTF-8 bytes")
	}
	padding := aes.BlockSize - len(source)%aes.BlockSize
	output := make([]byte, aes.BlockSize+len(source)+padding)
	copy(output[:aes.BlockSize], iv)
	copy(output[aes.BlockSize:], source)
	for i := len(output) - padding; i < len(output); i++ {
		output[i] = byte(padding)
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(output[aes.BlockSize:], output[aes.BlockSize:])
	return output, nil
}

func encryptStageRC4(source []byte, keyText string) ([]byte, error) {
	key := []byte(keyText)
	defer zeroBytes(key)
	stream, err := rc4.NewCipher(key)
	if err != nil {
		return nil, err
	}
	output := make([]byte, len(source))
	stream.XORKeyStream(output, source)
	return output, nil
}

func (a *App) startStageListener(client *sliverclient.Client, req ListenerRequest) (uint32, error) {
	profiles, err := client.RPC.ImplantProfiles(a.ctx, &commonpb.Empty{})
	if err != nil {
		return 0, err
	}
	var saved *clientpb.ImplantConfig
	for _, profile := range profiles.Profiles {
		if profile.Name == req.ProfileName {
			saved = profile.Config
			break
		}
	}
	if saved == nil {
		return 0, fmt.Errorf("profile %q has no implant configuration", req.ProfileName)
	}
	config := proto.Clone(saved).(*clientpb.ImplantConfig)
	config.ID = ""
	config.ImplantProfileID = ""
	config.ImplantBuilds = nil

	generated, err := client.GenerateImplant(a.ctx, &clientpb.GenerateReq{Name: "", Config: config})
	if err != nil {
		return 0, err
	}
	if generated == nil || generated.File == nil {
		return 0, fmt.Errorf("server returned no stage payload")
	}
	defer zeroBytes(generated.File.Data)
	payload, err := buildStagePayload(generated.File.Data, stageOptions{
		Compression: req.Compression, AESKey: req.AESKey, AESIV: req.AESIV, RC4Key: req.RC4Key,
	})
	if err != nil {
		return 0, err
	}
	defer zeroBytes(payload)
	response, err := client.RPC.StartTCPStagerListener(a.ctx, &clientpb.StagerListenerReq{
		Protocol: clientpb.StageProtocol_TCP, Host: req.Host, Port: req.Port,
		Data: payload, ProfileName: req.ProfileName,
	})
	if err != nil {
		return 0, err
	}
	if response == nil {
		return 0, fmt.Errorf("server returned no stager job")
	}
	return response.JobID, nil
}

func zeroBytes(data []byte) {
	for i := range data {
		data[i] = 0
	}
	runtime.KeepAlive(data)
}
