package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"diplomacy/apps/backend/internal/database"
	"diplomacy/apps/backend/internal/migrations"

	"github.com/jackc/pgx/v5/pgxpool"
)

const serviceName = "diplomacy-platform-api"

type ServerConfig struct {
	HTTPAddr        string
	FrontendOrigin  string
	DatabasePool    *pgxpool.Pool
	MigrationResult migrations.Result
	Logger          *slog.Logger
}

type Server struct {
	frontendOrigin  string
	databasePool    *pgxpool.Pool
	migrationResult migrations.Result
	logger          *slog.Logger
	startedAt       time.Time
}

func NewServer(config ServerConfig) *http.Server {
	apiServer := &Server{
		frontendOrigin:  config.FrontendOrigin,
		databasePool:    config.DatabasePool,
		migrationResult: config.MigrationResult,
		logger:          config.Logger,
		startedAt:       time.Now().UTC(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", apiServer.handleIndex)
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

		responseWriter.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		responseWriter.Header().Set("Access-Control-Allow-Headers", "Content-Type")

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
