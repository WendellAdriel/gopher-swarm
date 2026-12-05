# Gopher Swarm

A Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend. The game world lives in memory on one server process. Postgres stores only the all-time hall of fame shown in the lobby.

## Project Layout

- `bootstrap/app.go`: application options (`bootstrap.Options()`), routes, middleware, ticks, and services.
- `routes/`: route definitions (`web.go`, `api.go`).
- `arena/`: the game world: the step a tick runs, players, bots, and the spatial grid.
- `leaderboard/`: the hall of fame, kept in memory and saved to the `scores` table when a score makes the top 10.
- `database/migrations/`: migrations, listed in `migrations.All` (`laravel make:migration` adds new ones).
- `handlers/`: request handler packages organized by resource.
- `services/`: application services built in `services.New` and accessed via `services.From(ctx)`.
- `resources/js/pages/`: Inertia React page components.
- `tests/feature/`: feature tests using `tests.New(t)`, which gives each test an in-memory SQLite database built by the migrations, or `tests.Server(t)` when a test needs a real listener, such as a WebSocket client.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Game`)
- Format Go: `make fmt` (golangci-lint with goimports and the `app` local prefix)
- Run every Go check CI runs: `make check` (format check, lint, gohawk, `go mod verify`, tests, govulncheck)
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks. Use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders and organize cleanly by domain.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection. Use comments sparingly, only for a non-obvious *why*.
- Keep tests straightforward and focused on app behavior, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps`: locating version-matched framework docs, application structure, resource handlers, and Go style.
- `testing-laravel-go-apps`: writing feature tests and testing ticks and services directly.
- `inertia-frontend`: building Inertia v3 + React + TypeScript pages and Vite Plus assets.
- `upgrading-laravel-go`: upgrading `go.laravel.com` to the latest release.
