package game

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

type Event struct {
	ID          int64     `json:"id"`
	PhaseNumber int       `json:"phaseNumber"`
	Year        int       `json:"year"`
	PhaseKind   string    `json:"phaseKind"`
	Kind        string    `json:"kind"`
	RecordedAt  time.Time `json:"recordedAt"`
}

func readEvents(ctx context.Context, tx pgx.Tx, gameID int64) ([]Event, error) {
	rows, err := tx.Query(ctx, `SELECT e.id, p.number, p.year, p.kind, e.kind, e.recorded_at
		FROM game_events e JOIN phases p ON (p.game_id, p.number)=(e.game_id, e.phase_number)
		WHERE e.game_id=$1 ORDER BY e.id`, gameID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Event])
}

func freezePosition(ctx context.Context, tx pgx.Tx, gameID int64, number int) error {
	// Copy only board facts, never the admin read model (which includes seat access tokens).
	_, err := tx.Exec(ctx, `INSERT INTO phase_snapshots (game_id, phase_number, position)
		SELECT $1, $2, jsonb_build_object(
			'units', COALESCE((SELECT jsonb_agg(jsonb_build_object(
				'id', id, 'seatId', seat_id, 'type', kind, 'location', location_id,'retreats',retreat_options) ORDER BY id)
				FROM units WHERE game_id=$1), '[]'::jsonb),
			'centers', COALESCE((SELECT jsonb_agg(jsonb_build_object(
				'province', province_id, 'seatId', controlling_seat_id) ORDER BY province_id)
				FROM supply_centers WHERE game_id=$1), '[]'::jsonb)
		)`, gameID, number)
	return err
}

func (s *Store) Snapshot(ctx context.Context, gameID int64, number int) (json.RawMessage, error) {
	var position json.RawMessage
	err := s.db.QueryRow(ctx, "SELECT position FROM phase_snapshots WHERE game_id=$1 AND phase_number=$2", gameID, number).Scan(&position)
	return position, err
}
