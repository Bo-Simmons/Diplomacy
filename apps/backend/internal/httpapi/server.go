package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"diplomacy/apps/backend/internal/database"
	"diplomacy/apps/backend/internal/game"
	"diplomacy/apps/backend/internal/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

const serviceName = "diplomacy-platform-api"

type ServerConfig struct {
	Games           *game.Store
	HTTPAddr        string
	FrontendOrigin  string
	DatabasePool    *pgxpool.Pool
	MigrationResult migrations.Result
	Logger          *slog.Logger
}

type Server struct {
	games           *game.Store
	frontendOrigin  string
	databasePool    *pgxpool.Pool
	migrationResult migrations.Result
	logger          *slog.Logger
	startedAt       time.Time
}

func NewServer(config ServerConfig) *http.Server {
	apiServer := &Server{
		games:           config.Games,
		frontendOrigin:  config.FrontendOrigin,
		databasePool:    config.DatabasePool,
		migrationResult: config.MigrationResult,
		logger:          config.Logger,
		startedAt:       time.Now().UTC(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", apiServer.handleIndex)
	mux.HandleFunc("GET /admin/games", apiServer.localAdmin(apiServer.listGames))
	mux.HandleFunc("POST /admin/games", apiServer.localAdmin(apiServer.createGame))
	mux.HandleFunc("GET /admin/games/{game}", apiServer.localAdmin(apiServer.adminGame))
	mux.HandleFunc("POST /admin/games/{game}/phases/{phase}/{action}", apiServer.localAdmin(apiServer.advancePhase))
	mux.HandleFunc("GET /admin/games/{game}/phases/{phase}/snapshot", apiServer.localAdmin(apiServer.phaseSnapshot))
	mux.HandleFunc("GET /games/{game}/seat", apiServer.seatGame)
	mux.HandleFunc("POST /games/{game}/phases/{phase}/orders/{mode}", apiServer.saveOrders)
	mux.HandleFunc("GET /health", apiServer.handleHealth)
	mux.HandleFunc("OPTIONS /", apiServer.handleOptions)
	mux.HandleFunc("OPTIONS /health", apiServer.handleOptions)

	return &http.Server{
		Addr:              config.HTTPAddr,
		Handler:           apiServer.withCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func (server *Server) handleIndex(responseWriter http.ResponseWriter, request *http.Request) {
	indexResponse := map[string]any{
		"service": serviceName,
		"status":  "ok",
		"endpoints": []string{
			"/health",
		},
	}

	writeJSON(responseWriter, http.StatusOK, indexResponse)
}

func (server *Server) handleHealth(responseWriter http.ResponseWriter, request *http.Request) {
	databaseHealth, err := database.CheckHealth(request.Context(), server.databasePool)
	if err != nil {
		server.logger.Error("database health check failed", "error", err)

		healthResponse := HealthResponse{
			Service: serviceName,
			Status:  "degraded",
			Version: "phase-0",
			Database: DatabaseHealthResponse{
				Status: "unavailable",
			},
			Migrations: NewMigrationHealthResponse(server.migrationResult),
			StartedAt:  server.startedAt,
		}

		writeJSON(responseWriter, http.StatusServiceUnavailable, healthResponse)
		return
	}

	healthResponse := HealthResponse{
		Service: serviceName,
		Status:  "ok",
		Version: "phase-0",
		Database: DatabaseHealthResponse{
			Status:     databaseHealth.Status,
			ServerTime: databaseHealth.ServerTime,
		},
		Migrations: NewMigrationHealthResponse(server.migrationResult),
		StartedAt:  server.startedAt,
	}

	writeJSON(responseWriter, http.StatusOK, healthResponse)
}

func (server *Server) handleOptions(responseWriter http.ResponseWriter, request *http.Request) {
	responseWriter.WriteHeader(http.StatusNoContent)
}

func (server *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		origin := request.Header.Get("Origin")
		if origin != "" && origin == server.frontendOrigin {
			responseWriter.Header().Set("Access-Control-Allow-Origin", origin)
			responseWriter.Header().Set("Vary", "Origin")
		}

		responseWriter.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		responseWriter.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Local-Admin")

		next.ServeHTTP(responseWriter, request)
	})
}

func writeJSON(responseWriter http.ResponseWriter, statusCode int, responseBody any) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(statusCode)

	encoder := json.NewEncoder(responseWriter)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(responseBody)
}
