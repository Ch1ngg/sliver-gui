package app

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	certificatePairTTL = 5 * time.Minute
	maxCertificateSize = 1 << 20
)

// CertificatePairSelection contains display metadata and an opaque capability,
// never certificate or private key bytes.
type CertificatePairSelection struct {
	Token           string `json:"token"`
	CertificateName string `json:"certificateName"`
	KeyName         string `json:"keyName"`
}

type certificatePair struct {
	cert      []byte
	key       []byte
	expiresAt time.Time
	timer     *time.Timer
}

func (p *certificatePair) clear() {
	if p == nil {
		return
	}
	zeroBytes(p.cert)
	zeroBytes(p.key)
	p.cert = nil
	p.key = nil
}

// ChooseCertificatePair uses two native dialogs and retains a validated pair
// only in Go memory for a bounded, one-time HTTPS listener start.
func (a *App) ChooseCertificatePair() (CertificatePairSelection, error) {
	openDialog := a.safeOpenFileDialog
	if a.openFileDialog != nil {
		openDialog = a.openFileDialog
	}
	certificatePath, err := openDialog(runtime.OpenDialogOptions{
		Title: a.dialogText("Choose PEM Certificate"),
		Filters: []runtime.FileFilter{{
			DisplayName: a.dialogText("PEM Certificate (*.pem, *.crt, *.cer)"), Pattern: "*.pem;*.crt;*.cer",
		}},
	})
	if err != nil {
		return CertificatePairSelection{}, err
	}
	if certificatePath == "" {
		return CertificatePairSelection{}, fmt.Errorf("certificate selection canceled")
	}
	keyPath, err := openDialog(runtime.OpenDialogOptions{
		Title: a.dialogText("Choose PEM Private Key"),
		Filters: []runtime.FileFilter{{
			DisplayName: a.dialogText("PEM Private Key (*.pem, *.key)"), Pattern: "*.pem;*.key",
		}},
	})
	if err != nil {
		return CertificatePairSelection{}, err
	}
	if keyPath == "" {
		return CertificatePairSelection{}, fmt.Errorf("private key selection canceled")
	}
	return a.loadCertificatePair(certificatePath, keyPath, certificatePairTTL)
}

func (a *App) loadCertificatePair(certificatePath, keyPath string, ttl time.Duration) (CertificatePairSelection, error) {
	cert, err := readCertificateFile(certificatePath)
	if err != nil {
		return CertificatePairSelection{}, fmt.Errorf("read selected certificate: %w", err)
	}
	key, err := readCertificateFile(keyPath)
	if err != nil {
		zeroBytes(cert)
		return CertificatePairSelection{}, fmt.Errorf("read selected private key: %w", err)
	}
	return a.storeCertificatePair(cert, key, filepath.Base(certificatePath), filepath.Base(keyPath), ttl)
}

func readCertificateFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("selected path is not a regular file")
	}
	if info.Size() > maxCertificateSize {
		return nil, fmt.Errorf("selected PEM file exceeds %d bytes", maxCertificateSize)
	}
	return os.ReadFile(path)
}

// storeCertificatePair takes ownership of cert and key on every return path.
func (a *App) storeCertificatePair(cert, key []byte, certificateName, keyName string, ttl time.Duration) (CertificatePairSelection, error) {
	if _, err := tls.X509KeyPair(cert, key); err != nil {
		zeroBytes(cert)
		zeroBytes(key)
		return CertificatePairSelection{}, fmt.Errorf("invalid PEM certificate/private key pair: %w", err)
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		zeroBytes(cert)
		zeroBytes(key)
		return CertificatePairSelection{}, fmt.Errorf("create certificate capability: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)
	zeroBytes(tokenBytes)
	pair := &certificatePair{cert: cert, key: key, expiresAt: time.Now().Add(ttl)}

	a.certificateMu.Lock()
	if a.certificatePairs == nil {
		a.certificatePairs = make(map[string]*certificatePair)
	}
	if _, exists := a.certificatePairs[token]; exists {
		a.certificateMu.Unlock()
		pair.clear()
		return CertificatePairSelection{}, fmt.Errorf("create unique certificate capability")
	}
	a.certificatePairs[token] = pair
	pair.timer = time.AfterFunc(ttl, func() { a.expireCertificatePair(token, pair) })
	a.certificateMu.Unlock()
	return CertificatePairSelection{Token: token, CertificateName: certificateName, KeyName: keyName}, nil
}

func (a *App) expireCertificatePair(token string, expected *certificatePair) {
	a.certificateMu.Lock()
	pair := a.certificatePairs[token]
	if pair == expected {
		delete(a.certificatePairs, token)
	}
	a.certificateMu.Unlock()
	if pair == expected {
		pair.clear()
	}
}

func (a *App) consumeCertificatePair(token string) (*certificatePair, error) {
	a.certificateMu.Lock()
	pair := a.certificatePairs[token]
	if pair != nil {
		delete(a.certificatePairs, token)
		if pair.timer != nil {
			pair.timer.Stop()
		}
	}
	a.certificateMu.Unlock()
	if pair == nil || time.Now().After(pair.expiresAt) {
		pair.clear()
		return nil, fmt.Errorf("the selected certificate pair is no longer available")
	}
	return pair, nil
}

func (a *App) clearCertificatePairs() {
	a.certificateMu.Lock()
	pairs := make([]*certificatePair, 0, len(a.certificatePairs))
	for token, pair := range a.certificatePairs {
		delete(a.certificatePairs, token)
		if pair.timer != nil {
			pair.timer.Stop()
		}
		pairs = append(pairs, pair)
	}
	a.certificateMu.Unlock()
	for _, pair := range pairs {
		pair.clear()
	}
}
