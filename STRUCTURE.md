# Projektstruktur

```
christmas-bingo/
├── frontend/
│   ├── src/
│   │   ├── lib/
│   │   │   ├── api.ts           # Fetch-Wrapper für Backend-Calls
│   │   │   └── components/      # BingoGrid, Leaderboard, Avatar, Snowfall
│   │   └── routes/              # SvelteKit Pages (/, /login, /register, /dashboard, /game/[id])
│   ├── svelte.config.js         # Konfiguriert mit @sveltejs/adapter-static
│   └── package.json
├── cmd/server/main.go           # Einstiegspunkt, Serverstart & Embed-Routing
├── internal/
│   ├── db/
│   │   ├── db.go                # SQLite-Verbindung (WAL-Modus) & Migration
│   │   └── schema.sql           # Dein Datenbankschema
│   ├── auth/                    # Passwort-Hashing (bcrypt) & Session/JWT
│   ├── api/                     # HTTP-Handler & OpenAPI-Routen
│   └── game/                    # Bingo-Logik (5x5-Board-Generator & Punktezählung)
└── go.mod
└── Makefile                     # Ein Befehl zum Bauen von Frontend + Go-Binary
```
