package janus

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/caddyserver/caddy/v2/caddyconfig"
	_ "github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddytls"
)

// TestPQHybridCurvesNamed pins that each hybrid name resolves, through
// caddytls.SupportedCurves, to the crypto/tls group of the same name — a
// swapped constant would select the wrong key exchange silently.
func TestPQHybridCurvesNamed(t *testing.T) {
	want := map[string]tls.CurveID{
		"x25519mlkem768":     tls.X25519MLKEM768,
		"secp256r1mlkem768":  tls.SecP256r1MLKEM768,
		"secp384r1mlkem1024": tls.SecP384r1MLKEM1024,
	}
	for name, id := range want {
		got, ok := caddytls.SupportedCurves[name]
		if !ok {
			t.Errorf("curve %q is not a caddytls curve name", name)
			continue
		}
		if got != id {
			t.Errorf("curve %q maps to %v, want %v", name, got, id)
		}
	}
}

// TestPQHybridCurvesCaddyfile pins that the stock `tls { curves … }`
// directive accepts the hybrid names and carries them into the
// connection policy.
func TestPQHybridCurvesCaddyfile(t *testing.T) {
	src := `app.test {
	tls internal {
		curves secp384r1mlkem1024 x25519mlkem768 secp256r1mlkem768 secp384r1
	}
	respond ok
}
`
	out, warns, err := caddyconfig.GetAdapter("caddyfile").Adapt([]byte(src), nil)
	if err != nil {
		t.Fatalf("adapt: %v", err)
	}
	if len(warns) != 0 {
		t.Fatalf("adapt warnings: %v", warns)
	}
	if !strings.Contains(string(out), `"curves":["secp384r1mlkem1024","x25519mlkem768","secp256r1mlkem768","secp384r1"]`) {
		t.Fatalf("adapted config does not carry the curves list:\n%s", out)
	}
}

// TestPQHybridCurvesHandshake proves each registered group completes a
// real TLS 1.3 handshake when it is the only group both sides allow.
func TestPQHybridCurvesHandshake(t *testing.T) {
	cert := selfSignedP384(t)
	for name, id := range pqHybridCurves {
		srv := &tls.Config{Certificates: []tls.Certificate{cert}, CurvePreferences: []tls.CurveID{caddytls.SupportedCurves[name]}}
		cli := &tls.Config{InsecureSkipVerify: true, CurvePreferences: []tls.CurveID{id}, MinVersion: tls.VersionTLS13}
		c1, c2 := net.Pipe()
		errc := make(chan error, 1)
		go func() {
			s := tls.Server(c1, srv)
			errc <- s.Handshake()
		}()
		c := tls.Client(c2, cli)
		if err := c.Handshake(); err != nil {
			t.Fatalf("%s: client handshake: %v", name, err)
		}
		if got := c.ConnectionState().CurveID; got != id {
			t.Fatalf("%s: negotiated %v, want %v", name, got, id)
		}
		if err := <-errc; err != nil {
			t.Fatalf("%s: server handshake: %v", name, err)
		}
		// Close the pipe ends, not the TLS conns: a close_notify on a
		// synchronous pipe blocks until the peer reads it.
		c1.Close()
		c2.Close()
	}
}

func selfSignedP384(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		DNSNames:     []string{"app.test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}
