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
| bgpVersion.0 | Supported versions, hexadecimal 10 for BGP-4 |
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

For symbolic SNMP names, download the modules from Cisco on the monitoring host. [CISCO-BGP4-MIB.my](https://raw.githubusercontent.com/cisco/cisco-mibs/36da86151bef7492bb5c7032ccd22dbf2042ad25/v2/CISCO-BGP4-MIB.my) · [CISCO-SMI.my](https://raw.githubusercontent.com/cisco/cisco-mibs/36da86151bef7492bb5c7032ccd22dbf2042ad25/v2/CISCO-SMI.my)

```bash
cisco_source=https://raw.githubusercontent.com/cisco/cisco-mibs/36da86151bef7492bb5c7032ccd22dbf2042ad25/v2
mkdir -p "$HOME/.snmp/mibs"
curl -fsSL "$cisco_source/BGP4-MIB.my" -o "$HOME/.snmp/mibs/BGP4-MIB.my"
curl -fsSL "$cisco_source/CISCO-BGP4-MIB.my" -o "$HOME/.snmp/mibs/CISCO-BGP4-MIB.my"
curl -fsSL "$cisco_source/CISCO-SMI.my" -o "$HOME/.snmp/mibs/CISCO-SMI.my"
```

## 🚀 Installation

### Entware on Keenetic

Run `opkg print-architecture` on the router. Copy the matching local or release
`.ipk` to the router and install it, for example on a MIPSel Keenetic:

```sh
opkg install ./bird2snmp_0.3.0-1_mipsel-3.4.ipk
```

The example filename uses release version 0.3.0. Use the actual filename of
your build. The package depends on `bird2` and an AgentX-capable `snmpd`.
Enable `master agentx` in the existing `/opt/etc/snmp/snmpd.conf`, preserving
its access controls. Restart snmpd if you changed its configuration. BIRD
should use `timeformat protocol iso long;` for session uptime.

Set socket paths or disable the service in `/opt/etc/bird2snmp.conf`.
The package defaults to `/opt/var/run/bird.ctl` and `/var/agentx/master`.

```sh
/opt/etc/init.d/S81bird2snmp restart
```

For a manual-to-package migration, stop the old subagent first and move its
init script and executable to a backup directory outside the init and PATH
directories. Carry any custom socket and polling options into
`/opt/etc/bird2snmp.conf`. The package installs `/opt/sbin/bird2snmp`.

## 🔍 Verification

Test the installation with snmpwalk:
```bash
snmpwalk -m ALL -c public -v2c myhost.example.com bgp
```

Expected output:
```
BGP4-MIB::bgpVersion.0 = Hex-STRING: 10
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

Copy the three downloaded MIB modules into the `snmp_exporter` generator's MIB directory. Add a module that walks `CISCO-BGP4-MIB::cbgpPeer2Table`, regenerate `snmp.yml`, and select that module in the scrape job. Query `cbgpPeer2State` to see one value per peer.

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

Run `make` for the host, `make test` for the fixtures, and `make release-binaries`
for static Linux MIPSel/MIPS (soft float), arm64 and amd64 executables.
On Linux, `make packages VERSION=0.3.0~rc1` writes four Entware packages to
`bin/packages/`. This uses Go, GNU make, GNU coreutils, GNU tar, gzip and
curl. The packaging script fetches Entware's checksum-pinned `ipkg-build`;
set `IPKG_BUILD` to its absolute local path for offline packaging.

The **Tests** GitHub Actions workflow runs for pull requests and pushes to
`master`. To publish from `master`, run **Release** manually with a new tag
such as `v0.3.0`. It tests, cross-compiles on Linux and publishes the tag,
changelog, binaries, IPKs, vendored source archive, license notices and
`SHA256SUMS`. For an Entware submission, copy the release's `Entware.Makefile`
into the `entware-go` feed as `bird2snmp/Makefile`. It pins the source archive
by SHA-256 and uses Entware's Go build rules.

## ⚙️ Configuration

### Command Line Options

| Option | Description | Default |
|--------|-------------|---------|
| `-s, --bird-sock` | BIRD socket path | `/run/bird/bird.ctl` |
| `-r, --bird-refresh-interval` | Data refresh interval | `3s` |
| `-x, --snmp-master-sock` | SNMP master socket path | `/var/agentx/master` |
| `-p, --snmp-priority` | SNMP registration priority | `127` |

## 📝 License

The original code uses the MIT license. The executable also includes Kong and go-agentx. The adapted list handler uses the go-agentx license. [MIT license](LICENSE) · [Third-party notices and linking exception](NOTICE)

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
