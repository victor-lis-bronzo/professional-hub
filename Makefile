.PHONY: web build build-arm64 bundle run test test-deploy dev

# Versão gravada no binário; o workflow de release passa a tag
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS = -X main.version=$(VERSION:v%=%)

web:
	cd web && npm ci && npm run build && touch dist/.gitkeep

build: web
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o bin/hub ./cmd/hub

# Binário único para Linux ARM64 (Graviton / EC2 t4g)
build-arm64: web
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w $(LDFLAGS)" -o bin/hub-linux-arm64 ./cmd/hub

# Pacote único para o servidor: binário mais os arquivos de deploy/
bundle: build-arm64
	tar -czf bin/hub-deploy.tar.gz -C bin hub-linux-arm64 -C ../deploy install.sh hub.service caddy.service hub-backup.service hub-backup.timer backup.sh hub-alerta.service hub-alerta.timer hub-alerta-backup.service alerta.sh hub-deploy.sh hub.env.example Caddyfile
	sha256sum bin/hub-deploy.tar.gz

# Sobe tudo localmente com um comando (front-end construído + servidor Go)
run: web
	go run ./cmd/hub

test:
	go test ./...

test-deploy:
	bash deploy/test-hub-deploy.sh
	bash deploy/test-alertas.sh

# Desenvolvimento do front-end com recarga (rode `go run ./cmd/hub` em outro terminal)
dev:
	cd web && npm run dev
