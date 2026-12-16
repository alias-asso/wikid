package main

import "context"

type key uint8

const (
	cfgKey key = iota
)

func config(ctx context.Context) Config {
	return ctx.Value(cfgKey).(Config)
}

func withConfig(ctx context.Context, cfg Config) context.Context {
	return context.WithValue(ctx, cfgKey, cfg)
}
