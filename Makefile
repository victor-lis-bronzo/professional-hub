.PHONY: web build build-arm64 bundle run test dev

web:
	cd web && npm ci && npm run build && touch dist/.gitkeep

build: web
	CGO_ENABLED=0 go build -o bin/hub ./cmd/hub

# Binário único para Linux ARM64 (Graviton / EC2 t4g)
build-arm64: web
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/hub-linux-arm64 ./cmd/hub

# Pacote único para o servidor: binário mais os arquivos de deploy/
bundle: build-arm64
	tar -czf bin/hub-deploy.tar.gz -C bin hub-linux-arm64 -C ../deploy install.sh hub.service caddy.service hub-backup.service hub-backup.timer backup.sh hub.env.example Caddyfile
	sha256sum bin/hub-deploy.tar.gz

# Sobe tudo localmente com um comando (front-end construído + servidor Go)
run: web
	go run ./cmd/hub

test:
	go test ./...

# Desenvolvimento do front-end com recarga (rode `go run ./cmd/hub` em outro terminal)
dev:
	cd web && npm run dev
