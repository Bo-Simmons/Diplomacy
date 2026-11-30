package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"testing"

	"diplomacy/apps/backend/internal/game"
)

func TestRevealAndCloseBoundaries(t *testing.T) {
	db, request := newGameTest(t)
	ctx := context.Background()
	var created struct{ ID int64 }
	request("POST", "/admin/games", "", true, 201, &created)
	path := "/admin/games/" + strconv.FormatInt(created.ID, 10)
	phase := path + "/phases/1/"
	admin := func() game.AdminView {
		var view game.AdminView
		request("GET", path, "", true, 200, &view)
		return view
	}
	advance := func(action string, want int) { request("POST", phase+action, "", true, want, nil) }
	view := admin()
	token := view.Seats[0].Token
	request("POST", phase+"lock", token, true, 403, nil)
	request("GET", phase+"snapshot", token, true, 403, nil)
	advance("open-next", 409)
	advance("lock", 204)
	advance("lock", 409)
	advance("start-resolution", 204)
	request("GET", phase+"snapshot", "", true, 404, nil)

	// A failed freeze must not publish a reveal event or leave the phase revealed.
	if _, err := db.Exec(ctx, "ALTER TABLE phase_snapshots ADD CONSTRAINT fail_freeze CHECK (false)"); err != nil {
		t.Fatal(err)
	}
	advance("reveal-unchanged", 500)
	if view := admin(); view.Game.Stage != "resolving" || len(view.Events) != 3 {
		t.Fatalf("partial reveal: %s, %d events", view.Game.Stage, len(view.Events))
	}
	if _, err := db.Exec(ctx, "ALTER TABLE phase_snapshots DROP CONSTRAINT fail_freeze"); err != nil {
		t.Fatal(err)
	}
	advance("reveal-unchanged", 204)
	advance("reveal-unchanged", 409)
	view = admin()
	if view.Game.PhaseNumber != 1 || view.Game.Stage != "resolved_revealed" {
		t.Fatalf("reveal moved the current phase: %+v", view.Game)
	}
	var frozen json.RawMessage
	request("GET", phase+"snapshot", "", true, 200, &frozen)
	type snapshotUnit struct {
		ID, SeatID     int64
		Type, Location string
	}
	var position struct {
		Units   []snapshotUnit
		Centers []struct {
			Province string
			SeatID   *int64
		}
	}
	if err := json.Unmarshal(frozen, &position); err != nil || len(position.Units) != 22 || len(position.Centers) != 34 {
		t.Fatalf("bad snapshot: %v (%d units, %d centers)", err, len(position.Units), len(position.Centers))
	}
	for _, seat := range view.Seats {
		if bytes.Contains(frozen, []byte(seat.Token)) {
			t.Fatal("snapshot contains seat token")
		}
		for _, unit := range seat.Units {
			if !slices.Contains(position.Units, snapshotUnit{unit.ID, seat.ID, unit.Type, unit.Location}) {
				t.Fatalf("snapshot lost unit %d", unit.ID)
			}
		}
	}

	store, err := game.NewStore(db)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- store.Advance(ctx, created.ID, 1, "open-next") }()
	}
	var successes, conflicts int
	for range 2 {
		switch err := <-results; {
		case err == nil:
			successes++
		case errors.Is(err, game.ErrPhaseConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("duplicate open: %d successes, %d conflicts", successes, conflicts)
	}
	view = admin()
	if view.Game.Kind != "fall_movement" || view.Game.PhaseNumber != 2 || view.Game.Stage != "open_for_input" {
		t.Fatalf("unexpected next phase: %+v", view.Game)
	}
	var storedStage string
	if err := db.QueryRow(ctx, "SELECT stage FROM phases WHERE game_id=$1 AND number=1", created.ID).Scan(&storedStage); err != nil || storedStage != "closed" {
		t.Fatalf("previous phase: %q, %v", storedStage, err)
	}
	want := []string{"phase.open_for_input", "phase.input_locked", "phase.resolving", "phase.resolved_revealed", "phase.closed", "phase.open_for_input"}
	var kinds []string
	for _, event := range view.Events {
		kinds = append(kinds, event.Kind)
	}
	if !slices.Equal(kinds, want) || view.Events[5].PhaseNumber != 2 {
		t.Fatalf("event chronology: %+v", view.Events)
	}
	request("GET", path+"/phases/2/snapshot", "", true, 404, nil)

	// Change live control in this isolated test schema, then read the historical checkpoint again.
	if _, err := db.Exec(ctx, "UPDATE supply_centers SET controlling_seat_id=NULL WHERE game_id=$1", created.ID); err != nil {
		t.Fatal(err)
	}
	var historical json.RawMessage
	request("GET", phase+"snapshot", "", true, 200, &historical)
	if !bytes.Equal(frozen, historical) {
		t.Fatal("snapshot changed with live supply-center control")
	}
}
