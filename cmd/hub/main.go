// Comando hub: servidor único (API, MCP e SPA) do Professional Hub.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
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
	"github.com/victor-lis-bronzo/professional-hub/internal/collector"
	"github.com/victor-lis-bronzo/professional-hub/internal/config"
	"github.com/victor-lis-bronzo/professional-hub/internal/db"
	"github.com/victor-lis-bronzo/professional-hub/internal/emailalerts"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/identity"
	"github.com/victor-lis-bronzo/professional-hub/internal/mcpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/ratelimit"
	"github.com/victor-lis-bronzo/professional-hub/internal/render"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
	"github.com/victor-lis-bronzo/professional-hub/web"
)

// version é gravada na compilação (ver Makefile).
var version = "dev"

// collectEvery é de quanto em quanto tempo o coletor procura fontes a ler. Cada página é lida
// uma vez em cada horário escolhido (sem escolha, 6h de São Paulo); o que falhar tem uma nova
// tentativa uma hora depois.
const collectEvery = 15 * time.Minute

func main() {
	if err := run(); err != nil {
		log.Fatalf("hub: %v", err)
	}
}

func run() error {
	// Antes de ler a configuração: este comando só pode tocar no arquivo recebido,
	// nunca no banco de HUB_DB_PATH.
	if len(os.Args) > 1 && os.Args[1] == "migrate-check" {
		return migrateCheck(os.Args[2:], os.Stdout)
	}
	// O teste de um leitor de alerta roda sem configuração, sem banco e sem variável de ambiente.
	if len(os.Args) > 1 && os.Args[1] == "reader-test" {
		return emailalerts.RunTest(os.Stdin, os.Stdout)
	}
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
	// a busca que o desligamento anterior cortou não recomeça nem trava pedidos
	if err := st.StopOpenSearches(context.Background()); err != nil {
		return err
	}
	aud := auditlog.New(st)
	var loginHandler http.Handler
	var publicURL string
	settings := identity.Settings{Issuer: cfg.CognitoIssuer, ClientID: cfg.CognitoClientID, ClientSecret: cfg.CognitoClientSecret,
		RedirectURL: cfg.CognitoRedirectURL, AllowedEmail: cfg.CognitoAllowedEmail}
	if settings.Empty() {
		log.Printf("aviso: login da interface desativado (Cognito não configurado); só tokens de API do MCP funcionam")
	} else {
		// Configuração pela metade é erro: melhor não subir do que subir sem login.
		idp, err := identity.New(settings)
		if err != nil {
			return err
		}
		loginHandler = api.NewLogin(st, idp, cfg.OwnerID, aud.LoginFailed)
		publicURL = api.PublicURL(idp)
	}
	script := emailalerts.NewScript(publicURL)
	// o código é só para quem usa os alertas: falhar aqui não derruba o hub, e a última versão fica
	if err := script.Refresh(context.Background(), st.ForOwner(cfg.OwnerID)); err != nil {
		log.Printf("aviso: o código dos alertas não foi montado de novo; vale a última versão: %v", err)
	}
	var col *collector.Runner // nulo: desligado
	if cfg.Collector {
		col = collector.NewRunner(collector.NewClient().Fetch)
	}
	tester, err := emailalerts.NewTester()
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: httpserver.New(httpserver.Options{
			Resolve:      st.ResolveToken,
			Login:        loginHandler,
			PublicURL:    publicURL,
			LoginLimiter: ratelimit.New(30, 0, time.Minute),
			RequireHTTPS: cfg.RequireHTTPS,
			MCP:          mcpserver.New(version, st, render.New(cfg.Typst), col, aud, tester),
			API:          api.New(st, files, col, script),
			Ingest:       emailalerts.NewIngest(st),
			Static:       static,
			Audit:        aud,
			Limiter:      httpserver.NewLimiter(cfg.RateLimit, time.Minute),
			LockdownFile: cfg.LockdownFile,
			AlertsKeyCheck: func(ctx context.Context, p auth.Principal) error {
				return st.ForOwner(p.Owner).CheckAlertsKey(ctx, p.TokenID)
			},
			AlertsKeyUsed: func(ctx context.Context, p auth.Principal) error {
				return st.ForOwner(p.Owner).UseAlertsKey(ctx, p.TokenID)
			},
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go purgeTrash(ctx, st, files, time.Duration(cfg.TrashRetentionDays)*24*time.Hour)
	go aud.Purge(ctx, time.Duration(cfg.AuditRetentionDays)*24*time.Hour)
	if col != nil {
		// antes de fechar o banco: a busca em andamento grava onde parou
		defer startCollector(ctx, stop, col, st.ForOwner(cfg.OwnerID))()
	}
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

// startCollector põe o agendamento para rodar e devolve o desligamento dele, que só volta depois
// de a busca em andamento, do horário ou a pedido, gravar onde parou.
func startCollector(ctx context.Context, cancel context.CancelFunc, col *collector.Runner, repo *store.Repo) (stop func()) {
	scheduled := make(chan struct{})
	go func() { col.Schedule(ctx, repo, collectEvery); close(scheduled) }()
	return func() { cancel(); <-scheduled; col.Stop() }
}

// migrateCheck ensaia as migrações desta versão numa cópia do banco. O hub-deploy o
// chama antes de trocar a versão e mostra a saída num log público.
func migrateCheck(args []string, out io.Writer) error {
	if len(args) != 1 || args[0] == "" {
		return errors.New("uso: hub migrate-check ARQUIVO (uma cópia do banco, que será migrada)")
	}
	return db.Check(args[0], out)
}

// command executa os subcomandos de administração, que rodam na própria máquina
// e por isso não precisam de login: quem tem o terminal tem o banco.
func command(cfg config.Config, name string, args []string) error {
	switch name {
	case "criteria":
		fl := flag.NewFlagSet("criteria", flag.ContinueOnError)
		cname := fl.String("name", "", "nome do critério")
		desc := fl.String("description", "", "o que o agente deve procurar")
		if err := fl.Parse(args); err != nil {
			return err
		}
		database, err := db.Open(cfg.DBPath)
		if err != nil {
			return err
		}
		defer database.Close()
		_, err = store.New(database).ForOwner(cfg.OwnerID).SaveCriteria(context.Background(),
			store.CriteriaInput{Name: *cname, Description: *desc, Activate: true})
		return err
	case "token":
		fl := flag.NewFlagSet("token", flag.ContinueOnError)
		tname := fl.String("name", "", "nome do cliente (ex.: claude, codex, gemini)")
		scopes := fl.String("scopes", strings.Join(auth.DefaultScopes, ","), "escopos separados por vírgula ("+auth.ScopeCritWrite+" só entra se pedido)")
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
	return fmt.Errorf("comando desconhecido %q; use `hub` (servidor), `hub token`, `hub criteria` ou `hub migrate-check`", name)
}

// purgeTrash apaga de vez o que passou da retenção na lixeira e o texto antigo das vagas
// cortadas, ao iniciar e todo dia.
func purgeTrash(ctx context.Context, st *store.Store, files *blob.FS, retention time.Duration) {
	run := func() {
		if _, err := st.PurgeCutTexts(ctx); err != nil {
			log.Printf("buscas: limpeza falhou: %v", err)
		}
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
