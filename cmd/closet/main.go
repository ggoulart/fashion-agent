// Command closet serves the closet's MCP endpoint.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/inbound/mcp"
	"github.com/ggoulart/fashion-agent/internal/outbound/photos"
	"github.com/ggoulart/fashion-agent/internal/outbound/sqlite"
)

type config struct {
	addr       string
	dataDir    string
	teamDomain string
	aud        string
	publicURL  string
	uploads    bool
	noAuth     bool
}

func loadConfig(get func(string) string) (config, error) {
	or := func(k, def string) string {
		if v := get(k); v != "" {
			return v
		}
		return def
	}
	c := config{
		addr:       or("CLOSET_MCP_ADDR", "127.0.0.1:8081"),
		dataDir:    or("CLOSET_DATA_DIR", "data"),
		teamDomain: get("CLOSET_ACCESS_TEAM_DOMAIN"),
		aud:        get("CLOSET_ACCESS_AUD"),
		publicURL:  or("CLOSET_PUBLIC_URL", "http://127.0.0.1:8081"),
		uploads:    get("CLOSET_UPLOAD_LINKS") == "1",
		noAuth:     get("CLOSET_INSECURE_NO_AUTH") == "1",
	}
	if c.noAuth {
		host, _, err := net.SplitHostPort(c.addr)
		if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
			return c, errors.New("CLOSET_INSECURE_NO_AUTH=1 only works on a loopback address such as 127.0.0.1:8081")
		}
		return c, nil
	}
	if !strings.HasPrefix(c.teamDomain, "https://") || c.aud == "" {
		return c, errors.New("set CLOSET_ACCESS_TEAM_DOMAIN (https://<team>.cloudflareaccess.com) and CLOSET_ACCESS_AUD")
	}
	return c, nil
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("closet stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	pictures, err := photos.Open(cfg.dataDir + "/photos")
	if err != nil {
		return err
	}
	defer pictures.Close()

	pieces, err := sqlite.Open(cfg.dataDir + "/closet.db")
	if err != nil {
		return err
	}
	defer pieces.Close()

	h, err := newMux(ctx, cfg, domain.NewCloset(pieces, pictures), log)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	log.Info("listening", "addr", cfg.addr, "auth", !cfg.noAuth, "upload_links", cfg.uploads)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func newMux(ctx context.Context, cfg config, closet *domain.Closet, log *slog.Logger) (http.Handler, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })

	mcpCfg := mcp.Config{Closet: closet, Logger: log}
	if cfg.uploads {
		mcpCfg.Uploads = mcp.NewUploads(cfg.publicURL, closet, log)
		mcpCfg.Uploads.Routes(mux)
	}
	h, err := mcp.NewHandler(mcpCfg)
	if err != nil {
		return nil, err
	}
	if !cfg.noAuth {
		h = mcp.RequireAccess(ctx, cfg.teamDomain, cfg.aud)(h)
	}
	mux.Handle("/mcp", h)
	return mux, nil
}

// healthcheck lets the shell-less container image check itself.
func healthcheck() int {
	_, port, err := net.SplitHostPort(os.Getenv("CLOSET_MCP_ADDR"))
	if err != nil {
		port = "8081"
	}
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
