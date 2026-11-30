#!/bin/sh
# Stage the same files for local ipks and the Entware buildroot recipe.
set -eu
binary=$1
dest=$2/opt
install -Dm755 "$binary" "$dest/sbin/bird2snmp"
install -Dm755 packaging/entware/S81bird2snmp "$dest/etc/init.d/S81bird2snmp"
install -Dm644 packaging/entware/bird2snmp.conf "$dest/etc/bird2snmp.conf"
doc=$dest/share/licenses/bird2snmp
install -Dm644 LICENSE "$doc/LICENSE"
install -m644 NOTICE licenses/GPL-3.0.txt licenses/Go-BSD.txt "$doc/"
install -m644 vendor/github.com/alecthomas/kong/COPYING "$doc/Kong-MIT"
install -m644 vendor/github.com/posteo/go-agentx/LICENSE "$doc/go-agentx-LGPL"
