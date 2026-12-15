package main

import (
	"net"
	"strings"
)

type Config struct {
	Address string `toml:"address"`
	Content string `toml:"content"`
}

func (cfg Config) Listen() (net.Listener, error) {
	if strings.HasPrefix(cfg.Address, "/") {
		return net.Listen("unix", cfg.Address)
	}
	return net.Listen("tcp", cfg.Address)
}
