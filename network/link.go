package network

import (
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"
)

// Handle is the packet I/O surface a radio exposes to the rest of bettercap.
//
// It is deliberately identical in shape to *pcap.Handle (which satisfies it
// as-is, see the compile time assertion below), so the kernel/libpcap path and
// a userland USB radio can be swapped without the consumers knowing the
// difference. Consumers only ever need what gopacket.NewPacketSource requires
// plus a TX path and a link type.
type Handle interface {
	gopacket.PacketDataSource

	WritePacketData(data []byte) error
	LinkType() layers.LinkType
	Close()
}

// *pcap.Handle.Close() returns nothing, which is why Handle.Close() does too:
// this keeps the pcap handle usable without an adapter and without allocating.
var _ Handle = (*pcap.Handle)(nil)
