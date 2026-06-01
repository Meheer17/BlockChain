package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	NodeID        string
	HTTPAddr      string
	P2PAddr       string
	Peers         []string
	Validators    []string
	BlockInterval time.Duration
}

func Load() (Config, error) {
	cfg := Config{}
	cfg.NodeID = strings.TrimSpace(os.Getenv("NODE_ID"))
	cfg.HTTPAddr = strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	cfg.P2PAddr = strings.TrimSpace(os.Getenv("P2P_ADDR"))
	cfg.Peers = splitList(os.Getenv("PEERS"))
	cfg.Validators = splitList(os.Getenv("VALIDATORS"))
	cfg.BlockInterval = 5 * time.Second

	if v := strings.TrimSpace(os.Getenv("BLOCK_INTERVAL")); v != "" {
		secs, err := strconv.Atoi(v)
		if err != nil || secs <= 0 {
			return cfg, errors.New("BLOCK_INTERVAL must be a positive integer in seconds")
		}
		cfg.BlockInterval = time.Duration(secs) * time.Second
	}

	if cfg.NodeID == "" || cfg.HTTPAddr == "" || cfg.P2PAddr == "" {
		return cfg, errors.New("NODE_ID, HTTP_ADDR, and P2P_ADDR are required")
	}

	if len(cfg.Validators) == 0 {
		cfg.Validators = []string{cfg.NodeID}
	}

	return cfg, nil
}

func splitList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
