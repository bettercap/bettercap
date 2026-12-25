package https_proxy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bettercap/bettercap/v2/firewall"
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"
	btls "github.com/bettercap/bettercap/v2/tls"

	"github.com/evilsocket/islazy/data"
)

type mockFirewall struct {
	forwarding   bool
	redirections []firewall.Redirection
}

func (m *mockFirewall) IsForwardingEnabled() bool { return m.forwarding }

func (m *mockFirewall) EnableForwarding(enabled bool) error {
	m.forwarding = enabled
	return nil
}

func (m *mockFirewall) EnableRedirection(r *firewall.Redirection, enabled bool) error {
	if enabled {
		m.redirections = append(m.redirections, *r)
		return nil
	}
	for i, red := range m.redirections {
		if red.String() == r.String() {
			m.redirections = append(m.redirections[:i], m.redirections[i+1:]...)
			break
		}
	}
	return nil
}

func (m *mockFirewall) Restore() {
	m.redirections = nil
	m.forwarding = false
}

func newTestSession(t *testing.T, fw firewall.FirewallManager) *session.Session {
	t.Helper()
	env, err := session.NewEnvironment("")
	if err != nil {
		t.Fatal(err)
	}
	aliases, err := data.NewMemUnsortedKV()
	if err != nil {
		t.Fatal(err)
	}
	iface := network.NewEndpointNoResolve("192.168.1.100", "aa:bb:cc:dd:ee:ff", "eth0", 24)
	gateway := network.NewEndpointNoResolve("192.168.1.1", "11:22:33:44:55:66", "gateway", 24)
	lan := network.NewLAN(iface, gateway, aliases, func(*network.Endpoint) {}, func(*network.Endpoint) {})

	return &session.Session{
		Env:       env,
		Interface: iface,
		Gateway:   gateway,
		Lan:       lan,
		Events:    session.NewEventPool(false, false),
		Firewall:  fw,
	}
}

func TestHttpsProxyRedirectIface(t *testing.T) {
	fw := &mockFirewall{}
	sess := newTestSession(t, fw)
	mod := NewHttpsProxy(sess)

	// Keep the CA paths relative so path expansion does not hit a literal
	// tilde in a Windows 8.3 temp profile path (e.g. RUNNER~1).
	caDir, err := os.MkdirTemp(".", "https-proxy-ca-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(caDir) })
	certPath := filepath.Join(caDir, "ca.pem")
	keyPath := filepath.Join(caDir, "ca.key")
	if _, err := btls.GenerateAndLoad(btls.CertConfig{Bits: 2048}, certPath, keyPath, true); err != nil {
		t.Fatal(err)
	}

	sess.Env.Set("https.proxy.certificate", certPath)
	sess.Env.Set("https.proxy.key", keyPath)
	sess.Env.Set("https.proxy.address", "127.0.0.1")
	sess.Env.Set("https.proxy.iface", "bcap-tap")

	if err := mod.Configure(); err != nil {
		t.Fatal(err)
	}
	if len(fw.redirections) != 1 {
		t.Fatalf("expected 1 redirection, got %d", len(fw.redirections))
	}
	redir := fw.redirections[0]
	if redir.Interface != "bcap-tap" || redir.DstAddress != "127.0.0.1" ||
		redir.ExcludeAddress != "127.0.0.1" || redir.SrcPort != 443 || redir.DstPort != 8083 {
		t.Fatalf("unexpected redirection: %+v", redir)
	}
}

func TestHttpsProxyRedirectIfaceMissing(t *testing.T) {
	fw := &mockFirewall{}
	sess := newTestSession(t, fw)
	mod := NewHttpsProxy(sess)

	sess.Env.Set("https.proxy.iface", "bettercap-missing-iface")
	if err := mod.Configure(); err == nil {
		t.Fatal("expected an error for a missing redirect interface")
	}
}
