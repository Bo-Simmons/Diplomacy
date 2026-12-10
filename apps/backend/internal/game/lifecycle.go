package game

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Stage string

const (
	openForInput     Stage = "open_for_input"
	inputLocked      Stage = "input_locked"
	resolving        Stage = "resolving"
	resolvedRevealed Stage = "resolved_revealed"
	closed           Stage = "closed"
)

var ErrPhaseConflict = errors.New("phase has changed or action is not allowed at this stage")

// Commands name the intended change, so retrying a request cannot advance a second stage.
var stageTransitions = map[Stage]struct {
	action string
	next   Stage
}{
	openForInput:     {"lock", inputLocked},
	inputLocked:      {"start-resolution", resolving},
	resolving:        {"resolve", resolvedRevealed},
	resolvedRevealed: {"open-next", closed},
}

func openPhase(ctx context.Context, tx pgx.Tx, gameID int64, number, year int, kind string) error {
	_, err := tx.Exec(ctx, `INSERT INTO phases (game_id, number, year, kind, stage)
		VALUES ($1, $2, $3, $4, $5)`, gameID, number, year, kind, openForInput)
	if err != nil {
		return err
	}
	return recordStage(ctx, tx, gameID, number, openForInput)
}

func recordStage(ctx context.Context, tx pgx.Tx, gameID int64, number int, stage Stage) error {
	_, err := tx.Exec(ctx, `INSERT INTO game_events (game_id, phase_number, kind)
		VALUES ($1, $2, $3)`, gameID, number, "phase."+string(stage))
	return err
}

func (s *Store) Advance(ctx context.Context, gameID int64, number int, action string) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var stage Stage
		var kind string
		var year int
		var retreatsRequired bool
		// Serialize commands against this phase. All earlier phases are closed and have no transitions.
		err := tx.QueryRow(ctx, `SELECT stage, kind, year, retreats_required FROM phases
			WHERE game_id=$1 AND number=$2 FOR UPDATE`, gameID, number).Scan(&stage, &kind, &year, &retreatsRequired)
		if err != nil {
			return err
		}
		transition, ok := stageTransitions[stage]
		if !ok || transition.action != action {
			return ErrPhaseConflict
		}
		if _, err := tx.Exec(ctx, "UPDATE phases SET stage=$3 WHERE game_id=$1 AND number=$2", gameID, number, transition.next); err != nil {
			return err
		}
		if err := recordStage(ctx, tx, gameID, number, transition.next); err != nil {
			return err
		}
		switch transition.next {
		case resolvedRevealed:
			if err := s.adjudicate(ctx, tx, gameID, number, year, kind); err != nil {
				return err
			}
			return freezePosition(ctx, tx, gameID, number)
		case closed:
			var won bool
			if err := tx.QueryRow(ctx, "SELECT report ? 'winner' FROM phase_results WHERE game_id=$1 AND phase_number=$2", gameID, number).Scan(&won); err != nil {
				return err
			}
			if won {
				return ErrPhaseConflict
			}
			nextKind, nextYear, err := s.ruleset.NextPhase(kind, year, retreatsRequired)
			if err != nil {
				return err
			}
			if err := openPhase(ctx, tx, gameID, number+1, nextYear, nextKind); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, "UPDATE games SET current_phase_number=$2 WHERE id=$1", gameID, number+1)
			return err
		}
		return nil
	})
}
