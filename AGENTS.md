# Project Architecture & Rules

## Directory Structure

- **Go Backend:** Lives directly in the repository root (`go.mod`, `cmd/`, `internal/`).
- **Svelte Frontend:** Lives in `/frontend` and builds to `/frontend/build` (embedded via `//go:embed`).
- **Database:** SQLite (`modernc.org/sqlite`) with WAL mode enabled.

## Go Coding Standards
- **Balanced Whitespace:**
  - NEVER put a blank line immediately after `{` or immediately before `}`.
  - NEVER put a blank line between `res, err := fn()` and `if err != nil`.
  - ALWAYS put ONE blank line *after* the closing `}` of an `if` block before the next statement.
    - This isnt a strict rule for all if statements, but the ones that cannot be grouped logically!
  - ALWAYS put ONE blank line between separate route registrations (`huma.Register(...)`) or distinct logical steps (e.g., input validation, DB call, response mapping).
- **No Over-Engineering & No Dead Code:**
  - Delete all unused functions, types, and parameters.
  - NEVER create exported wrapper functions solely for tests (e.g., `CreateSession` just calling `createSession`). Put white-box unit tests in the same package (`package auth`, `package service`) or test via the public API (`Register`/`Login`).
  - Keep `ServiceError` and its `Error()` / `Unwrap()` methods in `internal/service/errors.go`, as Go's `errors.As` relies on `Unwrap()`.
- **Comments:** Add concise doc comments above exported types and functions, and brief inline comments for non-obvious business logic.

# Project Architecture & Coding Standards

## Directory Structure
- **Go Backend (Repository Root):**
  - `cmd/server/` – Entrypoint, wiring, dependency injection.
  - `internal/api/` – Thin HTTP/Huma handlers (request parsing, calling services, mapping errors).
  - `internal/service/` – Business logic, validation, permission checks, error bubbling.
  - `internal/repository/` – Pure SQLite queries and DB operations (no HTTP or business logic).
  - `internal/models/` – Shared domain structs and DTOs.
- **Svelte Frontend (`/frontend`):**
  - `src/lib/api/` – All `fetch` calls grouped by domain (`auth.ts`, `games.ts`, `play.ts`). No `fetch` inside `.svelte` files.
  - `src/lib/utils/` – Shared pure helper functions (`date.ts`, `formatting.ts`, `validation.ts`).
  - `src/lib/components/` – Small, single-purpose UI components.
  - `src/routes/` – Thin page components connecting stores/API calls to UI components.

## Go Rules
- **Strict Layering:** Handlers NEVER access `*sql.DB` or repositories directly. Flow is strictly `Handler -> Service -> Repository`.
- **Error Handling:** Repositories and services return domain/wrapped errors (`fmt.Errorf("...: %w", err)`). Only the API handler layer translates errors into HTTP status codes (`huma.Error400BadRequest`, `huma.Error403Forbidden`, etc.).
- **Small Functions:** Keep functions short and focused (aim for under 35 lines, not a hard limit). Split complex handlers, services, and tests into small, well-named helper functions.
- **Modular Tests:** Split test files by domain/layer (`*_test.go`), use table-driven tests, and extract setup/fixture creation into small test helper functions.
- **Comments & Formatting:** Add doc comments above exported types/functions and brief comments on non-trivial logic. Keep code compact without unnecessary blank lines.
- **Validation Split:**
  - **API Layer (`internal/api/`):** Performs all syntactic and request-shape validation (required fields, string trimming, min/max lengths, format checks via Huma struct tags or handler guards). Invalid payloads fail fast in the API layer before reaching the service.
  - **Service Layer (`internal/service/`):** Performs only stateful/domain validation requiring DB checks or business rules (e.g., duplicate username, password verification, time-window checks, max vote limits).

## Frontend Rules
- **Minimalist & Functional UI:** Keep the UI strictly clean, uncluttered, and functional. Do NOT add decorative filler text, jokes, explanatory paragraphs, or visual clutter ("Schnörkeleien"). Labels, buttons, and data only.
- **Separation of Concerns:** Keep `.svelte` files small. Extract API logic into `src/lib/api/` and shared logic (e.g., countdown math, initials generation) into `src/lib/utils/`.
- **Frontend Structure:** `src/lib/stores/auth.ts` is the central authentication state; `src/lib/components/Navbar.svelte` provides the global navigation; `src/lib/components/DashboardView.svelte` is shared by `/` and `/dashboard`.
- **Game Statuses:** `planning` is before the start time, `incomplete` means the game has started with fewer than 25 prompts, `active` is a started game with 25 prompts before its end time, and `finished` is a complete game after its end time.
