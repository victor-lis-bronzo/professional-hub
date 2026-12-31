// Package config carrega a configuração do hub a partir de variáveis de
// ambiente, com um .env local opcional (schema R2: credenciais só em .env).
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config reúne tudo o que o hub lê do ambiente.
type Config struct {
	TrashRetentionDays  int    // dias que o apagado fica na lixeira
	RateLimit           int    // chamadas por minuto na credencial (task #25)
	LockdownFile        string // se existir, recusa todo acesso (interruptor de emergência)
	Addr                string // endereço de escuta HTTP (API, MCP e SPA)
	DBPath              string // caminho do arquivo SQLite (fora do git, schema R1)
	AuditRetentionDays  int    // por quantos dias guardar a auditoria
	FilesDir            string // pasta dos arquivos anexados, fora do git (schema R1)
	RequireHTTPS        bool   // recusa chamadas sem HTTPS (atrás do proxy)
	OwnerID             string // dono dos dados enquanto o hub tem um único usuário (schema R6)
	Collector           bool   // lê as fontes observadas no prazo (HUB_COLLECTOR=0 desliga)
	Typst               string // compilador do PDF que o agente vê (nome ou caminho)
	CognitoIssuer       string
	CognitoClientID     string
	CognitoClientSecret string
	CognitoRedirectURL  string
	CognitoAllowedEmail string // única pessoa que pode entrar
}

// Load lê o arquivo .env (se existir) e depois o ambiente. Variáveis já
// definidas no ambiente têm precedência sobre o arquivo.
func Load(envFile string) (Config, error) {
	if err := loadEnvFile(envFile); err != nil {
		return Config{}, err
	}
	c := Config{
		Addr:                get("HUB_ADDR", "127.0.0.1:8080"),
		DBPath:              get("HUB_DB_PATH", "data/hub.db"),
		AuditRetentionDays:  90,
		TrashRetentionDays:  30,
		RateLimit:           300,
		LockdownFile:        get("HUB_LOCKDOWN_FILE", "data/LOCKDOWN"),
		FilesDir:            get("HUB_FILES_DIR", "data/files"),
		RequireHTTPS:        os.Getenv("HUB_REQUIRE_HTTPS") == "1",
		OwnerID:             get("HUB_OWNER_ID", "owner"),
		Typst:               get("HUB_TYPST", "typst"),
		CognitoIssuer:       os.Getenv("HUB_COGNITO_ISSUER"),
		CognitoClientID:     os.Getenv("HUB_COGNITO_CLIENT_ID"),
		CognitoClientSecret: os.Getenv("HUB_COGNITO_CLIENT_SECRET"),
		CognitoRedirectURL:  os.Getenv("HUB_COGNITO_REDIRECT_URL"),
		CognitoAllowedEmail: os.Getenv("HUB_COGNITO_ALLOWED_EMAIL"),
	}
	switch v := get("HUB_COLLECTOR", "1"); v {
	case "0", "1":
		c.Collector = v == "1"
	default:
		return Config{}, fmt.Errorf("config: HUB_COLLECTOR deve ser 1 (ligado) ou 0 (desligado), veio %q", v)
	}
	if v := os.Getenv("HUB_AUDIT_RETENTION_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("config: HUB_AUDIT_RETENTION_DAYS deve ser um número de dias maior que zero, veio %q", v)
		}
		c.AuditRetentionDays = n
	}
	if v := os.Getenv("HUB_TRASH_RETENTION_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("config: HUB_TRASH_RETENTION_DAYS deve ser um número de dias maior que zero, veio %q", v)
		}
		c.TrashRetentionDays = n
	}
	if v := os.Getenv("HUB_RATE_LIMIT_PER_MIN"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("config: HUB_RATE_LIMIT_PER_MIN deve ser um inteiro maior que zero, veio %q", v)
		}
		c.RateLimit = n
	}
	if c.OwnerID == "" {
		return Config{}, errors.New("config: HUB_OWNER_ID não pode ser vazio")
	}
	return c, nil
}

func get(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("config: abrir %s: %w", path, err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("config: %s:%d: esperado CHAVE=valor", path, n)
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
	}
	return sc.Err()
}
