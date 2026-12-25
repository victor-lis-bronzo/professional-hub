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
	MockUser            string // login SIMULADO da UI (troca pelo Cognito no deploy, task #18)
	MockPassword        string
	MockTOTPSecret      string // base32
	RequireHTTPS        bool   // recusa chamadas sem HTTPS (atrás do proxy)
	OwnerID             string // dono dos dados enquanto o hub tem um único usuário (schema R6)
	CognitoIssuer       string
	CognitoClientID     string
	CognitoClientSecret string
	CognitoRedirectURL  string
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
		MockUser:            os.Getenv("HUB_MOCK_USER"),
		MockPassword:        os.Getenv("HUB_MOCK_PASSWORD"),
		MockTOTPSecret:      os.Getenv("HUB_MOCK_TOTP_SECRET"),
		RequireHTTPS:        os.Getenv("HUB_REQUIRE_HTTPS") == "1",
		OwnerID:             get("HUB_OWNER_ID", "owner"),
		CognitoIssuer:       os.Getenv("HUB_COGNITO_ISSUER"),
		CognitoClientID:     os.Getenv("HUB_COGNITO_CLIENT_ID"),
		CognitoClientSecret: os.Getenv("HUB_COGNITO_CLIENT_SECRET"),
		CognitoRedirectURL:  os.Getenv("HUB_COGNITO_REDIRECT_URL"),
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
