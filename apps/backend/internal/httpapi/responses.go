package httpapi

import (
	"time"

	"diplomacy/apps/backend/internal/migrations"
)

type HealthResponse struct {
	Service    string                  `json:"service"`
	Status     string                  `json:"status"`
	Version    string                  `json:"version"`
	Database   DatabaseHealthResponse  `json:"database"`
	Migrations MigrationHealthResponse `json:"migrations"`
	StartedAt  time.Time               `json:"startedAt"`
}

type DatabaseHealthResponse struct {
	Status     string    `json:"status"`
	ServerTime time.Time `json:"serverTime,omitempty"`
}

type MigrationHealthResponse struct {
	KnownCount          int    `json:"knownCount"`
	AppliedDuringBoot   int    `json:"appliedDuringBoot"`
	AlreadyAppliedCount int    `json:"alreadyAppliedCount"`
	LatestVersion       string `json:"latestVersion,omitempty"`
}

func NewMigrationHealthResponse(result migrations.Result) MigrationHealthResponse {
	return MigrationHealthResponse{
		KnownCount:          result.KnownCount,
		AppliedDuringBoot:   len(result.Applied),
		AlreadyAppliedCount: len(result.AlreadyApplied),
		LatestVersion:       result.LatestVersion,
	}
}
