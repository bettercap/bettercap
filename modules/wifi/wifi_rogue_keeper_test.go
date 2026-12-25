//go:build linux

package wifi

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func keeperQuery(t *testing.T, name string, qType uint16) []byte {
	t.Helper()
	q := []byte{0x12, 0x34, 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, part := range strings.Split(name, ".") {
		q = append(q, byte(len(part)))
		q = append(q, part...)
	}
	q = append(q, 0)
	var tail [4]byte
	binary.BigEndian.PutUint16(tail[0:2], qType)
	binary.BigEndian.PutUint16(tail[2:4], 1)
	return append(q, tail[:]...)
}

func TestKeeperPortalHTTP(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>PORTAL</h1>"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "style.css"), []byte("body{}"), 0644); err != nil {
		t.Fatal(err)
	}

	k := &rogueKeeper{portalDir: dir, static: http.FileServer(http.Dir(dir))}

	// platform probes must get the portal page
	for _, target := range []string{
		"http://captive.apple.com/hotspot-detect.html",
		"http://connectivitycheck.gstatic.com/generate_204",
		"http://www.msftconnecttest.com/connecttest.txt",
		"http://www.apple.com/",
	} {
		rec := httptest.NewRecorder()
		k.serveHTTP(rec, httptest.NewRequest("GET", target, nil))
		if rec.Body.String() != "<h1>PORTAL</h1>" {
			t.Fatalf("probe %s did not get the portal page: %q", target, rec.Body.String())
		}
	}

	// static assets are served, including relative assets from a probe host
	for _, host := range []string{"whatever.local", "www.google.com", "developer.google.cn"} {
		rec := httptest.NewRecorder()
		k.serveHTTP(rec, httptest.NewRequest("GET", "http://"+host+"/style.css", nil))
		if rec.Body.String() != "body{}" {
			t.Fatalf("static asset on %s not served: %q", host, rec.Body.String())
		}
	}
}

func TestKeeperPortalUntilLoginThenSuccess(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>PORTAL</h1>"), 0644); err != nil {
		t.Fatal(err)
	}

	var logged string
	k := &rogueKeeper{
		portalDir: dir,
		forward:   true,
		static:    http.FileServer(http.Dir(dir)),
		authed:    make(map[string]time.Time),
		logf: func(format string, args ...any) {
			logged = fmt.Sprintf(format, args...)
		},
	}

	probes := []string{
		"http://developer.google.cn/generate_204",
		"http://connectivitycheck.android.com/generate_204",
		"http://captive.v2ex.co/generate_204",
		"http://www.google.com/generate_204",
		"http://play.googleapis.com/generate_204",
		"http://www.googleapis.cn/generate_204",
		"http://cp.cloudflare.com/generate_204",
		"http://www.v2ex.com/generate_204",
		"http://detectportal.firefox.com/success.txt",
		"http://captive.apple.com/hotspot-detect.html",
	}
	// Android fires its probes in parallel: every probe in the batch (and the
	// CaptivePortalLogin WebView request) must get the portal page, not a mix.
	for _, target := range probes {
		req := httptest.NewRequest("GET", target, nil)
		req.RemoteAddr = "10.0.0.42:1234"
		rec := httptest.NewRecorder()
		k.serveHTTP(rec, req)
		if rec.Body.String() != "<h1>PORTAL</h1>" {
			t.Fatalf("probe %s did not get the portal page: %q", target, rec.Body.String())
		}
	}

	// CaptivePortalLogin WebView request from the same client still gets the page.
	wv := httptest.NewRequest("GET", "http://developer.google.cn/generate_204", nil)
	wv.RemoteAddr = "10.0.0.42:1234"
	wv.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 13; AYN Thor Build/TKQ1.231222.001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/109.0.5414.123 Mobile Safari/537.36")
	rec := httptest.NewRecorder()
	k.serveHTTP(rec, wv)
	if rec.Body.String() != "<h1>PORTAL</h1>" {
		t.Fatalf("WebView did not get the portal page before login: %q", rec.Body.String())
	}

	// A telemetry/beacon text/plain POST must not complete the login.
	beacon := httptest.NewRequest("POST", "http://developer.google.cn/r", strings.NewReader("beacon"))
	beacon.RemoteAddr = "10.0.0.42:1234"
	beacon.Header.Set("Content-Type", "text/plain;charset=UTF-8")
	rec = httptest.NewRecorder()
	k.serveHTTP(rec, beacon)
	if logged == "" {
		t.Fatal("portal POST was not logged")
	}
	rec = httptest.NewRecorder()
	recReq := httptest.NewRequest("GET", "http://developer.google.cn/generate_204", nil)
	recReq.RemoteAddr = "10.0.0.42:1234"
	k.serveHTTP(rec, recReq)
	if rec.Body.String() != "<h1>PORTAL</h1>" {
		t.Fatalf("beacon POST should not validate the network, got: %q", rec.Body.String())
	}

	// A real form login POST authenticates the client; later probes validate.
	login := httptest.NewRequest("POST", "http://developer.google.cn/", strings.NewReader("username=u&password=p"))
	login.RemoteAddr = "10.0.0.42:1234"
	login.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	k.serveHTTP(rec, login)
	if logged == "" || !strings.Contains(logged, "username=u&password=p") {
		t.Fatalf("login POST was not logged: %q", logged)
	}

	rec = httptest.NewRecorder()
	recReq = httptest.NewRequest("GET", "http://developer.google.cn/generate_204", nil)
	recReq.RemoteAddr = "10.0.0.42:1234"
	k.serveHTTP(rec, recReq)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("post-login generate_204 should be 204, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	recReq = httptest.NewRequest("GET", "http://captive.apple.com/hotspot-detect.html", nil)
	recReq.RemoteAddr = "10.0.0.42:1234"
	k.serveHTTP(rec, recReq)
	if !strings.Contains(rec.Body.String(), "Success") {
		t.Fatalf("post-login Apple probe should be Success, got: %q", rec.Body.String())
	}

	// a different client still gets the portal page
	req := httptest.NewRequest("GET", "http://captive.apple.com/hotspot-detect.html", nil)
	req.RemoteAddr = "10.0.0.99:1234"
	rec = httptest.NewRecorder()
	k.serveHTTP(rec, req)
	if rec.Body.String() != "<h1>PORTAL</h1>" {
		t.Fatalf("new client did not get the portal page: %q", rec.Body.String())
	}
}

func TestKeeperLegacyHTTPUnchanged(t *testing.T) {
	k := &rogueKeeper{}

	rec := httptest.NewRecorder()
	k.serveHTTP(rec, httptest.NewRequest("GET", "http://connectivitycheck.gstatic.com/generate_204", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("legacy generate_204 should be 204, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	k.serveHTTP(rec, httptest.NewRequest("GET", "http://captive.apple.com/hotspot-detect.html", nil))
	if !strings.Contains(rec.Body.String(), "Success") {
		t.Fatalf("legacy hotspot-detect should be a Success page: %q", rec.Body.String())
	}
}

func TestKeeperPortalDNS(t *testing.T) {
	gw := net.ParseIP("10.0.0.1").To4()

	// portal without upstream: every A query lands on the gateway
	k := &rogueKeeper{gw: gw, portalDir: "/tmp"}
	for _, name := range []string{"captive.apple.com", "whatever.example.com"} {
		reply := k.answerDNS(keeperQuery(t, name, 1))
		if reply == nil {
			t.Fatalf("no DNS reply for %s", name)
		}
		if got := net.IP(reply[len(reply)-4:]); !got.Equal(gw) {
			t.Fatalf("%s resolved to %s, want the gateway %s", name, got, gw)
		}
	}

	// portal with upstream but no resolver: NXDOMAIN for non-probe domains
	k = &rogueKeeper{gw: gw, portalDir: "/tmp", forward: true}
	reply := k.answerDNS(keeperQuery(t, "example.com", 1))
	if reply == nil {
		t.Fatal("no DNS reply")
	}
	if binary.BigEndian.Uint16(reply[2:4])&0x0003 == 0 {
		t.Fatal("expected NXDOMAIN without a resolver")
	}
	// probe domains still point at the gateway
	reply = k.answerDNS(keeperQuery(t, "captive.apple.com", 1))
	if got := net.IP(reply[len(reply)-4:]); !got.Equal(gw) {
		t.Fatalf("probe domain resolved to %s, want the gateway", got)
	}

	// Android NetworkMonitor probes several fallback hosts in parallel; all
	// of them must resolve to the gateway while the portal is active.
	for _, name := range []string{
		"developer.google.cn",
		"connectivitycheck.android.com",
		"captive.v2ex.co",
		"connectivitycheck.gstatic.com",
		"www.googleapis.cn",
		"www.google.com",
		"play.googleapis.com",
		"cp.cloudflare.com",
		"www.v2ex.com",
		"www.google-analytics.com",
		"detectportal.firefox.com",
		"www.msftconnecttest.com",
		"www.msftncsi.com",
	} {
		reply := k.answerDNS(keeperQuery(t, name, 1))
		if reply == nil {
			t.Fatalf("no DNS reply for %s", name)
		}
		if got := net.IP(reply[len(reply)-4:]); !got.Equal(gw) {
			t.Fatalf("%s resolved to %s, want the gateway %s", name, got, gw)
		}
	}
}

func TestKeeperDNSRelay(t *testing.T) {
	// a fake upstream resolver echoing a canned answer
	fake, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	go func() {
		buf := make([]byte, 512)
		for {
			n, client, err := fake.ReadFromUDP(buf)
			if err != nil {
				return
			}
			fake.WriteToUDP(buf[:n], client)
		}
	}()

	gw := net.ParseIP("10.0.0.1").To4()
	k := &rogueKeeper{gw: gw, portalDir: "/tmp", forward: true, resolver: fake.LocalAddr().String()}
	query := keeperQuery(t, "example.com", 1)
	reply := k.answerDNS(query)
	if reply == nil {
		t.Fatal("relay returned nil")
	}
	if string(reply) != string(query) {
		t.Fatal("relay did not return the upstream reply verbatim")
	}
}
