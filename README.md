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

## Lastenheft

### UI / Frontend

- Schlankes UI das für unterschiedliche Geräte geeignet ist
    - PC, Tablet, Handy
- Weihnachtliche Farben für Hintergrund und Assets
- Buttons mit Hover Animationen und Weihnachtlicher Animation bei Klick
- Landing Page mit Title, Login, Registrieren
- Login Page mit Username und Passwort
- Registrieren Page mit Username und Passwort + erneut eingeben
- Dashboard/List Page mit aktiven/geplanten "Spiel Sessions"
    - Spiel erstellen als Möglichkeit
    - Teilnahme an geplantem Spiel soll möglich sein
- Game Page für geplantes Spiel
    - Countdown bis Spiel aktiviert wird (bspw 24.12. bis 26.12.)
    - Alle möglichen Bingo Sätze / Antworten als Liste
    - Jeder User mit Vote für extra Punkte bei Antwort im Bingo
    - Host/Creator soll mögliche Fragen (max 25) hinzufügen können
        - manuell und vielleicht als CSV Datei
- Game Page für eine aktive Spiel Session
    - Leaderbord für Bingo + extra Punkte
    - Spielfeld mit eingerahmten 5x5 Grid für Bingo Cards
    - Alle teilnehmenden Spieler mit eingerahmten Avatar (Erste Buchstaben Nutzername)
    - Entweder getrennte Pages oder klug zusammen gebracht
- Eventuell Admin Page für Host / Creator eines Spiels

### Backend

- Einfache APIs (CRUD) mit Standard OpenAPI Schema
- User
    - Registrieren für neue Nutzer
    - Kein Edit, falls ein Nutzer erstellt wurde existiert er auch
    - Keine Email, da private Nutzung, nur Username und Passwort
- Game Planing
    - Ein Nutzer soll ein Spiel erstellen können
    - Ein Nutzer soll eine Teilnahme an einem geplanten Spiel anfragen können
- Active Game
    - Jeder Nutzer soll eine Bingo Card anklicken können um sie als geschafft zu markieren
    - Jeder Nutzer soll die Antworten der anderen Mitspieler sehen können
    - Jeder Nutzer soll das aktuelle Leaderbord sehen können

### Architektur

- Wenige Nutzer da privates Umfeld
- keine Sicherheitskritischen Infos
    - starke Sicherheitsvorkehrungen eher unwichtig
- Möglichst einfaches Backend und Frontend
    - Svelte, Go, Python sind bekannt, Go etwas präferiert für Backend
- TLS verschlüsselt (443) über Lets Encrypt ?
- Virtueller Linux Server mit Webserver und API Server
    - oder Frontend in Backend Embedded??
- möglichst kostengünstiger Server
    - vlt sogar eigene Domain -> Dyn Dns
- SQLite als Datenbank
- Deployment über Docker? Oder direkt Binary mit Go?
    - Manuelles Ausrollen möglich da private App
- Keine intensiven Workloads
- Live Updates wären cooles Gimmick, könnten sich aber für vereinfachte Implementierung vermeiden lassen durch Trennung von Leaderbord und Game Grid
