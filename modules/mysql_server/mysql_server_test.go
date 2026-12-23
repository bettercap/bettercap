package mysql_server

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/session"
)

func newTestMySQLServer(t *testing.T, infile, outfile string) *MySQLServer {
	t.Helper()
	env, err := session.NewEnvironment("")
	if err != nil {
		t.Fatal(err)
	}
	sess := &session.Session{
		Env:    env,
		Events: session.NewEventPool(false, false),
	}
	mod := NewMySQLServer(sess)
	mod.infile = infile
	mod.outfile = outfile
	return mod
}

func encodeTestPacket(seq byte, payload []byte) []byte {
	pkt := make([]byte, 4+len(payload))
	pkt[0] = byte(len(payload))
	pkt[1] = byte(len(payload) >> 8)
	pkt[2] = byte(len(payload) >> 16)
	pkt[3] = seq
	copy(pkt[4:], payload)
	return pkt
}

func readTestPacket(t *testing.T, r io.Reader) (byte, []byte) {
	t.Helper()
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		t.Fatalf("read packet header: %v", err)
	}
	n := int(hdr[0]) | int(hdr[1])<<8 | int(hdr[2])<<16
	payload := make([]byte, n)
	if n > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			t.Fatalf("read packet payload: %v", err)
		}
	}
	return hdr[3], payload
}

func writeTestPacket(t *testing.T, w io.Writer, seq byte, payload []byte) {
	t.Helper()
	if _, err := w.Write(encodeTestPacket(seq, payload)); err != nil {
		t.Fatalf("write packet: %v", err)
	}
}

// clientToFileRequest performs the MySQL greeting/login/query exchange and
// leaves the client right after reading the server's LOCAL INFILE request.
func clientToFileRequest(t *testing.T, mod *MySQLServer, infile string) (net.Conn, <-chan error) {
	t.Helper()
	client, server := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- mod.handleConnection(server)
	}()

	seq, greeting := readTestPacket(t, client)
	if seq != 0 || len(greeting) < 2 || greeting[0] != 0x0a {
		t.Fatalf("bad greeting seq=%d payload=%x", seq, greeting)
	}

	handshake := make([]byte, 32+len("root")+1)
	binary.LittleEndian.PutUint32(handshake[:4], mysqlClientLocalFile)
	copy(handshake[32:], "root\x00")
	writeTestPacket(t, client, 1, handshake)

	seq, ok := readTestPacket(t, client)
	if seq != 2 || len(ok) == 0 || ok[0] != 0 {
		t.Fatalf("bad login OK seq=%d payload=%x", seq, ok)
	}

	writeTestPacket(t, client, 0, []byte{0x03, 'S', 'E', 'L', 'E', 'C', 'T', ' ', '1'})

	seq, req := readTestPacket(t, client)
	if seq != 1 || len(req) == 0 || req[0] != 0xfb || string(req[1:]) != infile {
		t.Fatalf("bad LOCAL INFILE request seq=%d payload=%x", seq, req)
	}
	return client, done
}

func waitServer(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(2 * time.Second):
		t.Fatal("server handler did not finish")
		return nil
	}
}

func TestHandleConnectionReadsSmallFile(t *testing.T) {
	outfile := filepath.Join(t.TempDir(), "read.bin")
	mod := newTestMySQLServer(t, "/tmp/small-secret", outfile)
	client, done := clientToFileRequest(t, mod, mod.infile)

	// A small file used to be rejected by the old size heuristic. Send the
	// data packet and terminating empty packet coalesced in one TCP write.
	payload := []byte("abc")
	packets := append(encodeTestPacket(2, payload), encodeTestPacket(3, nil)...)
	if _, err := client.Write(packets); err != nil {
		t.Fatal(err)
	}
	seq, ok := readTestPacket(t, client)
	if seq != 4 || len(ok) == 0 || ok[0] != 0 {
		t.Fatalf("bad final OK seq=%d payload=%x", seq, ok)
	}
	if err := waitServer(t, done); err != nil {
		t.Fatal(err)
	}
	client.Close()

	got, err := os.ReadFile(outfile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("saved %q want %q", got, payload)
	}
}

func TestHandleConnectionReadsMultiPacketFile(t *testing.T) {
	content := bytes.Repeat([]byte("0123456789abcdef"), 2000) // 32 KiB
	outfile := filepath.Join(t.TempDir(), "multi.bin")
	mod := newTestMySQLServer(t, "/tmp/big-secret", outfile)
	client, done := clientToFileRequest(t, mod, mod.infile)

	var wire []byte
	seq := byte(2)
	for off := 0; off < len(content); off += 15000 {
		end := min(off+15000, len(content))
		wire = append(wire, encodeTestPacket(seq, content[off:end])...)
		seq++
	}
	wire = append(wire, encodeTestPacket(seq, nil)...)
	if _, err := client.Write(wire); err != nil {
		t.Fatal(err)
	}
	gotSeq, ok := readTestPacket(t, client)
	if gotSeq != seq+1 || len(ok) == 0 || ok[0] != 0 {
		t.Fatalf("bad final OK seq=%d want %d payload=%x", gotSeq, seq+1, ok)
	}
	if err := waitServer(t, done); err != nil {
		t.Fatal(err)
	}
	client.Close()

	got, err := os.ReadFile(outfile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("multi-packet file mismatch: got %d bytes want %d", len(got), len(content))
	}
}

func TestHandleConnectionFragmentedHandshake(t *testing.T) {
	outfile := filepath.Join(t.TempDir(), "frag.bin")
	mod := newTestMySQLServer(t, "/tmp/frag-secret", outfile)
	client, server := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- mod.handleConnection(server) }()

	seq, greeting := readTestPacket(t, client)
	if seq != 0 || len(greeting) < 2 || greeting[0] != 0x0a {
		t.Fatalf("bad greeting seq=%d payload=%x", seq, greeting)
	}

	handshake := make([]byte, 32+len("root")+1)
	binary.LittleEndian.PutUint32(handshake[:4], mysqlClientLocalFile)
	copy(handshake[32:], "root\x00")
	packet := encodeTestPacket(1, handshake)
	for _, b := range packet {
		if _, err := client.Write([]byte{b}); err != nil {
			t.Fatal(err)
		}
	}
	if seq, ok := readTestPacket(t, client); seq != 2 || len(ok) == 0 || ok[0] != 0 {
		t.Fatalf("bad login OK seq=%d payload=%x", seq, ok)
	}
	writeTestPacket(t, client, 0, []byte{0x03, 'S', 'E', 'L', 'E', 'C', 'T', ' ', '1'})
	if seq, req := readTestPacket(t, client); seq != 1 || len(req) == 0 || req[0] != 0xfb {
		t.Fatalf("bad request seq=%d payload=%x", seq, req)
	}
	writeTestPacket(t, client, 2, []byte("fragmented"))
	writeTestPacket(t, client, 3, nil)
	if seq, ok := readTestPacket(t, client); seq != 4 || len(ok) == 0 || ok[0] != 0 {
		t.Fatalf("bad final OK seq=%d payload=%x", seq, ok)
	}
	if err := waitServer(t, done); err != nil {
		t.Fatal(err)
	}
	client.Close()
	if got, err := os.ReadFile(outfile); err != nil || string(got) != "fragmented" {
		t.Fatalf("saved=%q err=%v", got, err)
	}
}

func TestHandleConnectionRefusedLocalInfile(t *testing.T) {
	outfile := filepath.Join(t.TempDir(), "should-not-exist")
	mod := newTestMySQLServer(t, "/etc/hosts", outfile)
	client, done := clientToFileRequest(t, mod, mod.infile)

	// MariaDB with --local-infile=0 responds with a zero-length packet.
	writeTestPacket(t, client, 2, nil)
	err := waitServer(t, done)
	client.Close()
	if err == nil {
		t.Fatal("accepted empty LOCAL INFILE response")
	}
	if !strings.Contains(err.Error(), "LOCAL INFILE") || !strings.Contains(err.Error(), "--local-infile=1") {
		t.Fatalf("unexpected refusal error: %v", err)
	}
	if _, statErr := os.Stat(outfile); !os.IsNotExist(statErr) {
		t.Fatalf("unexpected outfile state: %v", statErr)
	}
}

func TestHandleConnectionClientErrorPacket(t *testing.T) {
	outfile := filepath.Join(t.TempDir(), "err-out")
	mod := newTestMySQLServer(t, "/etc/hosts", outfile)
	client, done := clientToFileRequest(t, mod, mod.infile)

	errPayload := []byte{0xff, 0x2f, 0x04, '#', 'H', 'Y', '0', '0', '0', 'f', 'i', 'l', 'e', ' ', 'd', 'e', 'n', 'i', 'e', 'd'}
	writeTestPacket(t, client, 2, errPayload)
	err := waitServer(t, done)
	client.Close()
	if err == nil || !strings.Contains(err.Error(), "file denied") {
		t.Fatalf("unexpected client error result: %v", err)
	}
	if _, statErr := os.Stat(outfile); !os.IsNotExist(statErr) {
		t.Fatalf("unexpected outfile state: %v", statErr)
	}
}

func TestHandleConnectionShortHandshake(t *testing.T) {
	mod := newTestMySQLServer(t, "/etc/hosts", "")
	client, server := net.Pipe()
	done := make(chan error, 1)
	go func() { done <- mod.handleConnection(server) }()

	_, _ = readTestPacket(t, client)
	writeTestPacket(t, client, 1, []byte{1, 2, 3})
	err := waitServer(t, done)
	client.Close()
	if err == nil || !strings.Contains(err.Error(), "handshake too short") {
		t.Fatalf("short handshake error = %v", err)
	}
}
