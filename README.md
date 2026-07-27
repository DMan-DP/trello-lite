# Mini Board (Trello-lite)

Учебный REST API на Go: доски / списки / карточки, JWT, SQLite. Без фронта.

## Стек

Go 1.22+ · `net/http` · `database/sql` + SQLite · JWT · bcrypt · `go test`

## Запуск

Из корня репозитория.

Папка `data/` должна существовать (файл БД появится при первом старте). Создай при необходимости: `mkdir data` (PowerShell / bash). В git не коммитится.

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

Проверка: `GET http://localhost:8080/health` → `OK`.

Переменные (опционально, есть дефолты; `JWT_SECRET` лучше задать явно): см. `.example.env`.

## Структура

```text
cmd/api/          — точка входа
internal/         — config, handler, service, repository, auth, domain
migrations/       — SQL
```
