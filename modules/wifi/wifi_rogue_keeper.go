//go:build linux

package wifi

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
)

// The captive-probe keeper keeps clients attached to a rogue AP that has no
// internet upstream: platform connectivity checks get answered (iOS "Success",
// Android 204, Windows connect test), so auto-join is not poisoned and
// traffic steering (Wi-Fi Assist, network switching) does not kick in.

// probe domains answered with the gateway IP by the keeper's DNS
var keeperLocalHosts = map[string]bool{
	// Apple CNA (hotspot-detect + fallbacks)
	"captive.apple.com":       true,
	"www.apple.com":           true,
	"www.appleiphonecell.com": true,
	"www.itools.info":         true,
	"www.ibook.info":          true,
	"www.airport.us":          true,
	"www.thinkdifferent.us":   true,
	"apple.com":               true,
	// Android / NetworkStack
	"connectivitycheck.gstatic.com": true,
	"www.google.com":                true,
	"play.googleapis.com":           true,
	"clients3.google.com":           true,
	// Windows NCSI
	"www.msftconnecttest.com": true,
	"msftconnecttest.com":     true,
}

// dns.msftncsi.com must resolve to this fixed address for the Windows check
var keeperNCSIAddr = net.ParseIP("131.107.255.255").To4()

type rogueKeeper struct {
	gw      net.IP
	dns     *net.UDPConn
	httpLn  net.Listener
	httpSrv *http.Server

	wg sync.WaitGroup
}

func startRogueKeeper(gw net.IP) (*rogueKeeper, error) {
	k := &rogueKeeper{gw: gw}

	dns, err := net.ListenUDP("udp", &net.UDPAddr{IP: gw, Port: 53})
	if err != nil {
		return nil, fmt.Errorf("could not bind the keeper DNS on %s:53: %v", gw, err)
	}
	k.dns = dns

	mux := http.NewServeMux()
	mux.HandleFunc("/", k.serveHTTP)
	k.httpSrv = &http.Server{Handler: mux}
	ln, err := net.Listen("tcp", net.JoinHostPort(gw.String(), "80"))
	if err != nil {
		dns.Close()
		return nil, fmt.Errorf("could not bind the keeper HTTP on %s:80: %v", gw, err)
	}
	k.httpLn = ln

	k.wg.Add(2)
	go k.dnsLoop()
	go func() {
		defer k.wg.Done()
		k.httpSrv.Serve(ln)
	}()
	return k, nil
}

func (k *rogueKeeper) Close() error {
	k.httpSrv.Close()
	k.httpLn.Close()
	k.dns.Close()
	k.wg.Wait()
	return nil
}

func (k *rogueKeeper) serveHTTP(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(strings.Split(r.Host, ":")[0])
	path := r.URL.Path

	switch {
	case path == "/generate_204" || path == "/gen_204":
		// Android / ChromeOS connectivity check
		w.WriteHeader(http.StatusNoContent)
	case host == "captive.apple.com" || path == "/hotspot-detect.html" || path == "/library/test/success.html":
		// Apple CNA expects the Success body
		w.Write([]byte("<HTML><HEAD><TITLE>Success</TITLE></HEAD><BODY>Success</BODY></HTML>"))
	case (host == "www.msftconnecttest.com" || host == "msftconnecttest.com") && path == "/connecttest.txt":
		w.Write([]byte("Microsoft Connect Test"))
	case host == "www.msftncsi.com" && path == "/ncsi.txt":
		w.Write([]byte("Microsoft NCSI"))
	case keeperLocalHosts[host]:
		// an expected probe host on an unexpected path: still a success
		w.Write([]byte("<HTML><HEAD><TITLE>Success</TITLE></HEAD><BODY>Success</BODY></HTML>"))
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (k *rogueKeeper) dnsLoop() {
	defer k.wg.Done()
	buf := make([]byte, 512)
	for {
		n, client, err := k.dns.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if reply := k.answerDNS(buf[:n]); reply != nil {
			k.dns.WriteToUDP(reply, client)
		}
	}
}

// answerDNS builds a minimal DNS response: probe domains resolve to the
// gateway (or the fixed NCSI address), anything else gets NXDOMAIN so clients
// fail fast instead of retrying.
func (k *rogueKeeper) answerDNS(query []byte) []byte {
	if len(query) < 12 {
		return nil
	}
	qdCount := binary.BigEndian.Uint16(query[4:6])
	if qdCount == 0 || query[2]&0x78 != 0 { // standard queries only
		return nil
	}

	// parse the first question (name labels, no compression in queries)
	name, off := dnsName(query, 12)
	if name == "" || off+4 > len(query) {
		return nil
	}
	qType := binary.BigEndian.Uint16(query[off : off+2])
	question := query[12 : off+4]

	var answer net.IP
	if qType == 1 { // A
		if name == "dns.msftncsi.com" {
			answer = keeperNCSIAddr
		} else if keeperLocalHosts[name] {
			answer = k.gw
		}
	}

	out := make([]byte, 0, 512)
	out = append(out, query[0], query[1])
	flags := uint16(0x8180) // standard response, recursion available, no error
	if qType == 1 && answer == nil {
		flags |= 0x0003 // NXDOMAIN
	}
	var hdr [10]byte
	binary.BigEndian.PutUint16(hdr[0:2], flags)
	binary.BigEndian.PutUint16(hdr[2:4], 1) // qd
	if answer != nil {
		binary.BigEndian.PutUint16(hdr[4:6], 1) // an
	}
	out = append(out, hdr[:]...)
	out = append(out, question...)
	if answer != nil {
		out = append(out, 0xc0, 0x0c) // name: pointer to the question
		var ans [10]byte
		binary.BigEndian.PutUint16(ans[0:2], 1)  // type A
		binary.BigEndian.PutUint16(ans[2:4], 1)  // class IN
		binary.BigEndian.PutUint32(ans[4:8], 60) // ttl
		binary.BigEndian.PutUint16(ans[8:10], 4) // rdlength
		out = append(out, ans[:]...)
		out = append(out, answer.To4()...)
	}
	return out
}

// dnsName decodes a (possibly dot-separated) host name from a DNS message at
// the given offset, returning it lowercased and the offset just past it.
func dnsName(msg []byte, off int) (string, int) {
	parts := []string{}
	for off < len(msg) {
		l := int(msg[off])
		off++
		if l == 0 {
			return strings.Join(parts, "."), off
		}
		if l&0xc0 != 0 || off+l > len(msg) {
			// no compression expected in queries; bail out
			return "", off
		}
		parts = append(parts, strings.ToLower(string(msg[off:off+l])))
		off += l
	}
	return "", off
}
