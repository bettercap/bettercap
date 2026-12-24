package http_proxy

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/session"

	"github.com/elazarl/goproxy"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcapgo"
)

const proxyPcapMSS = 1400

type pcapTCPFlags struct {
	syn bool
	ack bool
	psh bool
	fin bool
	rst bool
}

// ProxyPCAP writes a synthetic Ethernet/IPv4/TCP capture of the HTTP traffic
// handled by the proxy after TLS termination. The wire capture only contains
// the encrypted client<->proxy and proxy<->origin legs, so decrypted traffic
// has to be recorded at the HTTP layer.
type ProxyPCAP struct {
	mu         sync.Mutex
	file       *os.File
	writer     *pcapgo.Writer
	closed     bool
	err        error
	sess       *session.Session
	hostIPs    map[string]net.IP
	nextHostIP uint32
	nextFlowID uint32
}

func NewProxyPCAP(path string, sess *session.Session) (*ProxyPCAP, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}

	writer := pcapgo.NewWriter(file)
	if err := writer.WriteFileHeader(65535, layers.LinkTypeEthernet); err != nil {
		file.Close()
		return nil, err
	}

	return &ProxyPCAP{
		file:       file,
		writer:     writer,
		sess:       sess,
		hostIPs:    make(map[string]net.IP),
		nextHostIP: 1,
	}, nil
}

func (p *ProxyPCAP) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return
	}
	p.closed = true
	if p.file != nil {
		_ = p.file.Close()
		p.file = nil
	}
	p.writer = nil
}

func (p *ProxyPCAP) recordErrorLocked(err error) {
	if err != nil && p.err == nil {
		p.err = err
	}
}

func (p *ProxyPCAP) recordError(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recordErrorLocked(err)
}

func (p *ProxyPCAP) writePacket(data []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed || p.writer == nil {
		return
	}

	ci := gopacket.CaptureInfo{
		Timestamp:     time.Now(),
		CaptureLength: len(data),
		Length:        len(data),
	}
	if err := p.writer.WritePacket(ci, data); err != nil {
		p.recordErrorLocked(err)
	}
}

func syntheticMAC(ip net.IP) net.HardwareAddr {
	if v4 := ip.To4(); v4 != nil {
		return net.HardwareAddr{0x02, 0x00, v4[0], v4[1], v4[2], v4[3]}
	}
	if v6 := ip.To16(); v6 != nil {
		return net.HardwareAddr{0x02, 0x00, v6[12], v6[13], v6[14], v6[15]}
	}
	return net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x01}
}

func (p *ProxyPCAP) hostIP(host string) net.IP {
	if ip := net.ParseIP(host); ip != nil && ip.To4() != nil {
		return ip.To4()
	}

	if ip, found := p.hostIPs[host]; found {
		return ip
	}

	idx := p.nextHostIP
	p.nextHostIP++
	ip := net.IPv4(198, 18, byte(idx>>8), byte(idx&0xff)).To4()
	p.hostIPs[host] = ip
	return ip
}

func parseHostPort(target string, defaultPort uint16) (string, uint16) {
	if target == "" {
		return "unknown", defaultPort
	}

	if host, portStr, err := net.SplitHostPort(target); err == nil {
		port := defaultPort
		if parsed, err := strconv.ParseUint(portStr, 10, 16); err == nil && parsed > 0 {
			port = uint16(parsed)
		}
		return host, port
	}

	host := target
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	}
	return host, defaultPort
}

func requestHostPort(req *http.Request, isTLS bool) (string, uint16) {
	defaultPort := uint16(80)
	if isTLS {
		defaultPort = 443
	}

	target := req.Host
	if req.URL != nil && req.URL.Host != "" {
		target = req.URL.Host
	}
	if req.URL != nil {
		switch strings.ToLower(req.URL.Scheme) {
		case "https":
			defaultPort = 443
		case "http":
			defaultPort = 80
		}
	}

	return parseHostPort(target, defaultPort)
}

func (p *ProxyPCAP) newFlow(req *http.Request, isTLS bool) *pcapFlow {
	if req == nil {
		return nil
	}

	clientHost, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		clientHost = req.RemoteAddr
	}
	clientIP := net.ParseIP(clientHost)
	if clientIP == nil || clientIP.To4() == nil {
		return nil
	}
	clientIP = clientIP.To4()

	serverHost, serverPort := requestHostPort(req, isTLS)
	if serverPort == 0 {
		return nil
	}

	clientMAC := syntheticMAC(clientIP)
	if p.sess != nil && p.sess.Lan != nil {
		if endpoint := p.sess.Lan.GetByIp(clientIP.String()); endpoint != nil && len(endpoint.HW) > 0 {
			clientMAC = endpoint.HW
		}
	}

	p.mu.Lock()
	serverIP := p.hostIP(serverHost)
	p.nextFlowID++
	id := p.nextFlowID
	// Keep every synthetic conversation on a distinct 4-tuple so tools can
	// follow each request/response pair without mixing keep-alive streams.
	clientPort := uint16(40000 + (id % 20000))
	p.mu.Unlock()

	flow := &pcapFlow{
		pcap:       p,
		clientIP:   clientIP,
		serverIP:   serverIP,
		clientMAC:  clientMAC,
		serverMAC:  syntheticMAC(serverIP),
		clientPort: clientPort,
		serverPort: serverPort,
	}

	clientISN := uint32(0x10000000) + id*1000
	serverISN := uint32(0x20000000) + id*1000
	flow.clientSeq = clientISN
	flow.serverSeq = serverISN

	// SYN, SYN-ACK, ACK
	flow.writeRaw(true, clientISN, 0, pcapTCPFlags{syn: true}, nil)
	flow.writeRaw(false, serverISN, clientISN+1, pcapTCPFlags{syn: true, ack: true}, nil)
	flow.writeRaw(true, clientISN+1, serverISN+1, pcapTCPFlags{ack: true}, nil)
	flow.clientSeq = clientISN + 1
	flow.serverSeq = serverISN + 1

	return flow
}

type pcapFlow struct {
	mu         sync.Mutex
	pcap       *ProxyPCAP
	clientIP   net.IP
	serverIP   net.IP
	clientMAC  net.HardwareAddr
	serverMAC  net.HardwareAddr
	clientPort uint16
	serverPort uint16
	clientSeq  uint32
	serverSeq  uint32
	closed     bool
}

func (f *pcapFlow) writeRaw(fromClient bool, seq, ack uint32, flags pcapTCPFlags, payload []byte) {
	srcIP, dstIP := f.clientIP, f.serverIP
	srcMAC, dstMAC := f.clientMAC, f.serverMAC
	srcPort, dstPort := f.clientPort, f.serverPort
	if !fromClient {
		srcIP, dstIP = dstIP, srcIP
		srcMAC, dstMAC = dstMAC, srcMAC
		srcPort, dstPort = dstPort, srcPort
	}

	eth := &layers.Ethernet{
		SrcMAC:       srcMAC,
		DstMAC:       dstMAC,
		EthernetType: layers.EthernetTypeIPv4,
	}
	ip := &layers.IPv4{
		Version:  4,
		IHL:      5,
		TTL:      64,
		Flags:    layers.IPv4DontFragment,
		Protocol: layers.IPProtocolTCP,
		SrcIP:    srcIP,
		DstIP:    dstIP,
	}
	tcp := &layers.TCP{
		SrcPort: layers.TCPPort(srcPort),
		DstPort: layers.TCPPort(dstPort),
		Seq:     seq,
		Ack:     ack,
		SYN:     flags.syn,
		ACK:     flags.ack,
		PSH:     flags.psh,
		FIN:     flags.fin,
		RST:     flags.rst,
		Window:  65535,
	}
	tcp.SetNetworkLayerForChecksum(ip)

	buf := gopacket.NewSerializeBuffer()
	stack := []gopacket.SerializableLayer{eth, ip, tcp}
	if len(payload) > 0 {
		stack = append(stack, gopacket.Payload(payload))
	}
	if err := gopacket.SerializeLayers(buf, gopacket.SerializeOptions{
		FixLengths:       true,
		ComputeChecksums: true,
	}, stack...); err != nil {
		f.pcap.recordError(err)
		return
	}

	f.pcap.writePacket(buf.Bytes())
}

func (f *pcapFlow) writePacketLocked(fromClient bool, seq, ack uint32, flags pcapTCPFlags, payload []byte) {
	f.writeRaw(fromClient, seq, ack, flags, payload)
}

func (f *pcapFlow) writeData(fromClient bool, data []byte) {
	if len(data) == 0 {
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return
	}

	for len(data) > 0 {
		n := len(data)
		if n > proxyPcapMSS {
			n = proxyPcapMSS
		}
		chunk := data[:n]
		if fromClient {
			f.writePacketLocked(true, f.clientSeq, f.serverSeq, pcapTCPFlags{ack: true, psh: true}, chunk)
			f.clientSeq += uint32(n)
			// Receiver acknowledgement.
			f.writePacketLocked(false, f.serverSeq, f.clientSeq, pcapTCPFlags{ack: true}, nil)
		} else {
			f.writePacketLocked(false, f.serverSeq, f.clientSeq, pcapTCPFlags{ack: true, psh: true}, chunk)
			f.serverSeq += uint32(n)
			f.writePacketLocked(true, f.clientSeq, f.serverSeq, pcapTCPFlags{ack: true}, nil)
		}
		data = data[n:]
	}
}

func (f *pcapFlow) writeClientChunk(data []byte) {
	if len(data) == 0 {
		return
	}
	frame := make([]byte, 0, len(data)+16)
	frame = append(frame, strconv.FormatInt(int64(len(data)), 16)...)
	frame = append(frame, '\r', '\n')
	frame = append(frame, data...)
	frame = append(frame, '\r', '\n')
	f.writeData(true, frame)
}

func (f *pcapFlow) writeServerChunk(data []byte) {
	if len(data) == 0 {
		return
	}
	frame := make([]byte, 0, len(data)+16)
	frame = append(frame, strconv.FormatInt(int64(len(data)), 16)...)
	frame = append(frame, '\r', '\n')
	frame = append(frame, data...)
	frame = append(frame, '\r', '\n')
	f.writeData(false, frame)
}

func (f *pcapFlow) finish() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return
	}

	// Server close, client ACK, client close, server ACK.
	f.writePacketLocked(false, f.serverSeq, f.clientSeq, pcapTCPFlags{fin: true, ack: true}, nil)
	f.serverSeq++
	f.writePacketLocked(true, f.clientSeq, f.serverSeq, pcapTCPFlags{ack: true}, nil)
	f.writePacketLocked(true, f.clientSeq, f.serverSeq, pcapTCPFlags{fin: true, ack: true}, nil)
	f.clientSeq++
	f.writePacketLocked(false, f.serverSeq, f.clientSeq, pcapTCPFlags{ack: true}, nil)
	f.closed = true
}

func responseBodyAllowed(req *http.Request, res *http.Response) bool {
	if res == nil {
		return false
	}
	if req != nil && req.Method == http.MethodHead {
		return false
	}
	if res.Request != nil && res.Request.Method == http.MethodHead {
		return false
	}
	if res.StatusCode >= 100 && res.StatusCode < 200 {
		return false
	}
	if res.StatusCode == http.StatusNoContent || res.StatusCode == http.StatusNotModified {
		return false
	}
	return true
}

func writePcapRequestHead(flow *pcapFlow, req *http.Request, bodyChunked bool, bodyLength int64, includeBody bool) {
	headers := req.Header.Clone()
	headers.Del("Content-Length")
	headers.Del("Transfer-Encoding")
	headers.Del("Connection")
	headers.Del("Proxy-Connection")
	headers.Set("Connection", "close")

	if includeBody {
		if bodyChunked {
			headers.Set("Transfer-Encoding", "chunked")
		} else if bodyLength > 0 {
			headers.Set("Content-Length", strconv.FormatInt(bodyLength, 10))
		}
	}

	uri := req.RequestURI
	if req.URL != nil {
		if requestURI := req.URL.RequestURI(); requestURI != "" {
			uri = requestURI
		}
	}
	if uri == "" {
		uri = "/"
	}

	var raw bytes.Buffer
	fmt.Fprintf(&raw, "%s %s HTTP/1.1\r\n", req.Method, uri)
	if req.Host != "" && headers.Get("Host") == "" {
		fmt.Fprintf(&raw, "Host: %s\r\n", req.Host)
	}
	_ = headers.Write(&raw)
	raw.WriteString("\r\n")
	flow.writeData(true, raw.Bytes())
}

func writePcapResponseHead(flow *pcapFlow, res *http.Response, bodyAllowed bool) {
	headers := res.Header.Clone()
	headers.Del("Connection")
	headers.Set("Connection", "close")

	if bodyAllowed {
		headers.Del("Content-Length")
		headers.Del("Transfer-Encoding")
		headers.Set("Transfer-Encoding", "chunked")
	} else {
		headers.Del("Transfer-Encoding")
	}

	status := res.Status
	if status == "" {
		status = fmt.Sprintf("%d %s", res.StatusCode, http.StatusText(res.StatusCode))
		status = strings.TrimSpace(status)
	}

	var raw bytes.Buffer
	fmt.Fprintf(&raw, "HTTP/1.1 %s\r\n", status)
	_ = headers.Write(&raw)
	raw.WriteString("\r\n")
	flow.writeData(false, raw.Bytes())
}

type pcapRequestBody struct {
	rc      io.ReadCloser
	flow    *pcapFlow
	chunked bool
	done    bool
}

func (b *pcapRequestBody) Read(p []byte) (int, error) {
	n, err := b.rc.Read(p)
	if n > 0 {
		if b.chunked {
			b.flow.writeClientChunk(p[:n])
		} else {
			b.flow.writeData(true, p[:n])
		}
	}
	if err == io.EOF && b.chunked && !b.done {
		b.flow.writeData(true, []byte("0\r\n\r\n"))
		b.done = true
	}
	return n, err
}

func (b *pcapRequestBody) Close() error {
	if b.chunked && !b.done {
		b.flow.writeData(true, []byte("0\r\n\r\n"))
		b.done = true
	}
	return b.rc.Close()
}

type pcapResponseBody struct {
	rc      io.ReadCloser
	flow    *pcapFlow
	chunked bool
	done    bool
}

func (b *pcapResponseBody) Read(p []byte) (int, error) {
	n, err := b.rc.Read(p)
	if n > 0 {
		if b.chunked {
			b.flow.writeServerChunk(p[:n])
		} else {
			b.flow.writeData(false, p[:n])
		}
	}
	if err == io.EOF && !b.done {
		if b.chunked {
			b.flow.writeData(false, []byte("0\r\n\r\n"))
		}
		b.done = true
		b.flow.finish()
	}
	return n, err
}

func (b *pcapResponseBody) Close() error {
	err := b.rc.Close()
	if !b.done {
		b.done = true
		b.flow.finish()
	}
	return err
}

func (p *HTTPProxy) onRequestCapture(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
	pcap := p.pcapWriter.Load()
	if pcap == nil {
		return req, nil
	}

	flow := pcap.newFlow(req, p.isTLS)
	if flow == nil {
		return req, nil
	}
	ctx.UserData = flow

	hasBody := req.Body != nil && req.Body != http.NoBody
	chunked := false
	if hasBody {
		if req.ContentLength > 0 {
			chunked = false
		} else {
			chunked = true
		}
	}

	writePcapRequestHead(flow, req, chunked, req.ContentLength, hasBody)

	if hasBody {
		req.Body = &pcapRequestBody{
			rc:      req.Body,
			flow:    flow,
			chunked: chunked,
		}
	}

	if req.Context() != nil {
		context.AfterFunc(req.Context(), flow.finish)
	}

	return req, nil
}

func (p *HTTPProxy) onResponseCapture(res *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
	pcap := p.pcapWriter.Load()
	if pcap == nil || res == nil {
		return res
	}

	var flow *pcapFlow
	if existing, ok := ctx.UserData.(*pcapFlow); ok {
		flow = existing
	}

	req := res.Request
	if req == nil {
		req = ctx.Req
	}

	if flow == nil {
		// The request handler was skipped (for example a fake response
		// produced by a proxy script), so create the flow now.
		flow = pcap.newFlow(req, p.isTLS)
		if flow == nil {
			return res
		}
		ctx.UserData = flow
		writePcapRequestHead(flow, req, false, 0, false)
		if req != nil && req.Context() != nil {
			context.AfterFunc(req.Context(), flow.finish)
		}
	}

	bodyAllowed := responseBodyAllowed(req, res)
	writePcapResponseHead(flow, res, bodyAllowed)

	if !bodyAllowed || res.Body == nil || res.Body == http.NoBody {
		if bodyAllowed {
			flow.writeData(false, []byte("0\r\n\r\n"))
		}
		flow.finish()
		return res
	}

	res.Body = &pcapResponseBody{
		rc:      res.Body,
		flow:    flow,
		chunked: true,
	}
	return res
}
