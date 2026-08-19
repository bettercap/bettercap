//go:build linux

package wifi

import (
	"encoding/binary"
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

	// static assets are served
	rec := httptest.NewRecorder()
	k.serveHTTP(rec, httptest.NewRequest("GET", "http://whatever.local/style.css", nil))
	if rec.Body.String() != "body{}" {
		t.Fatalf("static asset not served: %q", rec.Body.String())
	}
}

func TestKeeperPortalOnceThenSuccess(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>PORTAL</h1>"), 0644); err != nil {
		t.Fatal(err)
	}

	// with an upstream, the same client gets the portal on the first probe
	// and a Success afterwards, so the OS validates the network and stays
	k := &rogueKeeper{portalDir: dir, forward: true, static: http.FileServer(http.Dir(dir)), served: make(map[string]time.Time)}

	rec := httptest.NewRecorder()
	k.serveHTTP(rec, httptest.NewRequest("GET", "http://captive.apple.com/hotspot-detect.html", nil))
	if rec.Body.String() != "<h1>PORTAL</h1>" {
		t.Fatalf("first probe did not get the portal page: %q", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	k.serveHTTP(rec, httptest.NewRequest("GET", "http://captive.apple.com/hotspot-detect.html", nil))
	if !strings.Contains(rec.Body.String(), "Success") {
		t.Fatalf("second probe should be a Success page: %q", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	k.serveHTTP(rec, httptest.NewRequest("GET", "http://connectivitycheck.gstatic.com/generate_204", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("second generate_204 should be 204, got %d", rec.Code)
	}

	// a different client still gets the portal on its first probe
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
