package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestBirdReply(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("0001 ready\n1002-peer BGP\n1006-  BGP state: Established\n     Neighbor address: 192.0.2.4\n0000\n"))
	for _, want := range []string{"ready\n", "peer BGP\n  BGP state: Established\n    Neighbor address: 192.0.2.4\n"} {
		if got, err := readBirdReply(r); err != nil || got != want {
			t.Fatalf("readBirdReply = %q, %v; want %q", got, err, want)
		}
	}
	for _, broken := range []string{"1002-partial\n", "8001 error\n", "oops\n"} {
		if _, err := readBirdReply(bufio.NewReader(strings.NewReader(broken))); err == nil {
			t.Errorf("accepted incomplete or failed response %q", broken)
		}
	}
}
