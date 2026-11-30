#!/bin/sh
# Run from a clean checkout after make packages VERSION=x.y.z.
set -eu
version=${1:?supply the release version}
out=bin/dist
mkdir "$out"
for arch in mipsle mips amd64 arm64; do
    cp "bin/release/bird2snmp.linux.$arch" "$out/"
done
for arch in mipsel-3.4 mips-3.4 x64-3.2 aarch64-3.10; do
    cp "bin/packages/bird2snmp_${version}-1_$arch.ipk" "$out/"
done
archive=bird2snmp-$version.tar.gz
git archive --prefix="bird2snmp-$version/" -o "$out/$archive" HEAD
hash=$(sha256sum "$out/$archive" | cut -d' ' -f1)
sed -e "s/@VERSION@/$version/g" -e "s/@SOURCE_HASH@/$hash/g" packaging/entware/Makefile.in > "$out/Entware.Makefile"
tar -czf "$out/licenses.tar.gz" LICENSE NOTICE licenses/GPL-3.0.txt licenses/Go-BSD.txt vendor/github.com/alecthomas/kong/COPYING vendor/github.com/posteo/go-agentx/LICENSE
(cd "$out" && sha256sum bird2snmp* Entware.Makefile licenses.tar.gz > SHA256SUMS)
