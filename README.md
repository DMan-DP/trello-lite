# Mini Board (Trello-lite)

Learning REST API in Go: boards / lists / cards, JWT, SQLite. No frontend.

## Stack

Go 1.22+ · `net/http` · `database/sql` + SQLite · JWT · bcrypt · `go test`

## Run

From the repository root.

The `data/` directory must exist (the DB file is created on first start). Create it if needed. It is not committed to git.

**PowerShell**

```powershell
mkdir data -Force
$env:HTTP_ADDR=":8080"
$env:SQLITE_PATH="./data/sqlite.db"
$env:JWT_SECRET="change-me"

go run ./cmd/api
```

**Bash**

```bash
mkdir -p data
export HTTP_ADDR=":8080"
export SQLITE_PATH="./data/sqlite.db"
export JWT_SECRET="change-me"

go run ./cmd/api
```

Smoke check: `GET http://localhost:8080/health` → `OK`.

Environment variables (optional; defaults exist — set `JWT_SECRET` explicitly): see `.example.env`.

## Layout

```text
cmd/api/          — entrypoint
internal/         — config, handler, service, repository, auth, domain
migrations/       — SQL
```
