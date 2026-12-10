# AGENTS.md

Instructions for coding agents working in this repository. Keep this file current: when a command, a package layout or a rule changes, update it in the same commit.

## Project

rosetta is a protocol bridge for agents, written in Go. You write an agent once against the `rosetta.Agent` interface, or declare one in YAML or through the admin API, and rosetta serves it over MCP, A2A, ACP (stdio) and AG-UI (SSE) at the same time. It calls tools through `airlock` and models through `transponder` when those are configured. Users are Go developers who want their agent reachable from editors, chat apps, web UIs and other agents, and platform teams who run config-only agents. The design is in `docs/design.md`.

It is one of four projects described in the shared contract at https://github.com/raven-clown/mothership/blob/main/CONTRACT.md. Follow the contract. A change to how the projects connect goes to the contract first.

## Commands

```shell
go build ./...
go test -race ./...
golangci-lint run ./...
make check   # lint plus tests with the 80% coverage check
go run ./cmd/rosetta serve                   # echo agent, rosetta.db here, admin key printed once to stderr
go run ./cmd/rosetta serve --config examples/rosetta.yaml   # agents, keys and upstreams from YAML
go run ./cmd/rosetta stdio --protocol acp    # or mcp; logs go to stderr; add --config and --agent name
go run ./cmd/rosetta migrate --config examples/rosetta.yaml # migrations only
go run ./cmd/rosetta check --config examples/rosetta.yaml   # validate the file and print agents; no network, no database
go test ./protocol/... -update                # rewrite golden files after a deliberate wire change
ROSETTA_TEST_POSTGRES_DSN=postgres://... go test -tags integration ./store/...   # the store suite on Postgres
```

`-race` needs cgo. On a machine without a C compiler, run `go test ./...` locally and let CI run the race detector. CI runs the store suite on Postgres in the `postgres` job; each test gets its own schema.

Tests that start `rosetta serve` or `rosetta stdio` call `inTemp(t)` first, so `rosetta.db` lands in a temp directory and never in the repository.

## Layout

The spec in `docs/design.md` is approved. Everything in the table is built. The plan for each release is in `docs/plans/`; what moved to v0.3.0 is listed in `docs/plans/v0.2.0.md`.

| Path | Holds |
|---|---|
| `/` (package `rosetta`) | `Agent`, `Card`, `Request`, `Message`, `Part`, events, `Stream`, `Func`. Types only, no protocol imports |
| `server/` | composes adapters into one `http.Handler`, stdio entry point |
| `protocol/` | adapter interfaces, the main place contributors add pieces |
| `protocol/mcp/`, `protocol/a2a/`, `protocol/acp/`, `protocol/agui/` | one adapter per protocol. Only these, `tools/mcp/` and `agents/a2a/` import a protocol SDK |
| `registry/` | live agent list, swapped with `Set` while serving |
| `session/` | the in-memory history store library users get by default |
| `store/`, `store/migrations/{sqlite,postgres}/`, `store/storetest/` | the SQL store (SQLite, in memory, Postgres), embedded migrations per dialect, the suite every dialect passes |
| `admin/`, `api/admin/openapi.yaml` | `/admin/v1` handlers and their OpenAPI description. `admin/spec_test.go` checks routes against the file both ways and validates every response the tests get |
| `agents/llm/`, `agents/echo/`, `agents/a2a/` | built-in agent kinds, including a remote A2A agent |
| `llm/openai/` | OpenAI-compatible chat client used to reach `transponder` |
| `tools/mcp/` | tool source backed by an MCP server such as `airlock` |
| `config/` | YAML and `ROSETTA_*` environment overrides |
| `internal/run/`, `internal/httpx/`, `internal/golden/` | runner (framing, history, run records), HTTP helpers, golden file test helper |
| `internal/auth/`, `internal/metrics/` | API keys (static and stored, swapped on reload), Prometheus metrics with the shared request series |
| `examples/` | sample config, and `hello/`, a runnable library example with a test |
| `cmd/rosetta/` | `serve`, `stdio`, `migrate` and `check`, the first admin key, and the loop that reloads stored agents and keys when `revision` moves |
| `docs/` | `design.md`, `protocols.md`, `issues.md`, `plans/` (implementation plans per milestone) |

Golden files under `testdata/` keep LF line endings (see `.gitattributes`).

## Rules

- Follow CONTRIBUTING.md: tests with every change, a failing test first for a bug fix, table-driven tests, no network in unit tests, no bare `time.Sleep`.
- Start each piece of work on its own branch off `main`, named `feat/<topic>`, `fix/<topic>`, `ci/<topic>` or `docs/<topic>`. Never commit straight to `main` and never force-push it.
- Commit after every change, with a Conventional Commits message, and push it to the branch.
- When the work is done, open a pull request with a Conventional Commits title and a plain English description. Wait until every required check is green: the three test jobs, lint, analyze, CodeQL, dependency review and pr title. `test (ubuntu-latest)` also runs the coverage check. On a pull request the macOS and Windows jobs run only when an OS-sensitive file changed (the `os` list in `.github/workflows/ci.yml`) and pass without running otherwise, and a docs-only pull request skips every Go job. Push to main and the nightly run test everything. A macOS job cancelled while waiting for a runner gets `gh run rerun <id> --failed`; it is not a failure. Never merge a red pull request.
- Then merge with `gh pr merge <n> --squash --delete-branch --admin --subject "<pr title> (#<n>)" --body ""` (the explicit subject and empty body keep a co-author trailer off the squash commit) and delete the local branch: `git switch main && git pull && git branch -D <branch>`.
- Fill in `.github/PULL_REQUEST_TEMPLATE.md`, including the project checks. Issues use the forms in `.github/ISSUE_TEMPLATE/`: bug report, feature request, new adapter and docs.
- Release after every finished plan, at the latest main: a `chore(release): vX.Y.Z` pull request moves the Unreleased entries in CHANGELOG.md under the version, and once it merges, `gh release create vX.Y.Z --target <merge commit>` tags that commit. A plan bumps the minor version, a fix-only release the patch. Check that no release pull request is open before merging anything else.
- A bug or missing feature in mcp-go, a2a-go, the AG-UI Go SDK or acp-go-sdk gets an upstream issue (search for duplicates first, prove it with a failing test), and a workaround here with the issue link next to it. No `replace` directives.
- A schema change adds the next numbered migration to both `store/migrations/sqlite` and `store/migrations/postgres`. Migrations follow expand and contract: they only add tables, indexes, and columns that are nullable or have a default. A store method goes into `store/storetest` too, so both dialects get the same tests. Every table except `revision` and `schema_migrations` has `org_id`, and every query filters by it.
- A new admin endpoint goes into `api/admin/openapi.yaml` first, then into the `routes` list in `admin/admin.go`. Every write takes the audit record into the same store call, and reloads afterwards.
- Serving a request reads no SQL for auth: stored keys are cached in `auth.Keys` and swapped in on reload. Run records are written after the run and their failure never fails a run. A run record's ID is made by rosetta; the protocol's run ID is kept apart because a client chooses it.
- Only `admin` and `member` keys run agents. A rosetta API key is removed from the request once accepted and never forwarded upstream; the caller is then known by `Caller.ID`, a hash of the key. `X-Project` is forwarded only with the caller's own token.
- Never mention AI, assistants or code generation in code, comments, docs, commit messages, pull requests or issues.
- Never add `Co-Authored-By`, `Generated with` or similar trailers.
- No em-dashes. Keep comments short and about why.
- Every feature ships in the free build. Never add a license check or a paid-only code path.
- Update CHANGELOG.md under Unreleased for anything users will notice, and update README.md when usage changes.
