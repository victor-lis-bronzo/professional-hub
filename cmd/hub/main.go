// Comando hub: servidor único (API, MCP e SPA) do Professional Hub.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/victor-lis-bronzo/professional-hub/internal/api"
	"github.com/victor-lis-bronzo/professional-hub/internal/auditlog"
	"github.com/victor-lis-bronzo/professional-hub/internal/auth"
	"github.com/victor-lis-bronzo/professional-hub/internal/blob"
	"github.com/victor-lis-bronzo/professional-hub/internal/config"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/identity"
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
	if len(os.Args) > 1 {
		return command(cfg, os.Args[1], os.Args[2:])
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
	var idp identity.Provider
	var loginHandler http.Handler
	newIdp := identity.NewMock
	if os.Getenv("HUB_MOCK_ALLOW_WEAK") == "1" {
		if !isLoopbackAddr(cfg.Addr) {
			return fmt.Errorf("HUB_MOCK_ALLOW_WEAK=1 só é aceito com HUB_ADDR em 127.0.0.1, localhost ou [::1] (atual: %s)", cfg.Addr)
		}
		log.Printf("aviso: senha curta permitida (HUB_MOCK_ALLOW_WEAK=1); use só em máquina local")
		newIdp = identity.NewMockLocalDev
	}
	if m, err := newIdp(cfg.MockUser, cfg.MockPassword, cfg.MockTOTPSecret, cfg.OwnerID); err != nil {
		log.Printf("aviso: login da interface desativado (%v); só tokens de API do MCP funcionam", err)
	} else {
		if fixed := os.Getenv("HUB_MOCK_FIXED_CODE"); fixed != "" {
			if os.Getenv("HUB_MOCK_ALLOW_WEAK") != "1" {
				return errors.New("HUB_MOCK_FIXED_CODE exige HUB_MOCK_ALLOW_WEAK=1 (e HUB_ADDR em endereço local)")
			}
			m.FixedCode = fixed
			log.Printf("aviso: código de MFA fixo ativo (HUB_MOCK_FIXED_CODE); use só em máquina local")
		}
		idp = m
		loginHandler = api.NewLogin(st, m, aud.LoginFailed)
	}
	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: httpserver.New(httpserver.Options{
			Resolve:      st.ResolveToken,
			Login:        loginHandler,
			LoginLimiter: httpserver.NewLimiter(10, time.Minute),
			RequireHTTPS: cfg.RequireHTTPS,
			MCP:          mcpserver.New(version, st, aud),
			API:          api.New(st, files, idp),
			Static:       static,
			Audit:        aud,
			Limiter:      httpserver.NewLimiter(cfg.RateLimit, time.Minute),
			LockdownFile: cfg.LockdownFile,
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go purgeTrash(ctx, st, files, time.Duration(cfg.TrashRetentionDays)*24*time.Hour)
	go aud.Purge(ctx, time.Duration(cfg.AuditRetentionDays)*24*time.Hour)
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	log.Printf("hub %s ouvindo em %s", version, cfg.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// command executa os subcomandos de administração, que rodam na própria máquina
// e por isso não precisam de login: quem tem o terminal tem o banco.
func command(cfg config.Config, name string, args []string) error {
	switch name {
	case "mfa-secret":
		b := make([]byte, 20)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
		fmt.Printf("HUB_MOCK_TOTP_SECRET=%s\n\nCadastre no app autenticador (tipo \"chave de configuração\", base32, 6 dígitos, 30 s).\n", secret)
		return nil
	case "token":
		fl := flag.NewFlagSet("token", flag.ContinueOnError)
		tname := fl.String("name", "", "nome do cliente (ex.: claude, codex, gemini)")
		scopes := fl.String("scopes", strings.Join(auth.AllScopes, ","), "escopos separados por vírgula")
		days := fl.Int("days", 30, "validade em dias (máximo 90)")
		if err := fl.Parse(args); err != nil {
			return err
		}
		database, err := db.Open(cfg.DBPath)
		if err != nil {
			return err
		}
		defer database.Close()
		t, secret, err := store.New(database).ForOwner(cfg.OwnerID).CreateAPIToken(context.Background(), *tname, strings.Split(*scopes, ","), time.Duration(*days)*24*time.Hour)
		if err != nil {
			return err
		}
		fmt.Printf("Token %s (%s), vale até %s.\nGuarde agora, ele não aparece de novo:\n\n%s\n", t.Name, strings.Join(t.Scopes, " "), t.ExpiresAt, secret)
		return nil
	}
	return fmt.Errorf("comando desconhecido %q; use `hub` (servidor), `hub token` ou `hub mfa-secret`", name)
}

// purgeTrash apaga de vez o que passou da retenção na lixeira, ao iniciar e todo dia.
func purgeTrash(ctx context.Context, st *store.Store, files *blob.FS, retention time.Duration) {
	run := func() {
		keys, err := st.PurgeTrash(ctx, time.Now().Add(-retention))
		if err != nil {
			log.Printf("lixeira: limpeza falhou: %v", err)
			return
		}
		for _, k := range keys {
			if err := files.Delete(k); err != nil {
				log.Printf("lixeira: apagar arquivo %s: %v", k, err)
			}
		}
	}
	run()
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}

// isLoopbackAddr diz se o endereço de escuta só aceita conexões da própria máquina.
func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
