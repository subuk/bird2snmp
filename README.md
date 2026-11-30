# 🦅 Bird2 SNMP Agent

[![Go Report Card](https://goreportcard.com/badge/github.com/subuk/bird2snmp)](https://goreportcard.com/report/github.com/subuk/bird2snmp)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://golang.org/dl/)

A lightweight SNMP AgentX implementation for monitoring BIRD routing daemon through SNMP. It publishes IPv4 peers through BGP4-MIB and both IPv4 and IPv6 peers through the read-only columns of CISCO-BGP4-MIB listed below.

## ✨ Features

- 🚀 Real-time BGP peer monitoring
- 📊 SNMP AgentX protocol support
- 🔄 Automatic data refresh
- 🛠️ IPv4 and IPv6 sessions, including interface-scoped IPv6 link-local peers

### Supported OIDs

| OID | Description |
|-----|-------------|
| bgpLocalAs | Local Autonomous System number |
| bgpPeerState | Current state of BGP peer |
| bgpPeerRemoteAddr | Remote peer IP address |
| bgpPeerFsmEstablishedTime | Time since BGP session establishment |
| bgpIdentifier | BGP router identifier |

### Cisco BGP peer table

`cbgpPeer2Table` contains one row per remote endpoint across all of its BIRD channels. An IPv6 link-local peer is indexed by address and interface index (`ipv6z`). Run the subagent in BIRD's network namespace so it can resolve interface names such as `nwg20`. A peer with an invalid address or an unresolved zone is skipped and logged. The legacy `bgpPeerTable` contains only IPv4 peers.

| Column | Value |
|---|---|
| `cbgpPeer2State` | BGP session state, including `connect(2)` and `established(6)` |
| `cbgpPeer2LocalAs` | Local 32-bit AS number for this session |
| `cbgpPeer2RemoteAs` | Remote 32-bit AS number, published after the peer's OPEN |
| `cbgpPeer2RemoteIdentifier` | Remote BGP router ID, or `0.0.0.0` before OpenConfirm |
| `cbgpPeer2HoldTime`, `cbgpPeer2KeepAlive` | Negotiated intervals in seconds, zero until available |

For symbolic SNMP names, download the two modules from Cisco on the monitoring host. [CISCO-BGP4-MIB.my](https://raw.githubusercontent.com/cisco/cisco-mibs/36da86151bef7492bb5c7032ccd22dbf2042ad25/v2/CISCO-BGP4-MIB.my) · [CISCO-SMI.my](https://raw.githubusercontent.com/cisco/cisco-mibs/36da86151bef7492bb5c7032ccd22dbf2042ad25/v2/CISCO-SMI.my)

```bash
cisco_source=https://raw.githubusercontent.com/cisco/cisco-mibs/36da86151bef7492bb5c7032ccd22dbf2042ad25/v2
mkdir -p "$HOME/.snmp/mibs"
curl -fsSL "$cisco_source/CISCO-BGP4-MIB.my" -o "$HOME/.snmp/mibs/CISCO-BGP4-MIB.my"
curl -fsSL "$cisco_source/CISCO-SMI.my" -o "$HOME/.snmp/mibs/CISCO-SMI.my"
```

## 🚀 Installation

Build the current checkout with `make` for Cisco table support. The v0.1.0 download in the Entware example provides the original IPv4 table.

### Prerequisites

- BIRD2 configured with BGP peers
- net-snmpd installed and configured

### Quick Start

1. Install net-snmpd:
```bash
opkg install snmpd snmp-mibs
```

2. Configure net-snmpd:
```bash
cat > /opt/etc/snmp/snmpd.conf <<EOF
rocommunity public
master agentx
EOF
```

3. Start snmpd:
```bash
/opt/etc/init.d/S47snmpd start
```

4. Install bird2snmp:
```bash
wget -O /opt/usr/bin/bird2snmp https://github.com/subuk/bird2snmp/releases/download/v0.1.0/bird2snmp.linux.mipsle
chmod +x /opt/usr/bin/bird2snmp
```

5. Create init script:
```bash
cat > /opt/etc/init.d/S81bird2snmp <<EOF
#!/bin/sh
ENABLED=yes
PROCS=bird2snmp
ARGS="--bird-sock=/opt/var/run/bird.ctl"
PREARGS=""
DESC=$PROCS
PATH=/opt/sbin:/opt/bin:/opt/usr/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

export TZ=/opt/etc/localtime

. /opt/etc/init.d/rc.func
EOF
chmod +x /opt/etc/init.d/S81bird2snmp
/opt/etc/init.d/S81bird2snmp start
```

## 🔍 Verification

Test the installation with snmpwalk:
```bash
snmpwalk -m ALL -c public -v2c myhost.example.com bgp
```

Expected output:
```
BGP4-MIB::bgpVersion = STRING: "4"
BGP4-MIB::bgpLocalAs.0 = INTEGER: 64842
BGP4-MIB::bgpPeerState.169.254.153.78 = INTEGER: established(6)
...
```

From the repository directory, walk the Cisco state column by name or by numeric OID.

```bash
snmpwalk -M "+.:$HOME/.snmp/mibs" -m CISCO-BGP4-MIB -v2c -c public myhost.example.com CISCO-BGP4-MIB::cbgpPeer2State
snmpwalk -On -v2c -c public myhost.example.com .1.3.6.1.4.1.9.9.187.1.2.5.1.3
```

### Prometheus

Copy the downloaded Cisco modules and this repository's `BGP4-MIB.mib` into the `snmp_exporter` generator's MIB directory. Add a module that walks `CISCO-BGP4-MIB::cbgpPeer2Table`, regenerate `snmp.yml`, and select that module in the scrape job. Query `cbgpPeer2State` to see one value per peer.

`snmp_exporter` 0.31.0 renders a scoped address as hex. For example, `0x0414FE8000000000000000000000000000010000000C` means `fe80::1` on interface index 12. The following Prometheus scrape-job rules expose the address and zone as separate labels for these rows. The last eight hex digits encode the interface index.

```yaml
metric_relabel_configs:
  - source_labels: [cbgpPeer2RemoteAddr]
    regex: '0x0414([0-9A-Fa-f]{4})([0-9A-Fa-f]{4})([0-9A-Fa-f]{4})([0-9A-Fa-f]{4})([0-9A-Fa-f]{4})([0-9A-Fa-f]{4})([0-9A-Fa-f]{4})([0-9A-Fa-f]{4})[0-9A-Fa-f]{8}'
    target_label: peer_ipv6
    replacement: '${1}:${2}:${3}:${4}:${5}:${6}:${7}:${8}'
  - source_labels: [cbgpPeer2RemoteAddr]
    regex: '0x0414[0-9A-Fa-f]{32}([0-9A-Fa-f]{8})'
    target_label: peer_zone_hex
    replacement: '${1}'
```

## 🛠️ Building

### Build for all platforms
```bash
make release-binaries
```

### Build for current platform
```bash
make
```

## ⚙️ Configuration

### Command Line Options

| Option | Description | Default |
|--------|-------------|---------|
| `-s, --bird-sock` | BIRD socket path | `/run/bird/bird.ctl` |
| `-r, --bird-refresh-interval` | Data refresh interval | `3s` |
| `-x, --snmp-master-sock` | SNMP master socket path | `/var/agentx/master` |
| `-p, --snmp-priority` | SNMP registration priority | `127` |

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
