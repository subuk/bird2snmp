package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"strconv"

	"github.com/posteo/go-agentx/pdu"
	"github.com/posteo/go-agentx/value"
)

var oidCbgpPeer2Table = value.OID{1, 3, 6, 1, 4, 1, 9, 9, 187, 1, 2, 5}

// The INDEX consists of InetAddressType and a length-prefixed InetAddress.
// RFC 4001 encodes the link-local zone as four network-order octets.
func ciscoPeerIndex(addr netip.Addr) (value.OID, error) {
	if !addr.IsValid() {
		return nil, fmt.Errorf("missing or invalid neighbor address")
	}
	address := addr.AsSlice()
	addressType := uint32(2) // ipv6
	if addr.Is4() {
		addressType = 1 // ipv4
	} else if addr.IsLinkLocalUnicast() {
		zone := addr.Zone()
		index, err := strconv.ParseUint(zone, 10, 32)
		if err != nil {
			iface, err := net.InterfaceByName(zone)
			if err != nil {
				return nil, fmt.Errorf("resolve zone of %s: %w", addr, err)
			}
			index = uint64(iface.Index)
		}
		if index == 0 {
			return nil, fmt.Errorf("missing interface index for %s", addr)
		}
		addressType = 4 // ipv6z
		address = binary.BigEndian.AppendUint32(address, uint32(index))
	}

	suffix := value.OID{addressType, uint32(len(address))}
	for _, octet := range address {
		suffix = append(suffix, uint32(octet))
	}
	return suffix, nil
}

func addCiscoPeer(table *ListHandler, index value.OID, peer ProtocolBGPStatus, state int32) {
	set := func(column uint32, typ pdu.VariableType, v interface{}) {
		oid := append(oidCbgpPeer2Table, 1, column)
		table.set(append(oid, index...), typ, v)
	}
	if state != 0 {
		set(3, pdu.VariableTypeInteger, state) // cbgpPeer2State
	}
	if peer.LocalAs != 0 {
		set(8, pdu.VariableTypeGauge32, peer.LocalAs) // cbgpPeer2LocalAs
	}
	// The remote AS and router ID are learned from the peer's OPEN.
	if state == 5 || state == 6 {
		if peer.RemoteAs != 0 {
			set(11, pdu.VariableTypeGauge32, peer.RemoteAs)
		}
		if peer.RemoteID != nil {
			set(12, pdu.VariableTypeIPAddress, peer.RemoteID)
		}
	} else {
		set(12, pdu.VariableTypeIPAddress, net.IPv4zero.To4())
	}
	set(21, pdu.VariableTypeInteger, peer.HoldTime)  // cbgpPeer2HoldTime
	set(22, pdu.VariableTypeInteger, peer.KeepAlive) // cbgpPeer2KeepAlive
}
