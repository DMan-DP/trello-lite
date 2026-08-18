# Trello Lite

A small REST API in Go. Cut-down Trello: boards, lists, cards. JWT, SQLite, no frontend.

I built this to get used to a normal backend: handler/service/repository layers, login, CRUD, and a transaction for moving cards.

## Run

From the repo root. Create the `data/` folder yourself. That's where the database file goes.

PowerShell:

```powershell
mkdir data -Force
$env:HTTP_ADDR=":8080"
$env:SQLITE_PATH="./data/sqlite.db"
$env:JWT_SECRET="change-me"

go run ./cmd/api
```

Bash:

```bash
mkdir -p data
export HTTP_ADDR=":8080"
export SQLITE_PATH="./data/sqlite.db"
export JWT_SECRET="change-me"

go run ./cmd/api
```

If it started: `GET http://localhost:8080/health`

Tests:

```bash
go test ./...
```

Postman: `postman/collection.json`. Login writes the token to `{{token}}`. Create board/list/card stores ids in variables. `Me without token` has no Authorization header, expect 401.

Env vars are in `.example.env`. Set `JWT_SECRET` yourself, the default is weak.
