package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BurntSushi/toml"
)

var (
	configPath = "/etc/wikid.toml"
	verbose    bool
)

func init() {
	flag.StringVar(&configPath, "config", configPath, "path to the config")
	flag.BoolVar(&verbose, "v", verbose, "increase verbosity")
}

func main() {
	flag.Parse()
	lvl := slog.LevelInfo
	if verbose {
		lvl = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     lvl,
	})))
	var cfg Config
	meta, err := toml.DecodeFile(configPath, &cfg)
	if err != nil {
		fatal(err)
	}
	for _, k := range meta.Undecoded() {
		slog.Warn("undecoded key", "key", k)
	}
	slog.Info("starting...")
	l, err := cfg.Listen()
	if err != nil {
		fatal(err)
	}
	defer l.Close()
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Kill,
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	ctx = withConfig(ctx, cfg)

	r, err := os.OpenRoot(cfg.Content)
	if err != nil {
		fatal(err)
	}
	defer r.Close()

	mux := http.NewServeMux()
	mux.Handle("", http.FileServerFS(r.FS()))
	// middlewares
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, stop := context.WithTimeout(ctx, 15*time.Second)
		defer stop()
		mux.ServeHTTP(w, r.WithContext(ctx))
		slog.Debug("handled", "path", r.URL.Path)
	})

	errc := make(chan error, 1)
	go func() {
		errc <- http.Serve(l, h)
	}()

	slog.Info("started")
	select {
	case err = <-errc:
		slog.Error("listening", "error", err)
	case <-ctx.Done():
	}
	slog.Info("exiting")
}

func fatal(err error) {
	slog.Error("fatal", "error", err)
	os.Exit(1)
}
