.PHONY: build frontend-build

build: frontend-build
	mkdir -p dist
	cp -R frontend/build/. internal/web/build/
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ../dist/christmas-bingo-linux ./cmd/server
	CGO_ENABLED=0 go build -o ../dist/christmas-bingo ./cmd/server

frontend-build:
	cd frontend && npm ci && npm run build
