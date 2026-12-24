package http_proxy

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcapgo"
)

func TestProxyPCAPCapturesDecryptedBinaryHTTP(t *testing.T) {
	payload := make([]byte, 8192)
	for i := range payload {
		payload[i] = byte(i)
	}

	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/binary" {
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}))
	defer origin.Close()

	pcapPath := t.TempDir() + "/decrypted.pcap"
	sess, _ := createMockSession()
	p := NewHTTPProxy(sess, "test")
	p.PcapOutput = pcapPath
	ca := newTestCA(t, "pcap test CA")
	if err := p.ConfigureTLS("127.0.0.1", 0, 0, false, "", ca, "", false, 2048); err != nil {
		t.Fatal(err)
	}
	defer p.closePCAP()

	p.Proxy.Tr = origin.Client().Transport.(*http.Transport).Clone()
	defer p.Proxy.Tr.CloseIdleConnections()

	listener := httptest.NewServer(p.Proxy)
	defer listener.Close()
	proxyURL, err := url.Parse(listener.URL)
	if err != nil {
		t.Fatal(err)
	}

	roots := x509.NewCertPool()
	roots.AddCert(ca.Leaf)
	tr := &http.Transport{
		Proxy:           http.ProxyURL(proxyURL),
		TLSClientConfig: &tls.Config{RootCAs: roots},
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}

	req, err := http.NewRequest(http.MethodPost, origin.URL+"/binary", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	gotBody, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !bytes.Equal(gotBody, payload) {
		t.Fatalf("unexpected proxied response: status=%s body=%d bytes", resp.Status, len(gotBody))
	}

	p.closePCAP()

	file, err := os.Open(pcapPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := pcapgo.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	if reader.LinkType() != layers.LinkTypeEthernet {
		t.Fatalf("unexpected link type: %v", reader.LinkType())
	}

	var clientPort, serverPort uint16 = 0, uint16(origin.Listener.Addr().(*net.TCPAddr).Port)
	var clientStream, serverStream []byte
	var sawSYN, sawSYNACK bool
	for {
		data, ci, err := reader.ReadPacketData()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if ci.CaptureLength != len(data) {
			t.Fatalf("capture length mismatch: %d != %d", ci.CaptureLength, len(data))
		}

		pkt := gopacket.NewPacket(data, layers.LayerTypeEthernet, gopacket.Default)
		if errLayer := pkt.ErrorLayer(); errLayer != nil {
			t.Fatalf("invalid packet: %v", errLayer.Error())
		}
		tcpLayer := pkt.Layer(layers.LayerTypeTCP)
		if tcpLayer == nil {
			t.Fatalf("packet without TCP layer")
		}
		tcp := tcpLayer.(*layers.TCP)
		if tcp.SYN && !tcp.ACK {
			sawSYN = true
			clientPort = uint16(tcp.SrcPort)
		}
		if tcp.SYN && tcp.ACK {
			sawSYNACK = true
		}
		app := pkt.ApplicationLayer()
		if app == nil || len(app.Payload()) == 0 {
			continue
		}
		if uint16(tcp.SrcPort) == clientPort && uint16(tcp.DstPort) == serverPort {
			clientStream = append(clientStream, app.Payload()...)
		} else if uint16(tcp.SrcPort) == serverPort && uint16(tcp.DstPort) == clientPort {
			serverStream = append(serverStream, app.Payload()...)
		}
	}

	if !sawSYN || !sawSYNACK {
		t.Fatalf("missing TCP handshake: SYN=%t SYN-ACK=%t", sawSYN, sawSYNACK)
	}

	reqHeadEnd := bytes.Index(clientStream, []byte("\r\n\r\n"))
	if reqHeadEnd < 0 {
		t.Fatalf("incomplete captured request: %q", clientStream)
	}
	reqHead := string(clientStream[:reqHeadEnd])
	if !strings.HasPrefix(reqHead, "POST /binary HTTP/1.1\r\n") {
		t.Fatalf("unexpected request line: %q", reqHead)
	}
	if !strings.Contains(reqHead, "Content-Length: 8192") {
		t.Fatalf("missing request content length: %q", reqHead)
	}
	reqBody := clientStream[reqHeadEnd+4:]
	if !bytes.Equal(reqBody, payload) {
		t.Fatalf("captured request body differs from original (%d bytes)", len(reqBody))
	}

	respHeadEnd := bytes.Index(serverStream, []byte("\r\n\r\n"))
	if respHeadEnd < 0 {
		t.Fatalf("incomplete captured response: %q", serverStream)
	}
	respHead := string(serverStream[:respHeadEnd])
	if !strings.HasPrefix(respHead, "HTTP/1.1 200 OK\r\n") {
		t.Fatalf("unexpected response status: %q", respHead)
	}
	if !strings.Contains(respHead, "Transfer-Encoding: chunked") {
		t.Fatalf("captured response is not framed: %q", respHead)
	}
	decoded, err := io.ReadAll(httputil.NewChunkedReader(bytes.NewReader(serverStream[respHeadEnd+4:])))
	if err != nil {
		t.Fatalf("could not decode captured chunked response: %v", err)
	}
	if !bytes.Equal(decoded, payload) {
		t.Fatalf("captured response body differs from original (%d bytes)", len(decoded))
	}
}

func TestProxyPCAPUsesStableSyntheticHostIPs(t *testing.T) {
	sess, _ := createMockSession()
	p, err := NewProxyPCAP(t.TempDir()+"/test.pcap", sess)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	p.mu.Lock()
	first := p.hostIP("example.com")
	p.mu.Unlock()
	p.mu.Lock()
	second := p.hostIP("example.com")
	p.mu.Unlock()
	if !first.Equal(second) {
		t.Fatalf("host IP changed: %s != %s", first, second)
	}
	if !first.IsGlobalUnicast() {
		t.Fatalf("unexpected synthetic host IP: %s", first)
	}
}
