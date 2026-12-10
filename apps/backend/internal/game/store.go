// Package game creates and reads live games from their persisted canonical state.
package game

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"diplomacy/apps/backend/internal/judge"
	"diplomacy/apps/backend/internal/variant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	db      *pgxpool.Pool
	ruleset variant.Ruleset
	board   variant.Board
	judge   interface {
		Resolve(string, int, judge.Position, map[string][]judge.Order) (judge.Result, error)
		MoveChoices(string, int, []judge.Unit, string) (judge.MoveChoices, error)
	}
	provinceOf map[string]string
	locations  []string
}

func NewStore(db *pgxpool.Pool) (*Store, error) {
	ruleset, board, err := variant.Load("standard", "standard")
	if err != nil {
		return nil, err
	}
	store := &Store{db: db, ruleset: ruleset, board: board, judge: judge.NewBoard(board), provinceOf: map[string]string{}}
	for _, p := range board.Provinces {
		for _, l := range p.Locations {
			store.provinceOf[l.ID] = p.ID
			store.locations = append(store.locations, l.ID)
		}
	}
	return store, nil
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
				VALUES ($1,$2,$3,$4,$5)`, gameID, seatID, unit.Type, unit.Location, s.provinceOf[unit.Location])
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
	ID       int64    `json:"id"`
	Type     string   `json:"type"`
	Location string   `json:"location"`
	Retreats []string `json:"retreats,omitempty"`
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
	Token     string `json:"token"`
	Submitted bool   `json:"submitted"`
}

type AdminView struct {
	Board          json.RawMessage `json:"board"`
	Game           Summary         `json:"game"`
	Seats          []AdminSeat     `json:"seats"`
	NeutralCenters []string        `json:"neutralCenters"`
	Events         []Event         `json:"events"`
	Result         json.RawMessage `json:"result,omitempty"`
}

type SeatView struct {
	Board       json.RawMessage   `json:"board"`
	MoveChoices judge.MoveChoices `json:"moveChoices,omitempty"`
	Game        Summary           `json:"game"`
	Seat        Seat              `json:"seat"`
	Locations   []string          `json:"locations"`
	BuildSites  []string          `json:"buildSites"`
	Draft       []judge.Order     `json:"draft"`
	Submitted   []judge.Order     `json:"submitted"`
	Result      json.RawMessage   `json:"result,omitempty"`
}

const seatColumns = `s.id, s.power_id, s.power_name,
	COALESCE((SELECT jsonb_agg(jsonb_build_object('id', u.id, 'type', u.kind, 'location', u.location_id,'retreats',u.retreat_options) ORDER BY u.location_id)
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
	rows, err := tx.Query(ctx, "SELECT "+seatColumns+`, s.dev_token::text, EXISTS(SELECT 1 FROM order_submissions o
	WHERE (o.game_id,o.phase_number,o.seat_id)=(s.game_id,$2,s.id)) FROM seats s WHERE s.game_id=$1 ORDER BY s.power_name`, id, view.Game.PhaseNumber)
	if err != nil {
		return view, err
	}
	view.Seats, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (AdminSeat, error) {
		var seat AdminSeat
		err := row.Scan(&seat.ID, &seat.Power, &seat.Name, &seat.Units, &seat.Centers, &seat.Token, &seat.Submitted)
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
	if err == nil {
		view.Board, err = publicBoard(ctx, tx, id)
	}
	if err == nil {
		view.Result, err = latestResult(ctx, tx, id)
	}
	return view, err
}

func (s *Store) ForSeat(ctx context.Context, gameID int64, token string) (SeatView, error) {
	var view SeatView
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return view, err
	}
	defer tx.Rollback(ctx)
	seat := &view.Seat
	// Resolve the grant inside the requested game before returning any participant data.
	err = tx.QueryRow(ctx, "SELECT "+seatColumns+" FROM seats s WHERE s.game_id=$1 AND s.dev_token::text=$2", gameID, token).
		Scan(&seat.ID, &seat.Power, &seat.Name, &seat.Units, &seat.Centers)
	if err != nil {
		return view, err
	}
	view.Game, err = summary(ctx, tx, gameID)
	if err != nil {
		return view, err
	}
	view.Locations = s.locations
	view.Board, err = publicBoard(ctx, tx, gameID)
	if err != nil {
		return view, err
	}
	if view.Game.Stage == openForInput && strings.HasSuffix(view.Game.Kind, "_movement") {
		view.MoveChoices, err = s.moveChoices(ctx, tx, gameID, view.Game.Kind, view.Game.Year, seat.Power)
		if err != nil {
			return view, err
		}
	}
	view.BuildSites = s.buildSites(*seat)
	err = tx.QueryRow(ctx, `SELECT (SELECT orders FROM order_drafts WHERE (game_id,phase_number,seat_id)=($1,$2,$3)),
	(SELECT orders FROM order_submissions WHERE (game_id,phase_number,seat_id)=($1,$2,$3) ORDER BY id DESC LIMIT 1)`,
		gameID, view.Game.PhaseNumber, seat.ID).Scan(&view.Draft, &view.Submitted)
	if err == nil {
		view.Result, err = latestResult(ctx, tx, gameID)
	}
	return view, err
}
