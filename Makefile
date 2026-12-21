.PHONY: web build build-arm64 run test dev

web:
	cd web && npm ci && npm run build && touch dist/.gitkeep

build: web
	CGO_ENABLED=0 go build -o bin/hub ./cmd/hub

# Binário único para Linux ARM64 (Graviton / EC2 t4g)
build-arm64: web
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/hub-linux-arm64 ./cmd/hub

# Sobe tudo localmente com um comando (front-end construído + servidor Go)
run: web
	go run ./cmd/hub

test:
	go test ./...

# Desenvolvimento do front-end com recarga (rode `go run ./cmd/hub` em outro terminal)
dev:
	cd web && npm run dev
