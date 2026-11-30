package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

// BIRD sends a numbered greeting and one numbered reply per command.
// A space after the four-digit code ends the reply. A leading space
// continues the preceding code, preserving indentation after that space.
func readBirdReply(r *bufio.Reader) (string, error) {
	var body strings.Builder
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return "", err
		}
		if line[0] == ' ' {
			body.WriteString(line[1:])
			continue
		}
		if len(line) < 5 {
			return "", fmt.Errorf("short BIRD reply: %q", line)
		}
		code, err := strconv.ParseUint(line[:4], 10, 16)
		if err != nil || (line[4] != ' ' && line[4] != '-' && line[4] != '\n') {
			return "", fmt.Errorf("invalid BIRD reply: %q", line)
		}
		if code >= 8000 {
			return "", fmt.Errorf("BIRD: %s", strings.TrimSpace(line))
		}
		body.WriteString(line[5:])
		if line[4] != '-' {
			return body.String(), nil
		}
	}
}

// A fresh connection per poll lets the next refresh recover after a restart.
func readBirdSnapshot(socket string) (string, string, error) {
	const timeout = 10 * time.Second
	conn, err := net.DialTimeout("unix", socket, timeout)
	if err != nil {
		return "", "", err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return "", "", err
	}
	r := bufio.NewReader(conn)
	if _, err := readBirdReply(r); err != nil {
		return "", "", err
	}
	query := func(command string) (string, error) {
		if _, err := io.WriteString(conn, command+"\n"); err != nil {
			return "", err
		}
		return readBirdReply(r)
	}
	status, err := query("show status")
	if err != nil {
		return "", "", err
	}
	protocols, err := query("show protocols all")
	return status, protocols, err
}
