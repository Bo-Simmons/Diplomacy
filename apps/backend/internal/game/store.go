// Package game creates and reads live games from their persisted canonical state.
package game

import (
	"context"
	"fmt"
	"time"

	"diplomacy/apps/backend/internal/variant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	db      *pgxpool.Pool
	ruleset variant.Ruleset
	board   variant.Board
}

func NewStore(db *pgxpool.Pool) (*Store, error) {
	ruleset, board, err := variant.Load("standard", "standard")
	if err != nil {
		return nil, err
	}
	return &Store{db, ruleset, board}, nil
}

func (s *Store) Create(ctx context.Context) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var gameID int64
	err = tx.QueryRow(ctx, `INSERT INTO games (ruleset_id, map_id, current_phase_number)
		VALUES ($1, $2, 1) RETURNING id`, s.ruleset.ID, s.board.ID).Scan(&gameID)
	if err != nil {
		return 0, err
	}
	if err := openPhase(ctx, tx, gameID, 1, s.board.StartYear, s.board.OpeningPhaseKind); err != nil {
		return 0, err
	}

	provinceOf := make(map[string]string)
	for _, p := range s.board.Provinces {
		for _, location := range p.Locations {
			provinceOf[location.ID] = p.ID
		}
	}
	owners := make(map[string]int64)
	batch := &pgx.Batch{}
	for _, power := range s.board.Powers {
		var seatID int64
		err := tx.QueryRow(ctx, `INSERT INTO seats (game_id, power_id, power_name)
			VALUES ($1, $2, $3) RETURNING id`, gameID, power.ID, power.Name).Scan(&seatID)
		if err != nil {
			return 0, err
		}
		for _, center := range power.StartingControl {
			owners[center] = seatID
		}
		for _, unit := range power.StartingUnits {
			batch.Queue(`INSERT INTO units (game_id, seat_id, kind, location_id, province_id)
				VALUES ($1,$2,$3,$4,$5)`, gameID, seatID, unit.Type, unit.Location, provinceOf[unit.Location])
		}
	}
	// Neutral centers have an explicit row with a null controller.
	for _, p := range s.board.Provinces {
		if p.SupplyCenter {
			var controller *int64
			if owner, ok := owners[p.ID]; ok {
				controller = &owner
			}
			batch.Queue(`INSERT INTO supply_centers (game_id, province_id, controlling_seat_id)
				VALUES ($1,$2,$3)`, gameID, p.ID, controller)
		}
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return 0, fmt.Errorf("store opening position: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return gameID, nil
}

type Summary struct {
	ID          int64     `json:"id"`
	Ruleset     string    `json:"ruleset"`
	Map         string    `json:"map"`
	CreatedAt   time.Time `json:"createdAt"`
	PhaseNumber int       `json:"phaseNumber"`
	Year        int       `json:"year"`
	Kind        string    `json:"kind"`
	Stage       Stage     `json:"stage"`
}

const currentGame = `SELECT g.id, g.ruleset_id, g.map_id, g.created_at, p.number, p.year, p.kind, p.stage
	FROM games g JOIN phases p ON (p.game_id, p.number) = (g.id, g.current_phase_number)`

func (s *Store) List(ctx context.Context) ([]Summary, error) {
	rows, err := s.db.Query(ctx, currentGame+" ORDER BY g.id DESC")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Summary])
}

type Unit struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Location string `json:"location"`
}

type Seat struct {
	ID      int64    `json:"id"`
	Power   string   `json:"power"`
	Name    string   `json:"name"`
	Units   []Unit   `json:"units"`
	Centers []string `json:"centers"`
}

type AdminSeat struct {
	Seat
	Token string `json:"token"`
}

type AdminView struct {
	Game           Summary     `json:"game"`
	Seats          []AdminSeat `json:"seats"`
	NeutralCenters []string    `json:"neutralCenters"`
	Events         []Event     `json:"events"`
}

type SeatView struct {
	Game Summary `json:"game"`
	Seat Seat    `json:"seat"`
}

const seatColumns = `s.id, s.power_id, s.power_name,
	COALESCE((SELECT jsonb_agg(jsonb_build_object('id', u.id, 'type', u.kind, 'location', u.location_id) ORDER BY u.location_id)
		FROM units u WHERE (u.game_id,u.seat_id) = (s.game_id,s.id)), '[]'::jsonb),
	ARRAY(SELECT c.province_id FROM supply_centers c WHERE (c.game_id,c.controlling_seat_id) = (s.game_id,s.id) ORDER BY c.province_id)`

type rowReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func summary(ctx context.Context, db rowReader, id int64) (Summary, error) {
	var g Summary
	err := db.QueryRow(ctx, currentGame+" WHERE g.id=$1", id).Scan(&g.ID, &g.Ruleset, &g.Map, &g.CreatedAt, &g.PhaseNumber, &g.Year, &g.Kind, &g.Stage)
	return g, err
}

func (s *Store) Admin(ctx context.Context, id int64) (AdminView, error) {
	var view AdminView
	// Show a board, phase and chronology from the same committed transition.
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return view, err
	}
	defer tx.Rollback(ctx)
	view.Game, err = summary(ctx, tx, id)
	if err != nil {
		return view, err
	}
	rows, err := tx.Query(ctx, "SELECT "+seatColumns+", s.dev_token::text FROM seats s WHERE s.game_id=$1 ORDER BY s.power_name", id)
	if err != nil {
		return view, err
	}
	view.Seats, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (AdminSeat, error) {
		var seat AdminSeat
		err := row.Scan(&seat.ID, &seat.Power, &seat.Name, &seat.Units, &seat.Centers, &seat.Token)
		return seat, err
	})
	if err != nil {
		return view, err
	}
	rows, err = tx.Query(ctx, "SELECT province_id FROM supply_centers WHERE game_id=$1 AND controlling_seat_id IS NULL ORDER BY province_id", id)
	if err != nil {
		return view, err
	}
	view.NeutralCenters, err = pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return view, err
	}
	view.Events, err = readEvents(ctx, tx, id)
	return view, err
}

func (s *Store) ForSeat(ctx context.Context, gameID int64, token string) (SeatView, error) {
	var view SeatView
	seat := &view.Seat
	// Resolve the grant inside the requested game before returning any participant data.
	err := s.db.QueryRow(ctx, "SELECT "+seatColumns+" FROM seats s WHERE s.game_id=$1 AND s.dev_token::text=$2", gameID, token).
		Scan(&seat.ID, &seat.Power, &seat.Name, &seat.Units, &seat.Centers)
	if err != nil {
		return view, err
	}
	view.Game, err = summary(ctx, s.db, gameID)
	return view, err
}
