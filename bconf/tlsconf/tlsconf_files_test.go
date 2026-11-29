package tlsconf

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestFiles 钉住文件对装载路径：合法对产出带 TLS 1.2 基线的配置，坏路径报错
// （websocket/sse 的 WithTLS 经此装载，panic 兜底在 Option 层）。
func TestFiles(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := writeKeyPair(t, dir)

	cfg, err := Files(certFile, keyFile)
	if err != nil {
		t.Fatalf("Files 合法对失败: %v", err)
	}
	if len(cfg.Certificates) != 1 {
		t.Fatalf("Certificates 应含一对证书，got %d", len(cfg.Certificates))
	}
	if cfg.MinVersion != tls.VersionTLS12 {
		t.Fatalf("MinVersion 应为 TLS 1.2（与契约面基线一致），got %v", cfg.MinVersion)
	}

	if _, err := Files(filepath.Join(dir, "nope.crt"), keyFile); err == nil {
		t.Fatal("坏证书路径必须返回 error")
	}
	if _, err := Files(certFile, filepath.Join(dir, "nope.key")); err == nil {
		t.Fatal("坏私钥路径必须返回 error")
	}
}

func writeKeyPair(t *testing.T, dir string) (certPath, keyPath string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "tlsconf-files-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPath = filepath.Join(dir, "cert.pem")
	keyPath = filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return certPath, keyPath
}
