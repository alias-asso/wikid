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
	"golang.org/x/oauth2"
)

var version = "dev"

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
	slog.Info("starting...", "version", version)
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

	oauth := cfg.Oauth()

	s := &sessions{
		validSessions: make(map[string]struct{}, 0),
		verifier:      oauth2.GenerateVerifier(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		s.HandleAuth(oauth, w, r)
	})
	mux.HandleFunc("/auth/callback", func(w http.ResponseWriter, r *http.Request) {
		s.HandleAuthCallback(oauth, w, r)
	})
	mux.Handle("/", http.FileServerFS(r.FS()))
	// middlewares
	checkAuth := func(w http.ResponseWriter, r *http.Request) {
		cookie, _ := r.Cookie("X-Session")
		path := r.URL.Path
		if path != "/auth" && path != "/auth/callback" && (cookie == nil || !s.IsValid(cookie.Value)) {
			slog.Debug("not connected, redirecting to auth")
			http.Redirect(w, r, "/auth", http.StatusSeeOther)
			return
		}
		mux.ServeHTTP(w, r)
	}
	ctxLog := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, stop := context.WithTimeout(ctx, 15*time.Second)
		defer stop()
		checkAuth(w, r.WithContext(ctx))
		slog.Debug("handled", "path", r.URL.Path)
	})

	errc := make(chan error, 1)
	go func() {
		errc <- http.Serve(l, ctxLog)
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
