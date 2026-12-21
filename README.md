# 🧪 SketchStack

**SketchStack** is a multi-language CLI and Web UI tool for scaffolding modular backend projects across **Go**, **Python**, and **TypeScript**, complete with feature lifecycle management (`add` / `remove`), Docker support, and one-command GitHub publishing.

---

## ✨ Supported Stacks

- **Go**: `fiber`, `gin`, `echo`, `chi`, `nethttp` (Go 1.22+ stdlib)
  - PostgreSQL: `sqlx`, `pgx`, `gorm`
  - MongoDB: `mongo-driver` (v2)
- **Python 3.12+** (`pyproject.toml` + `requirements.txt`, `ruff` & `mypy` strict config):
  - `fastapi` (Pydantic v2 + `pydantic-settings`, `async`/`sync`, `sqlalchemy`, `psycopg`, `motor`, `pymongo`, `beanie`)
  - `flask` (conditional `Pydantic v2` or typed `dataclasses`, `sync`/`async`, `sqlalchemy`, `psycopg`, `pymongo`, `motor`)
  - `django` (minimal deps out of the box, optional `DRF` toggle, `sync`/`async`, `django-orm`, `pymongo`)
- **TypeScript / Node.js**: `nestjs`, `express`, `fastify`, `hono`
  - PostgreSQL: `prisma`, `drizzle`, `typeorm`
  - MongoDB: `mongoose`, `mongodb`

### Pluggable Features
- `user` — User model, CRUD handlers, and REST endpoints (with in-memory fallback when no DB is selected)
- `auth` — JWT authentication, password hashing, and auth middleware (depends on `user`)
- `docker` — `Dockerfile` and `docker-compose.yml` (with PostgreSQL or MongoDB service)

---

## 🚀 CLI Usage

### Interactive or Non-Interactive Scaffolding
```bash
# Interactive TUI wizard
sketchstack init

# Non-interactive flags
sketchstack init \
  --lang python --framework fastapi --name myapi \
  --db postgres --driver sqlalchemy --async \
  --auth --user --docker --git --branch main
```

### List Available Stacks
```bash
sketchstack list
```

### Manage Features After Creation (`.sketchstack.json`)
Every generated project includes a `.sketchstack.json` manifest tracking enabled features and file checksums:
```bash
# Add a feature to an existing project
sketchstack add docker --dir ./myapi
sketchstack add auth --dir ./myapi

# Remove a feature (warns on dependents and requires confirmation or --force)
sketchstack remove user --dir ./myapi --force
```

### Publish to GitHub
```bash
# Initialize git on branch 'main' and create+push a GitHub repo (via GITHUB_TOKEN or gh CLI)
sketchstack publish --dir ./myapi --repo myapi --visibility private --branch main
```

---

## 🌐 Web UI

Start the Go API server and the Vite + React + TypeScript frontend:

```bash
# Terminal 1: Start Go API server
go run main.go serve --port 8080

# Terminal 2: Start Vite Web UI
cd web && npm install && npm run dev
```

Or serve a production build directly from Go:
```bash
cd web && npm run build
cd .. && go run main.go serve --port 8080 --static ./web/dist
```
