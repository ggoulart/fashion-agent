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
	"syscall"
	"time"

	"github.com/ggoulart/fashion-agent/internal/inbound/access"
	"github.com/ggoulart/fashion-agent/internal/inbound/api"
	"github.com/ggoulart/fashion-agent/internal/inbound/mcp"
	"github.com/ggoulart/fashion-agent/internal/outbound/photos"
	"github.com/ggoulart/fashion-agent/internal/outbound/sqlite"
	"github.com/ggoulart/fashion-agent/internal/usecase"
	"github.com/ggoulart/fashion-agent/web"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if len(os.Args) > 1 {
		if err := manage(os.Stdout, dataDir(os.Getenv), os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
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

	closets := usecase.NewClosets(pieces, pictures)
	if cfg.noAuth {
		if err := giveLocalAccess(ctx, closets); err != nil {
			return err
		}
	}
	h, err := newMux(ctx, cfg, closets, log)
	if err != nil {
		return err
	}
	site, err := api.NewHandler(closets, siteLogin(ctx, cfg), web.Files(), log)
	if err != nil {
		return err
	}
	log.Info("listening", "site", cfg.siteAddr, "mcp", cfg.addr, "auth", !cfg.noAuth, "upload_links", cfg.uploads)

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

func newMux(ctx context.Context, cfg config, closets *usecase.Closets, log *slog.Logger) (http.Handler, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintln(w, "ok") })

	mcpCfg := mcp.Config{Closets: closets, Logger: log}
	if cfg.uploads {
		mcpCfg.Uploads = mcp.NewUploads(cfg.publicURL, log)
		mcpCfg.Uploads.Routes(mux)
	}
	h, err := mcp.NewHandler(mcpCfg)
	if err != nil {
		return nil, err
	}
	if !cfg.noAuth {
		h = mcp.RequireLogin(access.NewChecker(ctx, cfg.teamDomain, cfg.aud))(h)
	}
	mux.Handle("/mcp", h)
	return mux, nil
}

func siteLogin(ctx context.Context, cfg config) api.Who {
	if cfg.noAuth {
		return func(*http.Request) (string, error) { return mcp.LocalAccount, nil }
	}
	return access.NewChecker(ctx, cfg.teamDomain, cfg.siteAud).Email
}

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
