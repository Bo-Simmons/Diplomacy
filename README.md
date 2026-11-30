# Diplomacy

A local-first platform for playing Diplomacy with human seats now and future AI-controlled seats later.

## Local Stack

The current runnable scaffold proves the local platform stack:

- Go backend API
- TypeScript React Vite frontend
- PostgreSQL
- Docker Compose
- baseline backend migration runner

The backend image also includes a local inspector for the standard ruleset and map.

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

### Inspect The Standard Map

With the stack running, validate the reference data and inspect Spain's movement edges:

```powershell
docker compose exec backend /app/inspect-map
docker compose exec backend /app/inspect-map -province l_spain
```

The summary should report 7 powers, 75 playable provinces, 120 board locations, 22 starting units, 34 supply centers, and 18 centers to win. The province view lists outgoing edges separately for Spain's land location, north coast, and south coast. Invalid definitions or unknown ids produce a diagnostic and a nonzero exit.

The [ruleset](apps/backend/internal/variant/data/standard/ruleset.json) lists its maps and phase kinds. The [standard map](apps/backend/internal/variant/data/standard/maps/standard.json) groups the opening setup by power, locations by province, and outgoing edges by movement type and source location. Coast indices are stable ids; coast labels identify the shore. Army and fleet edges are directed. The standard board includes both directions for every border.

The opening position and movement facts were checked against [the Diplomacy standard map](https://github.com/diplomacy/diplomacy/blob/master/diplomacy/maps/standard.map), and the two movement graphs against [the godip classical board](https://github.com/zond/godip/blob/master/variants/classical/start/map.go). The data ships in the backend binary. After editing it, rebuild the backend with `docker compose up -d --build backend`, then rerun the inspector. With Go installed, run `go test ./...` from `apps/backend` for loader, topology, and setup checks.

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
