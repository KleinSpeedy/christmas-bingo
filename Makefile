.PHONY: build frontend backend clean

build: copy-spa backend

backend:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ./dist/christmas-bingo-linux ./cmd/server
	CGO_ENABLED=0 go build -o ./dist/christmas-bingo ./cmd/server

frontend:
	cd frontend && npm ci && npm run build

copy-spa: frontend
	mkdir -p dist
	cp -R frontend/build/. internal/web/build/

test:
	go test -v ./...

clean:
	rm -r ./dist

cli:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ./dist/cli-christmas-bingo ./cmd/cli
