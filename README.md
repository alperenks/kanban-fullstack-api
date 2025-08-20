# Kanban To-Do (Go + Fiber + GORM + Vanilla JS)

A 3-column Kanban app (**To Do / Doing / Done**) focused on a clean backend in Go with a minimal frontend.

- **Backend:** Go (Fiber) + GORM  
- **DB:** SQLite by default, PostgreSQL optional  
- **Frontend:** Static HTML + Vanilla JS (HTML5 drag & drop)  
- **Container:** Docker & docker-compose

---

## Features

- Three fixed columns per board: `TODO`, `DOING`, `DONE`
- Drag & drop tasks across columns and reorder within a column (`PATCH /tasks/:id/move`)
- Create tasks (title + description), delete tasks
- Toggle task description on single click
- Multiple boards: left side drawer to list/switch boards, create new boards
- One-shot board snapshot endpoint (`GET /boards/:id/snapshot`) for fast UI render

---

## Tech Stack

- Go **1.24+** (Fiber, GORM)
- SQLite (default) / PostgreSQL (optional)
- Docker, docker-compose
- Vanilla JS (no framework)

---

## Project Structure

```
.
├─ dal/                # GORM models (Task, Board, Column)
├─ database/           # DB connection (config via DB_DSN)
├─ services/           # HTTP handlers (CRUD, move, snapshot)
├─ web/                # Static frontend (index.html, app.js, styles)
├─ main.go             # Fiber app + router
├─ Dockerfile
└─ docker-compose.yml
```

---

## Getting Started

### Local (Go)

> Requires Go **1.24+**.

```sh
# (optional) Use a local SQLite file
export DB_DSN='file:./app.db?cache=shared&_busy_timeout=10000'

go mod tidy
go run .
# → http://localhost:3000
```

### Docker / Compose

```sh
docker compose up --build -d
docker compose logs -f
# → http://localhost:3000
```

- Default DSN inside container: `file:/data/app.db?cache=shared&_busy_timeout=10000`
- Data persistence
  - **Named volume (default):** persists between runs
  - **Bind mount (to reuse an existing app.db):**
    ```yaml
    # in docker-compose.yml
    services:
      app:
        volumes:
          - ./data:/data   # use ./data/app.db on your host
    ```

---

## Configuration

| Env Var | Description | Default |
|---|---|---|
| `DB_DSN` | SQLite DSN or PostgreSQL URL | `file:/data/app.db?cache=shared&_busy_timeout=10000` (Docker) |

**PostgreSQL example**

```
DB_DSN=postgres://user:pass@host:5432/dbname?sslmode=disable
```

> The code picks the driver by looking at the DSN scheme (`postgres://` → PostgreSQL; otherwise SQLite).

---

## API Overview

### Boards

- **Create board**  
  `POST /board`  
  Body:
  ```json
  { "name": "Sprint 38" }
  ```
- **List boards**  
  `GET /board`
- **Get board**  
  `GET /boards/:id`
- **Get columns**  
  `GET /boards/:id/columns`
- **Snapshot (board + columns + tasks)**  
  `GET /boards/:id/snapshot`

### Tasks

- **Create task**  
  `POST /tasks`  
  Body (common usage—create in a specific column):
  ```json
  { "columnId": 1, "title": "Write API spec", "description": "…" }
  ```
  > If you send only `boardId`, backend places the task into that board’s `TODO` column.
- **Get tasks** / **Get by id**  
  `GET /tasks` / `GET /tasks/:id`
- **Update task**  
  `PUT /tasks/:id`
- **Delete task**  
  `DELETE /tasks/:id`
- **Move / reorder**  
  `PATCH /tasks/:id/move`  
  Body (choose **one** anchor or a position):
  ```json
  { "targetColumnId": 2, "beforeTaskId": 10 }
  ```
  or
  ```json
  { "targetColumnId": 2, "afterTaskId": 7 }
  ```
  or
  ```json
  { "targetColumnId": 2, "newPosition": 12.5 }
  ```

**Common errors**
- `400` – Task/column belong to different boards, or invalid anchor (before/after not in target column)
- `409` – WIP limit exceeded (if enabled)
- `412` – Version conflict (if using `If-Match` optimistic locking)

---

## Frontend Usage

- Header shows **board name** and a **“＋”** button to create a new task.
- Left side **drawer (☰)** lists all boards and lets you create a new board.
- Cards show **title** by default; **single-click** toggles description.
- Drag & drop to move tasks between columns or reorder within a column.

---

## Development Notes

- GORM **AutoMigrate** initializes schema automatically.
- `./web` is served as static files by Fiber.
- If `DB_DSN` is empty in Docker, it defaults to `/data/app.db` (mounted volume).
- SQLite requires CGO; Dockerfile uses an Alpine build stage with `build-base`.
- For Go toolchain mismatches, the Dockerfile sets `GOTOOLCHAIN=auto` to auto-fetch newer Go if needed.

---

## Deployment

**Option A: Push to a registry (recommended)**
```sh
# locally
docker login
docker build -t <user>/kanban:1.0 .
docker push <user>/kanban:1.0

# on server
docker login
cat > docker-compose.yml <<'YAML'
services:
  app:
    image: <user>/kanban:1.0
    ports: [ "3000:3000" ]
    environment:
      - DB_DSN=file:/data/app.db?cache=shared&_busy_timeout=10000
    volumes:
      - app_data:/data
    restart: unless-stopped
volumes:
  app_data:
YAML

docker compose up -d
```

**Option B: Move an existing SQLite file**
- Use a bind mount (`./data:/data`) and place your `app.db` under `./data`.

---

## Roadmap / Future Improvements

- **Users & Auth:** sign-up, login (JWT/Sessions), board membership/roles
- **Time fields:** created/updated, **start date**, **due date/deadline**, **completed at**
- **Timeline / Activity log:** who did what, when
- **Labels & Priority:** colored tags, priority with filtering
- **WIP limits:** per column (visual warning + 409 handling in UI)
- **Real-time updates:** SSE/WebSocket for multi-client sync
- **Search & Filters:** by title/description/labels
- **Attachments & Comments:** per task discussions and files
- **Position rebalance endpoint:** normalize positions when they get too dense
- **i18n & Accessibility:** improved A11y, localization
- **Testing:** unit/integration/E2E; rate limiting & basic security hardening

---

## Contributing

PRs are welcome. When opening an issue, please include:
- Expected vs. current behavior
- Reproduction steps
- Versions (Go, Docker, OS)

---

## License

MIT
