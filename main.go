package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/alecthomas/kong"
)

var CLI struct {
	BirdSock            string        `short:"s" help:"bird socket path" default:"/run/bird/bird.ctl"`
	BirdRefreshInterval time.Duration `short:"r" help:"bird data refresh interval" default:"3s"`
	SnmpMasterSock      string        `short:"x" help:"snmpd agentx master socket path" default:"/var/agentx/master"`
	SnmpPriority        byte          `short:"p" help:"snmpd registration priority" default:"127"`
}

func main() {
	kong.Parse(&CLI)

	zone, offset := time.Now().Zone()
	log.Printf("[DEBUG] local timezone is %s (%+.02fh)", zone, float32(offset)/60/60)

	if CLI.BirdRefreshInterval <= 0 {
		log.Fatal("--bird-refresh-interval must be positive")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	handler := &BirdBGPHandler{socket: CLI.BirdSock}
	if !retry(ctx, "BIRD snapshot", handler.Refresh) {
		return
	}
	if !retry(ctx, "BGP4-MIB registration", func() error {
		return handler.bgp.register(CLI.SnmpMasterSock, CLI.SnmpPriority, oidBgp)
	}) {
		return
	}
	if !retry(ctx, "Cisco BGP registration", func() error {
		return handler.cisco.register(CLI.SnmpMasterSock, CLI.SnmpPriority, oidCbgpPeer2Table)
	}) {
		return
	}
	log.Print("AgentX subtrees registered")
	ticker := time.NewTicker(CLI.BirdRefreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := handler.Refresh(); err != nil {
				log.Printf("[ERROR] Failed to refresh BGP data: %v", err)
			}
		case <-ctx.Done():
			return
		}
	}
}

func retry(ctx context.Context, operation string, run func() error) bool {
	for ctx.Err() == nil {
		err := run()
		if err == nil {
			return true
		}
		log.Printf("%s: %v; retrying", operation, err)
		select {
		case <-ctx.Done():
			return false
		case <-time.After(3 * time.Second):
		}
	}
	return false
}
