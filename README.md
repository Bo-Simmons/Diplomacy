# Diplomacy

A local-first platform for playing Diplomacy with human seats now and future AI-controlled seats later.

## Phase 0 Local Scaffold

The current runnable scaffold proves the local platform stack:

- Go backend API
- TypeScript React Vite frontend
- PostgreSQL
- Docker Compose
- baseline backend migration runner

No gameplay/domain behavior is implemented yet.

### Run The Local Stack

From the repository root:

```powershell
docker compose up --build
```

Then open:

- Frontend: http://localhost:5173
- Backend health: http://localhost:8080/health
- PostgreSQL: `localhost:5432`, database `diplomacy`, user `diplomacy`, password `diplomacy`

The frontend calls the backend health endpoint and displays backend, database, and migration status.

### Stop Or Reset

Stop the stack:

```powershell
docker compose down
```

Reset local PostgreSQL data:

```powershell
docker compose down --volumes
```

### Optional Direct Runs

Docker Compose is the canonical local path. Direct runs are still useful when the local Go and Node toolchains are installed.

Backend:

```powershell
cd apps/backend
$env:DATABASE_URL = "postgres://diplomacy:diplomacy@localhost:5432/diplomacy?sslmode=disable"
go run ./cmd/platform-api
```

Frontend:

```powershell
cd apps/frontend
npm install
npm run dev
```
