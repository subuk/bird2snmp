GO ?= go
ARCHES := mipsle mips amd64 arm64
BINS := $(addprefix bin/release/bird2snmp.linux.,$(ARCHES))

.PHONY: build bird2snmp test release-binaries packages clean FORCE
build: bird2snmp

bird2snmp:
	$(GO) build -mod=vendor -o bin/bird2snmp .

test:
	$(GO) test -mod=vendor ./...

release-binaries: $(BINS)

bin/release/bird2snmp.linux.%: FORCE
	CGO_ENABLED=0 GOOS=linux GOARCH=$* GOMIPS=softfloat $(GO) build -mod=vendor -buildvcs=false -trimpath -ldflags="-s -w" -o $@ .

packages: release-binaries
	sh packaging/entware/packages.sh "$(VERSION)"

clean:
	rm -rf bin/
