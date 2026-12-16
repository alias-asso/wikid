package main

import (
	"net"
	"strings"

	"golang.org/x/oauth2"
)

type Config struct {
	Domain  string `toml:"domain"`
	Address string `toml:"address"`
	Content string `toml:"content"`

	// oauth
	ClientID     string `toml:"client_id"`
	ClientSecret string `toml:"client_secret"`
	IssuerURL    string `toml:"issuer_url"`
}

func (cfg Config) Listen() (net.Listener, error) {
	if strings.HasPrefix(cfg.Address, "/") {
		return net.Listen("unix", cfg.Address)
	}
	return net.Listen("tcp", cfg.Address)
}

func (cfg Config) Oauth() oauth2.Config {
	return oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  "https://" + cfg.Domain + "/auth/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL:  cfg.IssuerURL,
			TokenURL: cfg.IssuerURL,
		},
	}
}
