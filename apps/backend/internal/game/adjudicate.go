package game

import (
	"context"
	"encoding/json"

	"diplomacy/apps/backend/internal/judge"
	"github.com/jackc/pgx/v5"
)

type Resolution struct {
	PhaseNumber int                      `json:"phaseNumber"`
	Submissions map[string][]judge.Order `json:"submissions"`
	Orders      []judge.Outcome          `json:"orders"`
	Adjustments map[string]int           `json:"adjustments,omitempty"`
	Winner      string                   `json:"winner,omitempty"`
}

func readUnits(ctx context.Context, tx pgx.Tx, id int64) ([]judge.Unit, error) {
	rows, err := tx.Query(ctx, `SELECT u.id, s.power_id, u.kind, u.location_id, u.retreat_options
 FROM units u JOIN seats s ON (s.game_id,s.id)=(u.game_id,u.seat_id) WHERE u.game_id=$1`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[judge.Unit])
}

// The phase row is locked by Advance. All canonical writes, report, reveal and snapshot
// share its transaction; a judge or storage error leaves resolving retryable.
func (s *Store) adjudicate(ctx context.Context, tx pgx.Tx, id int64, number, year int, kind string) error {
	units, err := readUnits(ctx, tx, id)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT c.province_id,COALESCE(s.power_id,'') FROM supply_centers c
 LEFT JOIN seats s ON (s.game_id,s.id)=(c.game_id,c.controlling_seat_id) WHERE c.game_id=$1`, id)
	if err != nil {
		return err
	}
	centers := map[string]string{}
	var province, power string
	_, err = pgx.ForEachRow(rows, []any{&province, &power}, func() error { centers[province] = power; return nil })
	if err != nil {
		return err
	}
	rows, err = tx.Query(ctx, `SELECT DISTINCT ON (o.seat_id) s.power_id,o.orders FROM order_submissions o
 JOIN seats s ON (s.game_id,s.id)=(o.game_id,o.seat_id)
 WHERE o.game_id=$1 AND o.phase_number=$2 ORDER BY o.seat_id,o.id DESC`, id, number)
	if err != nil {
		return err
	}
	submissions := map[string][]judge.Order{}
	var lines []judge.Order
	_, err = pgx.ForEachRow(rows, []any{&power, &lines}, func() error { submissions[power] = lines; lines = nil; return nil })
	if err != nil {
		return err
	}

	result, err := s.judge.Resolve(kind, year, judge.Position{Units: units, Centers: centers}, submissions)
	if err != nil {
		return err
	}
	// Replacing this small board as a set permits swaps and circular moves without
	// transient occupancy conflicts. Only newly built units allocate fresh IDs.
	if _, err = tx.Exec(ctx, "DELETE FROM units WHERE game_id=$1", id); err != nil {
		return err
	}
	batch := &pgx.Batch{}
	retreatsRequired := false
	for _, u := range result.Units {
		province := s.provinceOf[u.Location]
		if u.ID == 0 {
			batch.Queue(`INSERT INTO units (game_id,seat_id,kind,location_id,province_id)
   SELECT game_id,id,$3,$4,$5 FROM seats WHERE game_id=$1 AND power_id=$2`, id, u.Power, u.Type, u.Location, province)
		} else {
			batch.Queue(`INSERT INTO units (game_id,seat_id,kind,location_id,province_id,id,retreat_options)
   OVERRIDING SYSTEM VALUE SELECT game_id,id,$3,$4,$5,$6,$7 FROM seats WHERE game_id=$1 AND power_id=$2`, id, u.Power, u.Type, u.Location, province, u.ID, u.Retreats)
		}
		retreatsRequired = retreatsRequired || u.Retreats != nil
	}
	for p, owner := range result.Centers {
		if owner != centers[p] {
			batch.Queue(`UPDATE supply_centers SET controlling_seat_id=
  (SELECT id FROM seats WHERE game_id=$1 AND power_id=$3) WHERE game_id=$1 AND province_id=$2`, id, p, owner)
		}
	}
	batch.Queue("UPDATE phases SET retreats_required=$3 WHERE game_id=$1 AND number=$2", id, number, retreatsRequired)
	report := Resolution{PhaseNumber: number, Submissions: submissions, Orders: result.Orders, Adjustments: result.Adjustments}
	// Autumn ownership is final only after any required retreats.
	if kind == "fall_retreats" || (kind == "fall_movement" && !retreatsRequired) {
		counts := map[string]int{}
		for _, owner := range result.Centers {
			if owner != "" {
				counts[owner]++
				if counts[owner] >= s.board.VictoryThreshold {
					report.Winner = owner
				}
			}
		}
	}
	batch.Queue("INSERT INTO phase_results VALUES ($1,$2,$3)", id, number, report)
	return tx.SendBatch(ctx, batch).Close()
}

func latestResult(ctx context.Context, tx pgx.Tx, id int64) (json.RawMessage, error) {
	var result json.RawMessage
	err := tx.QueryRow(ctx, `SELECT (SELECT report FROM phase_results WHERE game_id=$1 ORDER BY phase_number DESC LIMIT 1)`, id).Scan(&result)
	return result, err
}
