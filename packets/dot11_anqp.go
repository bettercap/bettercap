package packets

import (
	"encoding/binary"
	"net"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// 802.11u GAS (Generic Advertisement Service) public action frame actions.
const (
	Dot11ActionGASInitialRequest  = 10
	Dot11ActionGASInitialResponse = 11
	Dot11ActionGASComebackRequest = 12
)

// anqpInfoIDQueryList is the ANQP element wrapping the list of requested
// information IDs in a conforming GAS query (wpa_supplicant anqp_build_req).
const anqpInfoIDQueryList = 256

// NewDot11GASInitialResponse builds a GAS Initial Response public action
// frame answering an ANQP query: status success, no comeback delay (the full
// answer always fits in one frame for our payloads), the Advertisement
// Protocol element announcing ANQP (same 2 byte body hostapd sends: query
// response length limit 0x7f, protocol id 0), then the ANQP payload.
func NewDot11GASInitialResponse(client, bssid net.HardwareAddr, dialogToken byte, anqpPayload []byte, seq uint16) (error, []byte) {
	body := []byte{
		Dot11ActionCatPublic,
		Dot11ActionGASInitialResponse,
		dialogToken,
		0, 0, // status code: success
		0, 0, // GAS comeback delay: none
		byte(layers.Dot11InformationElementIDAdvertisementProtocol), 2, 0x7f, 0,
		byte(len(anqpPayload)), byte(len(anqpPayload) >> 8), // query response length
	}
	body = append(body, anqpPayload...)

	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       client,
			Address2:       bssid,
			Address3:       bssid,
			Type:           layers.Dot11TypeMgmtAction,
			SequenceNumber: seq,
		},
		gopacket.Payload(body),
	)
}

// ParseDot11GASInitialRequest parses the action frame body of a GAS Initial
// Request (category at body[0], as received in dot11.Payload) and returns the
// dialog token and the requested ANQP information IDs. The advertisement
// protocol must be ANQP (id 0). Conforming clients wrap the requested IDs in
// an ANQP Query List element (info id 256); a raw list of little endian info
// IDs without the wrapper is accepted as well.
func ParseDot11GASInitialRequest(body []byte) (dialogToken byte, infoIDs []uint16, ok bool) {
	// category(1) + action(1) + dialog token(1) + adv proto IE + query length(2)
	if len(body) < 3 || body[0] != Dot11ActionCatPublic || body[1] != Dot11ActionGASInitialRequest {
		return 0, nil, false
	}
	dialogToken = body[2]
	rest := body[3:]

	// Advertisement Protocol element: EID 108, then one or more tuples of
	// [query response length limit | PAME-BI][protocol id] (hostapd gas_serv
	// requires the 2 byte form and checks the first protocol id)
	if len(rest) < 2 || layers.Dot11InformationElementID(rest[0]) != layers.Dot11InformationElementIDAdvertisementProtocol {
		return 0, nil, false
	}
	ieLen := int(rest[1])
	if ieLen < 2 || len(rest) < 2+ieLen {
		return 0, nil, false
	}
	if rest[3] != 0 { // protocol id 0 = ANQP
		return 0, nil, false
	}
	rest = rest[2+ieLen:]

	if len(rest) < 2 {
		return 0, nil, false
	}
	queryLen := int(binary.LittleEndian.Uint16(rest))
	rest = rest[2:]
	if queryLen > len(rest) {
		// tolerate truncation: answer what actually arrived
		queryLen = len(rest)
	}

	return dialogToken, parseANQPQueryIDs(rest[:queryLen]), true
}

// parseANQPQueryIDs extracts the requested info IDs from an ANQP query
// payload: a sequence of ANQP elements when it parses as such (unwrapping
// Query List elements, recording any other element's own info id), a raw
// little endian ID list otherwise.
func parseANQPQueryIDs(query []byte) []uint16 {
	if ids, conforming := parseANQPElements(query); conforming {
		return ids
	}
	var ids []uint16
	for len(query) >= 2 {
		ids = append(ids, binary.LittleEndian.Uint16(query))
		query = query[2:]
	}
	return ids
}

// parseANQPElements parses the query as a sequence of [info id le16][length
// le16][body] ANQP elements, reporting failure on any framing error.
func parseANQPElements(query []byte) ([]uint16, bool) {
	var ids []uint16
	for len(query) > 0 {
		if len(query) < 4 {
			return nil, false
		}
		id := binary.LittleEndian.Uint16(query)
		elen := int(binary.LittleEndian.Uint16(query[2:]))
		query = query[4:]
		if elen > len(query) {
			return nil, false
		}
		if id == anqpInfoIDQueryList {
			// the query list body is itself a raw list of info IDs
			for body := query[:elen]; len(body) >= 2; body = body[2:] {
				ids = append(ids, binary.LittleEndian.Uint16(body))
			}
		} else {
			// a direct query for one specific element (e.g. one NAI realm)
			ids = append(ids, id)
		}
		query = query[elen:]
	}
	return ids, true
}
