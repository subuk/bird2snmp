#!/bin/sh
# Run on Linux after make release-binaries.
set -eu
version=${1:?supply an opkg upstream version}
out=$PWD/bin/packages
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
builder=${IPKG_BUILD:-$tmp/ipkg-build}
if [ -z "${IPKG_BUILD:-}" ]; then
    curl -fsSL "https://raw.githubusercontent.com/Entware/Entware/6114598ef16c22939cd21fb532e2d21cdea747ec/scripts/ipkg-build" -o "$builder"
    echo "5a85d59b6656074015bc20add788993143f7b51f371f977b5286af9ed5f22f5b  $builder" | sha256sum -c -
fi
for target in mipsle:mipsel-3.4 mips:mips-3.4 amd64:x64-3.2 arm64:aarch64-3.10; do
    arch=${target#*:}
    root=$tmp/$arch
    sh packaging/entware/install.sh "bin/release/bird2snmp.linux.${target%:*}" "$root"
    mkdir "$root/CONTROL"
    cat > "$root/CONTROL/control" <<CONTROL
Package: bird2snmp
Version: $version-1
Architecture: $arch
Maintainer: Matvey Kruglov <matvey@krglv.com>
Section: net
Depends: bird2, snmpd
Installed-Size: 0
License: MIT, BSD-3-Clause, LGPL-3.0 with go-agentx linking exception
Description: AgentX subagent for monitoring BIRD 2 BGP peers over SNMP
CONTROL
    echo /opt/etc/bird2snmp.conf > "$root/CONTROL/conffiles"
    TAR_OPTIONS="--owner=0 --group=0" sh "$builder" "$root" "$out"
done
