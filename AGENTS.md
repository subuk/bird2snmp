# bird2snmp

`bird2snmp` is a small Go 1.21 command (`krglv.com/bird2snmp`, one `package main`) that publishes BIRD 2 IPv4 peers under BGP4-MIB and IPv4/IPv6 peers under CISCO-BGP4-MIB. It connects to BIRD's control socket and acts as an AgentX subagent for Net-SNMP `snmpd`. Both connections use Unix sockets.

## Code map

- `main.go` parses flags with Kong, connects to the AgentX master, registers the handler, and calls `Refresh` on a ticker until SIGINT or SIGTERM. Defaults are `--bird-sock=/run/bird/bird.ctl`, `--bird-refresh-interval=3s`, `--snmp-master-sock=/var/agentx/master`, and `--snmp-priority=127`.
- `birdhandler.go` loads the first snapshot before registration. Each refresh opens a fresh Unix connection via `bird_socket.go`, runs `show status` and `show protocols all`, then publishes a sorted, immutable snapshot per registered subtree. The legacy peer rows use IPv4 address octets as their OID index.
- `cisco.go` implements the supported columns of `cbgpPeer2Table`. Its peer index uses the address type, length, and address octets, including a four-byte interface index for IPv6 link-local sessions.
- `parse.go` parses router ID, hostname, BGP state, local/remote AS, scoped neighbor address, remote router ID, negotiated timers, session timestamp, and IPv4 channel route counts.
- `list_handler.go` and `util.go` implement AgentX `Get` and `GetNext` with numeric OID comparison and binary search over the sorted snapshot.
- `errors.go` defines typed wrappers for BIRD, SNMP, and parsing errors. The current call paths use their own error handling.
- `README.md` describes deployment, including an Entware example. `bird.conf` and `snmpd.conf` are sample configurations. The README links to Cisco's BGP4-MIB and Cisco-specific modules for use on the monitoring host. Dependencies for AgentX and CLI parsing are checked in under `vendor/`.

## Build and verify

- `make` builds `bin/bird2snmp`. `make release-binaries` targets Linux `mipsle`, `mips`, `amd64`, and `arm64` under `bin/release/`.
- `go test ./...` runs the BIRD output fixtures and OID comparison tests using vendored dependencies, without daemons or network access. The protocol fixture constructs expected timestamps in `time.Local`, matching the parser. If the default Go build cache is read-only in the sandbox, point `GOCACHE` at a writable directory.
- End-to-end verification requires BIRD 2 with IPv4 and IPv6 BGP peers, Net-SNMP with `master agentx` enabled, and access to both sockets. Use `snmpwalk` against both registered subtrees to verify the registered values.

## Current assumptions

- `bird.conf` sets `timeformat protocol iso long;`. The parser expects a `YYYY-MM-DD HH:MM:SS` protocol timestamp in the subagent's local timezone. Uptime is calculated at refresh time from that timestamp for peers whose protocol is `up`, and is zero for the other peers.
- `bgpLocalAs.0` uses the first valid endpoint with a known local AS after sorting by address. The scalar is omitted when this AS exceeds its 16-bit range or no peer supplies it.
