# bird2snmp

`bird2snmp` is a small Go 1.21 command (`krglv.com/bird2snmp`, one `package main`) that publishes BIRD 2 IPv4 BGP peer data under the BGP4-MIB subtree (`1.3.6.1.2.1.15`). It connects to BIRD's control socket and acts as an AgentX subagent for Net-SNMP `snmpd`. Both connections use Unix sockets.

## Code map

- `main.go` parses flags with Kong, connects to the AgentX master, registers the handler, and calls `Refresh` on a ticker until SIGINT or SIGTERM. Defaults are `--bird-sock=/run/bird/bird.ctl`, `--bird-refresh-interval=3s`, `--snmp-master-sock=/var/agentx/master`, and `--snmp-priority=127`.
- `birdhandler.go` opens the BIRD connection and loads the first snapshot before registration. Each refresh runs `show status` and `show protocols all`, then rebuilds the OID snapshot under an `RWMutex`. It exports `bgpVersion`, `bgpLocalAs`, `bgpIdentifier`, `bgpPeerState`, `bgpPeerRemoteAddr`, and `bgpPeerFsmEstablishedTime`. Peer rows use IPv4 address octets as their OID index.
- `parse.go` parses router ID, hostname, BGP peer state, local AS, neighbor address, session timestamp, and IPv4 channel route counts.
- `list_handler.go` and `util.go` implement AgentX `Get` and `GetNext`, OID range checks, numeric OID comparison, and IPv4-to-OID conversion. `GetNext` returns the first matching entry in insertion order, so snapshot construction must insert OIDs in lexicographic order. The BIRD parser sorts peers by address.
- `errors.go` defines typed wrappers for BIRD, SNMP, and parsing errors. The current call paths use their own error handling.
- `README.md` describes deployment, including an Entware example. `bird.conf` and `snmpd.conf` are sample configurations. `BGP4-MIB.mib` defines the MIB objects. Dependencies for BIRD I/O, AgentX, and CLI parsing are checked in under `vendor/`.

## Build and verify

- `make` builds `bin/bird2snmp`. `make release-binaries` targets Linux `mipsle`, `mips`, `amd64`, and `arm64` under `bin/release/`.
- `go test ./...` runs the BIRD output fixtures and OID comparison tests using vendored dependencies, without daemons or network access. The protocol fixture constructs expected timestamps in `time.Local`, matching the parser. If the default Go build cache is read-only in the sandbox, point `GOCACHE` at a writable directory.
- End-to-end verification requires BIRD 2 with at least one IPv4 BGP peer, Net-SNMP with `master agentx` enabled, and access to both sockets. Use `snmpwalk` against the BGP subtree to verify the registered values.

## Current assumptions

- `bird.conf` sets `timeformat protocol iso long;`. The parser expects a `YYYY-MM-DD HH:MM:SS` protocol timestamp in the subagent's local timezone. Uptime is calculated at refresh time from that timestamp for peers whose protocol is `up`, and is zero for the other peers.
- `bgpLocalAs.0` uses the first peer after sorting by address. Refresh currently assumes there is at least one parsed BGP peer and indexes it directly.
