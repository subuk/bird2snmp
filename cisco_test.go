package main

import (
	"net"
	"net/netip"
	"reflect"
	"testing"
	"time"

	"github.com/posteo/go-agentx/pdu"
	"github.com/posteo/go-agentx/value"
)

const mixedPeers = `path_a BGP --- up 2026-11-30 12:00:00 Established
  BGP state:          Established
    Neighbor address: fe80::1%258
    Local AS:         4200000001
    Neighbor AS:      4200000002
    Neighbor ID:      192.0.2.1
    Hold timer:       10.639/15
    Keepalive timer:  0.627/5
  Channel ipv4
    State: UP
  Channel ipv6
    State: UP
path_b BGP --- start 2026-11-30 12:00:00 Connect
  BGP state:          Connect
    Neighbor address: fe80::1%12
    Local AS:         4200000001
    Neighbor AS:      4200000002
v4 BGP --- up 2026-11-30 12:00:00 Established
  BGP state:          Established
    Neighbor address: 192.0.2.4
    Local AS:         64512
global BGP --- start 2026-11-30 12:00:00 OpenSent
  BGP state:          OpenSent
    Neighbor address: 2001:db8::1
invalid BGP --- start 2026-11-30 12:00:00 Connect
  BGP state:          Connect
    Neighbor address: invalid
`

func TestMixedPeerWalk(t *testing.T) {
	bgp, cisco := buildSnapshots(ParseShowStatus(StatusInDefault), ParseShowProtocolsAll(mixedPeers), time.Now())
	state := value.MustParseOID("1.3.6.1.4.1.9.9.187.1.2.5.1.3")
	want := []struct {
		index string
		state int32
	}{
		{"1.4.192.0.2.4", 6},
		{"2.16.32.1.13.184.0.0.0.0.0.0.0.0.0.0.0.1", 4},
		{"4.20.254.128.0.0.0.0.0.0.0.0.0.0.0.0.0.1.0.0.0.12", 2},
		{"4.20.254.128.0.0.0.0.0.0.0.0.0.0.0.0.0.1.0.0.1.2", 6},
	}
	from := state
	end := value.MustParseOID("1.3.6.1.4.1.9.9.187.1.2.5.1.4")
	for _, row := range want {
		oid, typ, val, err := cisco.GetNext(from, false, end)
		if err != nil || typ != pdu.VariableTypeInteger || val != row.state || oid.String() != state.String()+"."+row.index {
			t.Fatalf("GetNext(%s) = %s, %v, %v, %v", from, oid, typ, val, err)
		}
		from = oid
	}
	if oid, _, _, _ := cisco.GetNext(from, false, end); oid != nil {
		t.Fatalf("extra peer %v", oid)
	}

	check := func(tree *ListHandler, oid string, typ pdu.VariableType, v interface{}) {
		t.Helper()
		_, gotType, got, err := tree.Get(value.MustParseOID(oid))
		if err != nil || gotType != typ || !reflect.DeepEqual(got, v) {
			t.Errorf("GET %s = %v, %v, %v; want %v, %v", oid, gotType, got, err, typ, v)
		}
	}
	root := "1.3.6.1.4.1.9.9.187.1.2.5.1."
	established := "." + want[3].index
	connect := "." + want[2].index
	check(cisco, root+"8"+established, pdu.VariableTypeGauge32, uint32(4200000001))
	check(cisco, root+"11"+established, pdu.VariableTypeGauge32, uint32(4200000002))
	check(cisco, root+"11"+connect, pdu.VariableTypeNoSuchObject, nil)
	check(cisco, root+"12"+established, pdu.VariableTypeIPAddress, net.IP{192, 0, 2, 1})
	check(cisco, root+"12"+connect, pdu.VariableTypeIPAddress, net.IP{0, 0, 0, 0})
	check(cisco, root+"21"+established, pdu.VariableTypeInteger, int32(15))
	check(cisco, root+"22"+established, pdu.VariableTypeInteger, int32(5))
	check(cisco, root+"21"+connect, pdu.VariableTypeInteger, int32(0))
	check(bgp, "1.3.6.1.2.1.15.3.1.2.192.0.2.4", pdu.VariableTypeInteger, int32(6))
	check(bgp, "1.3.6.1.2.1.15.2.0", pdu.VariableTypeInteger, int32(64512))
	check(bgp, "1.3.6.1.2.1.15.3.1.2", pdu.VariableTypeNoSuchObject, nil)
}

func TestNamedZone(t *testing.T) {
	ifaces, err := net.Interfaces()
	if err != nil || len(ifaces) == 0 {
		t.Skip("no local interface available", err)
	}
	iface := ifaces[0]
	index, err := ciscoPeerIndex(netip.MustParseAddr("fe80::1").WithZone(iface.Name))
	if err != nil {
		t.Fatal(err)
	}
	zone := index[len(index)-4:]
	got := zone[0]<<24 | zone[1]<<16 | zone[2]<<8 | zone[3]
	if got != uint32(iface.Index) {
		t.Fatalf("zone for %s = %d, want %d", iface.Name, got, iface.Index)
	}
}

func TestEmptyAndUnscopedPeers(t *testing.T) {
	for _, peers := range [][]ProtocolBGPStatus{nil, {{NeighborAddress: netip.MustParseAddr("fe80::1")}}} {
		bgp, cisco := buildSnapshots(ParseShowStatus(StatusInDefault), peers, time.Now())
		_, typ, got, err := bgp.Get(value.MustParseOID("1.3.6.1.2.1.15.1.0"))
		if err != nil || typ != pdu.VariableTypeOctetString || got != "\x10" {
			t.Fatalf("bgpVersion.0 = %v, %v, %v", typ, got, err)
		}
		if len(bgp.oids) != 2 || len(cisco.oids) != 0 {
			t.Fatalf("unexpected objects: %v, %v", bgp.oids, cisco.oids)
		}
	}
}
