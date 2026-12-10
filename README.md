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

If another process uses port 5432, set `POSTGRES_PORT=15432` in the repository's local `.env` and use that host port for direct database connections.

Choose **Create standard game** to persist a new opening position. Select a game to inspect its current phase, seven seats, units, and supply-center control. Each seat link opens a separate participant view with that seat's holdings. Use **System status** to check backend, database, and migration health.

The operator surface trusts the local machine. Compose publishes the frontend, backend, and database on loopback. Seat links carry a local access token in the URL fragment; the participant page sends it to the seat endpoint as a bearer credential. An ordinary Compose restart preserves games and their links.

### Exercise The Phase Lifecycle

Open a seat from the operator game, choose a source and action, then **Add or replace order**. **Save draft** keeps the list private; **Submit orders** replaces that seat's effective submission. Later draft edits do not change the submission. Try France's Paris army moving to Burgundy in a fresh game.

Refresh the operator view for submission status. Choose **Lock input**, **Start resolution**, then **Resolve and reveal**. Refresh the seat to see finalized orders and outcomes. Inspect the frozen position under **Phase history**; **Open next phase** closes the revealed phase. Missing movement orders default to holds; omitted retreats disband, unused builds are waived, and missing required disbands are adjudicated automatically. Retreat phases open only when required. Phase 4a uses forms; the graphical board is deferred to 4b.

With Go installed, run `go test ./...` from `apps/backend`. To include PostgreSQL opening-position, access, and phase lifecycle tests, set `TEST_DATABASE_URL` to the local development database URL first. Each test creates and removes its own schema.

### Inspect The Standard Map

With the stack running, validate the reference data and inspect Spain's movement edges:

```powershell
docker compose exec backend /app/inspect-map
docker compose exec backend /app/inspect-map -province l_spain
```

The summary should report 7 powers, 75 playable provinces, 120 board locations, 22 starting units, 34 supply centers, and 18 centers to win. The province view lists outgoing edges separately for Spain's land location, north coast, and south coast. Invalid definitions or unknown ids produce a diagnostic and a nonzero exit.

The [ruleset](apps/backend/internal/variant/data/standard/ruleset.json) lists its maps and phase kinds. The [standard map](apps/backend/internal/variant/data/standard/maps/standard.json) groups the opening setup by power, locations by province, and outgoing edges by movement type and source location. Coast indices are stable ids; coast labels identify the shore. Army and fleet edges are directed. The standard board includes both directions for every border.

The opening position and movement facts were checked against [the Diplomacy standard map](https://github.com/diplomacy/diplomacy/blob/master/diplomacy/maps/standard.map), and the two movement graphs against [the godip classical board](https://github.com/zond/godip/blob/master/variants/classical/start/map.go). The data ships in the backend binary. After editing it, rebuild the backend with `docker compose up -d --build backend`, then rerun the inspector. With Go installed, run `go test ./...` from `apps/backend` for loader, topology, and setup checks.

### Inspect the board

Open a game to see its live board, or choose **Inspect snapshot** in phase history to see a frozen position. Select a province to compare its land affiliation, occupying unit, and supply-center controller. Only the last two affect the rules. A vacated land province keeps its tint; sea zones never take a power's color.

In an open movement phase, click a seat's unit, then a highlighted destination to add the move to its working draft. On a split coast, click the highlighted coast badge (or choose the coast in the province register). The form remains available for other actions. **Submit orders** is still explicit. See the [map artwork attribution](apps/frontend/src/atlas/NOTICE.md).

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
