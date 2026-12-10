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

// A vacant province inherits its last tint. Only an actual occupying unit on land
// can replace it; a dislodged unit does not compete with its attacker for color.
const currentTerritory = `COALESCE((SELECT position->'territory' FROM phase_snapshots
	WHERE game_id=$1 ORDER BY phase_number DESC LIMIT 1), '{}'::jsonb)
	|| COALESCE((SELECT jsonb_object_agg(u.province_id,s.power_id) FROM units u
	JOIN seats s ON (s.game_id,s.id)=(u.game_id,u.seat_id)
	WHERE u.game_id=$1 AND left(u.province_id,2)='l_' AND u.retreat_options IS NULL), '{}'::jsonb)`

// The public board projection deliberately excludes tokens, submissions and retreat choices.
func publicBoard(ctx context.Context, tx pgx.Tx, gameID int64) (json.RawMessage, error) {
	var board json.RawMessage
	err := tx.QueryRow(ctx, `SELECT jsonb_build_object('territory', (`+currentTerritory+`),
		'units', COALESCE((SELECT jsonb_agg(jsonb_build_object('id',u.id,'location',u.location_id,
			'type',u.kind,'power',s.power_id,'dislodged',u.retreat_options IS NOT NULL) ORDER BY u.id)
			FROM units u JOIN seats s ON (s.game_id,s.id)=(u.game_id,u.seat_id) WHERE u.game_id=$1),'[]'::jsonb),
		'centers', COALESCE((SELECT jsonb_object_agg(c.province_id,COALESCE(s.power_id,''))
			FROM supply_centers c LEFT JOIN seats s ON (s.game_id,s.id)=(c.game_id,c.controlling_seat_id)
			WHERE c.game_id=$1),'{}'::jsonb))`, gameID).Scan(&board)
	return board, err
}

func freezePosition(ctx context.Context, tx pgx.Tx, gameID int64, number int) error {
	// Copy only board facts, never the admin read model (which includes seat access tokens).
	_, err := tx.Exec(ctx, `INSERT INTO phase_snapshots (game_id, phase_number, position)
		SELECT $1, $2, jsonb_build_object(
			'territory', (`+currentTerritory+`),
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
