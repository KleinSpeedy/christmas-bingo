# Christmas Bingo

## Entwicklung

- Frontend: `cd frontend && npm run dev` (Vite leitet `/api` an `localhost:8080` weiter)
- Backend: `go run ./cmd/server`
- Dokumentation und OpenAPI: `http://localhost:8080/docs` und `http://localhost:8080/openapi.json`
- Vollständiger Build: `make build`

`make build` erstellt `dist/christmas-bingo` für das lokale System sowie
`dist/christmas-bingo-linux` für Linux/amd64. Das SQLite-Datenbankfile wird
standardmäßig unter `backend/christmas-bingo.db` angelegt, wenn der Server aus
dem Backend-Verzeichnis gestartet wird. Ein anderer Pfad kann über
`DATABASE_PATH` gesetzt werden. `ADDR` überschreibt die Standardadresse
`:8080`.

Die Sessions liegen für dieses Grundgerüst im Arbeitsspeicher und werden beim
Neustart des Servers ungültig. Hinter einem HTTPS-Reverse-Proxy wird das
Session-Cookie bei `X-Forwarded-Proto: https` mit `Secure` gesetzt.
