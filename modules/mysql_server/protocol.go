package mysql_server

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

const (
	mysqlHeaderSize      = 4
	mysqlMaxPacketLength = 0xffffff
	// Reject absurd packet sizes before allocating memory; normal MySQL
	// commands and LOCAL INFILE chunks are far smaller than this.
	mysqlMaxPacketAlloc  = 64 * 1024 * 1024
	mysqlClientLocalFile = 0x00000080
)

func readMySQLPacket(reader io.Reader) ([]byte, byte, error) {
	var header [mysqlHeaderSize]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return nil, 0, err
	}

	length := int(header[0]) | int(header[1])<<8 | int(header[2])<<16
	if length > mysqlMaxPacketAlloc {
		return nil, header[3], fmt.Errorf("mysql packet too large (%d bytes)", length)
	}
	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(reader, payload); err != nil {
			return nil, header[3], err
		}
	}
	return payload, header[3], nil
}

func writeAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)
		if err != nil {
			return err
		}
		if n <= 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}

func writeMySQLPacket(writer io.Writer, seq byte, payload []byte) error {
	if len(payload) > mysqlMaxPacketLength {
		return fmt.Errorf("mysql payload too large (%d bytes)", len(payload))
	}
	packet := make([]byte, mysqlHeaderSize+len(payload))
	packet[0] = byte(len(payload))
	packet[1] = byte(len(payload) >> 8)
	packet[2] = byte(len(payload) >> 16)
	packet[3] = seq
	copy(packet[mysqlHeaderSize:], payload)
	return writeAll(writer, packet)
}

func mysqlOKPacket(seq byte) []byte {
	return []byte{0x07, 0x00, 0x00, seq, 0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00}
}

func parseClientHandshake(payload []byte) (username string, loadData bool, err error) {
	// 4-byte capabilities, 4-byte max packet, 1-byte charset, 23 reserved
	// bytes, then the NUL-terminated username.
	const handshakePrefixSize = 32
	if len(payload) < handshakePrefixSize+1 {
		return "", false, fmt.Errorf("client handshake too short (%d bytes)", len(payload))
	}
	capabilities := binary.LittleEndian.Uint32(payload[:4])
	loadData = capabilities&mysqlClientLocalFile != 0
	user := payload[handshakePrefixSize:]
	if nul := bytes.IndexByte(user, 0); nul >= 0 {
		user = user[:nul]
	}
	return string(user), loadData, nil
}

// readLocalInfileResponse reads the client's LOCAL INFILE response packet(s)
// until the terminating empty packet. An empty first packet (or an ERR packet)
// means the client refused the request, which happens when LOCAL INFILE is
// disabled on the client or the requested file cannot be opened on it.
func readLocalInfileResponse(reader *bufio.Reader) (data []byte, lastSeq byte, refused bool, clientErr string, err error) {
	var buf bytes.Buffer
	for {
		payload, seq, readErr := readMySQLPacket(reader)
		if readErr != nil {
			return buf.Bytes(), lastSeq, buf.Len() == 0, "", readErr
		}
		lastSeq = seq
		if len(payload) == 0 {
			return buf.Bytes(), seq, buf.Len() == 0, "", nil
		}
		if buf.Len() == 0 && payload[0] == 0xff {
			// ERR packet: 0xff, 2-byte error code, optional '#' + 5-byte
			// SQLSTATE, then a human readable message.
			msg := payload[1:]
			if len(msg) > 2 {
				msg = msg[2:]
			}
			if len(msg) > 6 && msg[0] == '#' {
				msg = msg[6:]
			}
			return nil, seq, true, string(msg), nil
		}
		buf.Write(payload)
	}
}
