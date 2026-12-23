// Command closet serves the closet's site and its MCP endpoint, each on its
// own address: only the second one may be reached from outside the home.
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
	"github.com/ggoulart/fashion-agent/internal/inbound/web"
	"github.com/ggoulart/fashion-agent/internal/outbound/photos"
	"github.com/ggoulart/fashion-agent/internal/outbound/sqlite"
)

type config struct {
	addr       string
	siteAddr   string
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
		siteAddr:   or("CLOSET_SITE_ADDR", "127.0.0.1:8080"),
		dataDir:    or("CLOSET_DATA_DIR", "data"),
		teamDomain: get("CLOSET_ACCESS_TEAM_DOMAIN"),
		aud:        get("CLOSET_ACCESS_AUD"),
		publicURL:  or("CLOSET_PUBLIC_URL", "http://127.0.0.1:8081"),
		uploads:    get("CLOSET_UPLOAD_LINKS") == "1",
		noAuth:     get("CLOSET_INSECURE_NO_AUTH") == "1",
	}
	if c.addr == c.siteAddr {
		return c, errors.New("CLOSET_SITE_ADDR and CLOSET_MCP_ADDR must be different: the site has no login")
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

	closet := domain.NewCloset(pieces, pictures)
	h, err := newMux(ctx, cfg, closet, log)
	if err != nil {
		return err
	}
	site, err := web.NewHandler(closet, log)
	if err != nil {
		return err
	}
	log.Info("listening", "site", cfg.siteAddr, "mcp", cfg.addr, "auth", !cfg.noAuth, "upload_links", cfg.uploads)

	// If one server stops, so does the other.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errs := make(chan error, 2)
	for addr, h := range map[string]http.Handler{cfg.addr: h, cfg.siteAddr: site} {
		go func() {
			defer cancel()
			errs <- serve(ctx, addr, h)
		}()
	}
	return errors.Join(<-errs, <-errs)
}

func serve(ctx context.Context, addr string, h http.Handler) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(c)
	}()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-stopped // the requests under way still use the database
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
