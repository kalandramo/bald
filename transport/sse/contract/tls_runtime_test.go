package contract

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/pem"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/bconf/tlsconf"
	"github.com/kalandramo/bald/bconf/tlsconf/tlstest"
	"github.com/kalandramo/bald/transport/sse"
)

// TestProvider_TLSInvalid TLS 已声明却缺材料或材料非法时，构造失败并点名字段；
// 业务钩子不能在配置被拒绝之前运行，不能静默退回明文。
func TestProvider_TLSInvalid(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  *bootstrapv1.Server_TLS
	}{
		{"empty", &bootstrapv1.Server_TLS{}},
		{"missing file", &bootstrapv1.Server_TLS{File: &bootstrapv1.Server_TLS_File{CertPath: new(filepath.Join(t.TempDir(), "missing.pem"))}}},
		{"invalid pem", &bootstrapv1.Server_TLS{Config: &bootstrapv1.Server_TLS_Config{CertPem: []byte("invalid"), KeyPem: []byte("invalid")}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			factory := Provider(WithAfterBuild(func(context.Context, *sse.Server) error { called = true; return nil }))
			srv, cleanup, err := factory(t.Context(), &bootstrapv1.Server{Sse: &bootstrapv1.Server_Sse{Addr: "127.0.0.1:0", Tls: tc.cfg}})
			if err == nil || !strings.Contains(err.Error(), "server.sse.tls") {
				t.Fatalf("error=%v, want server.sse.tls configuration error", err)
			}
			if srv != nil || cleanup != nil || called {
				t.Fatalf("rejected TLS constructed server=%v cleanup=%v hook=%v", srv, cleanup != nil, called)
			}
		})
	}
}

// TestProvider_TLSRuntime 只声明契约 TLS 即可安全推流：文件与内联 PEM 都要
// 落到线上证书和 https 端点；CA 要求客户端证书；业务 Option 仍后写覆盖。
func TestProvider_TLSRuntime(t *testing.T) {
	certs, err := tlstest.Generate()
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := tlstest.Generate()
	if err != nil {
		t.Fatal(err)
	}
	certPath, keyPath := filepath.Join(t.TempDir(), "cert.pem"), filepath.Join(t.TempDir(), "key.pem")
	if err := os.WriteFile(certPath, certs.ServerCert, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, certs.ServerKey, 0600); err != nil {
		t.Fatal(err)
	}
	inline := func(c *tlstest.Certs) *bootstrapv1.Server_TLS {
		return &bootstrapv1.Server_TLS{Config: &bootstrapv1.Server_TLS_Config{CertPem: c.ServerCert, KeyPem: c.ServerKey}}
	}
	replacementTLS, err := tlsconf.Server(inline(replacement))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		cfg   *bootstrapv1.Server_TLS
		certs *tlstest.Certs
		mtls  bool
		opts  []Option
	}{
		{name: "inline", cfg: inline(certs), certs: certs},
		{name: "file", cfg: &bootstrapv1.Server_TLS{File: &bootstrapv1.Server_TLS_File{CertPath: new(certPath), KeyPath: new(keyPath)}}, certs: certs},
		{name: "mutual tls", cfg: certs.ServerTLS(), certs: certs, mtls: true},
		{name: "business override", cfg: inline(certs), certs: replacement, opts: []Option{WithServerOptions(sse.WithTLSConfig(replacementTLS))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := startContractServer(t, &bootstrapv1.Server_Sse{Addr: "127.0.0.1:0", Tls: tc.cfg}, tc.opts...)
			if !strings.HasPrefix(srv.Endpoint(), "https://") {
				t.Fatalf("Endpoint=%q, want https", srv.Endpoint())
			}
			srv.CreateStream("tls-probe")
			clientConfig, err := tlsconf.Client(&bootstrapv1.Server_TLS{Config: &bootstrapv1.Server_TLS_Config{CaPem: tc.certs.CA}})
			if err != nil {
				t.Fatal(err)
			}
			anonymous := tlsHTTPClient(t, clientConfig)
			if tc.mtls {
				resp, err := anonymous.Get(srv.Endpoint() + "/events?stream=tls-probe")
				if resp != nil {
					resp.Body.Close()
				}
				if err == nil {
					t.Fatal("mTLS accepted a client without a certificate")
				}
				pair, err := tls.X509KeyPair(tc.certs.ClientCert, tc.certs.ClientKey)
				if err != nil {
					t.Fatal(err)
				}
				clientConfig = clientConfig.Clone()
				clientConfig.Certificates = []tls.Certificate{pair}
			}
			client := tlsHTTPClient(t, clientConfig)
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.Endpoint()+"/events?stream=tls-probe", nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK || resp.TLS == nil || resp.TLS.Version < tls.VersionTLS12 {
				t.Fatalf("status=%s tls=%v", resp.Status, resp.TLS)
			}
			block, _ := pem.Decode(tc.certs.ServerCert)
			if block == nil {
				t.Fatal("generated certificate is not PEM")
			}
			if !bytes.Equal(resp.TLS.PeerCertificates[0].Raw, block.Bytes) {
				t.Fatal("server presented a different certificate")
			}
			srv.Publish(ctx, "tls-probe", &sse.Event{Data: []byte("tls-payload")})
			if got := readDataLine(t, resp.Body, time.Second); got != "tls-payload" {
				t.Fatalf("SSE data=%q", got)
			}
			resp.Body.Close()

			// 明文打到同一端口不能获得 SSE，即使路由与流均有效。
			plainURL := "http://" + strings.TrimPrefix(srv.Endpoint(), "https://") + "/events?stream=tls-probe"
			if plain, err := client.Get(plainURL); err == nil {
				plain.Body.Close()
				if plain.StatusCode == http.StatusOK {
					t.Fatal("TLS listener served SSE over plaintext")
				}
			}
		})
	}
}

func tlsHTTPClient(t *testing.T, cfg *tls.Config) *http.Client {
	t.Helper()
	tr := &http.Transport{TLSClientConfig: cfg}
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr, Timeout: 2 * time.Second}
}
