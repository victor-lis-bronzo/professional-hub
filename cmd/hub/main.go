// Comando hub: servidor único (API, MCP e SPA) do Professional Hub.
package main

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/api"
	"github.com/victor-lis-bronzo/professional-hub/internal/auditlog"
	"github.com/victor-lis-bronzo/professional-hub/internal/blob"
	"github.com/victor-lis-bronzo/professional-hub/internal/config"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/mcpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
	"github.com/victor-lis-bronzo/professional-hub/web"
)

const version = "0.2.0"

func main() {
	if err := run(); err != nil {
		log.Fatalf("hub: %v", err)
	}
}

func run() error {
	cfg, err := config.Load(".env")
	if err != nil {
		return err
	}
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer database.Close()

	static, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return err
	}
	files, err := blob.NewFS(cfg.FilesDir)
	if err != nil {
		return err
	}
	st := store.New(database)
	aud := auditlog.New(st)
	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: httpserver.New(httpserver.Options{
			APIToken:     cfg.APIToken,
			OwnerID:      cfg.OwnerID,
			MCP:          mcpserver.New(version, st, aud),
			API:          api.New(st, files),
			Static:       static,
			Audit:        aud,
			Limiter:      httpserver.NewLimiter(cfg.RateLimit, time.Minute),
			LockdownFile: cfg.LockdownFile,
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go aud.Purge(ctx, time.Duration(cfg.AuditRetentionDays)*24*time.Hour)
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	if cfg.APIToken == "" {
		log.Print("aviso: HUB_API_TOKEN vazio; API e MCP recusam todas as chamadas")
	}
	log.Printf("hub %s ouvindo em %s", version, cfg.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
