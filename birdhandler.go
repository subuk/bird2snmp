package main

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
	"time"

	"github.com/posteo/go-agentx"
	"github.com/posteo/go-agentx/pdu"
	"github.com/posteo/go-agentx/value"
)

var (
	oidBgp                       = value.OID{1, 3, 6, 1, 2, 1, 15}
	oidBgpVersion                = value.OID{1, 3, 6, 1, 2, 1, 15, 1}
	oidBgpLocalAs                = value.OID{1, 3, 6, 1, 2, 1, 15, 2}
	oidBgpPeerState              = value.OID{1, 3, 6, 1, 2, 1, 15, 3, 1, 2}
	oidBgpPeerRemoteAddr         = value.OID{1, 3, 6, 1, 2, 1, 15, 3, 1, 7}
	oidBgpPeerFsmEstablishedTime = value.OID{1, 3, 6, 1, 2, 1, 15, 3, 1, 16}
	oidBgpIdentifier             = value.OID{1, 3, 6, 1, 2, 1, 15, 4}
)

type BirdBGPHandler struct {
	socket string
	bgp    subtree
	cisco  subtree
}

type subtree struct {
	current atomic.Pointer[ListHandler]
}

var bgpStateToInt = map[string]int32{
	"Established": 6,
	"OpenConfirm": 5,
	"OpenSent":    4,
	"Active":      3,
	"Connect":     2,
	"Idle":        1,
	"Down":        1,
	"Passive":     1,
	"Close":       1,
}

func (h *BirdBGPHandler) Refresh() error {

	status, protocols, err := readBirdSnapshot(h.socket)
	if err != nil {
		return err
	}
	bgp, cisco := buildSnapshots(ParseShowStatus(status), ParseShowProtocolsAll(protocols), time.Now())
	h.bgp.current.Store(bgp)
	h.cisco.current.Store(cisco)
	return nil
}

func buildSnapshots(status ShowStatus, peers []ProtocolBGPStatus, now time.Time) (*ListHandler, *ListHandler) {
	bgp, cisco := &ListHandler{}, &ListHandler{}
	// BGP version 4 is bit 3, counted from the most significant bit.
	bgp.set(append(oidBgpVersion, 0), pdu.VariableTypeOctetString, "\x10")
	if id := status.RouterId.To4(); id != nil {
		bgp.set(append(oidBgpIdentifier, 0), pdu.VariableTypeIPAddress, id)
	}

	localASSet := false
	seen := make(map[string]bool)
	for _, peer := range peers {
		index, err := ciscoPeerIndex(peer.NeighborAddress)
		if err != nil {
			log.Printf("skipping BGP peer %s: %v", peer.Name, err)
			continue
		}
		key := index.String()
		if seen[key] {
			log.Printf("skipping duplicate BGP peer %s at %s", peer.Name, peer.NeighborAddress)
			continue
		}
		seen[key] = true
		if !localASSet && peer.LocalAs != 0 {
			// The legacy scalar has a 16-bit range.
			if peer.LocalAs <= 65535 {
				bgp.set(append(oidBgpLocalAs, 0), pdu.VariableTypeInteger, int32(peer.LocalAs))
			}
			localASSet = true
		}

		state := bgpStateToInt[peer.State]
		addCiscoPeer(cisco, index, peer, state)
		if peer.NeighborAddress.Is4() {
			ip := net.IP(peer.NeighborAddress.AsSlice())
			suffix := index[2:]
			if state != 0 {
				bgp.set(append(oidBgpPeerState, suffix...), pdu.VariableTypeInteger, state)
			}
			bgp.set(append(oidBgpPeerRemoteAddr, suffix...), pdu.VariableTypeIPAddress, ip)
			var uptime uint32
			if peer.Up && !peer.Since.IsZero() && now.After(peer.Since) {
				uptime = uint32(now.Sub(peer.Since) / time.Second)
			}
			bgp.set(append(oidBgpPeerFsmEstablishedTime, suffix...), pdu.VariableTypeGauge32, uptime)
		}
	}
	value.SortOIDs(bgp.oids)
	value.SortOIDs(cisco.oids)
	return bgp, cisco
}

func (s *subtree) Get(oid value.OID) (value.OID, pdu.VariableType, interface{}, error) {
	return s.current.Load().Get(oid)
}

func (s *subtree) GetNext(from value.OID, includeFrom bool, to value.OID) (value.OID, pdu.VariableType, interface{}, error) {
	return s.current.Load().GetNext(from, includeFrom, to)
}

func (s *subtree) register(socket string, priority byte, root value.OID) error {
	// This AgentX client tracks one registration per session. Give each
	// subtree its own connection so it can also re-register independently.
	client, err := agentx.Dial("unix", socket)
	if err != nil {
		return err
	}
	client.Timeout = time.Minute
	client.ReconnectInterval = time.Second
	session, err := client.Session()
	if err == nil {
		session.Handler = s
		err = session.Register(priority, root)
	}
	if err != nil {
		client.Close()
		return fmt.Errorf("register subtree %s: %w", root, err)
	}
	return nil
}
