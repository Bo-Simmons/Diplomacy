package httpapi

import (
	"context"
	"encoding/json"
	"testing"

	"diplomacy/apps/backend/internal/game"
	"diplomacy/apps/backend/internal/judge"
)

func TestVacantTerritoryRetainsItsLastOccupantUntilRecaptured(t *testing.T) {
	db, _ := newGameTest(t)
	ctx := context.Background()
	store, err := game.NewStore(db)
	if err != nil {
		t.Fatal(err)
	}
	id, err := store.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := store.Admin(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	tokens := map[string]string{}
	for _, seat := range admin.Seats {
		tokens[seat.Power] = seat.Token
	}
	move := func(phase int, power, source, target string) {
		t.Helper()
		order := judge.Order{Source: source, Action: "move", Target: target}
		if err := store.SaveOrders(ctx, id, phase, tokens[power], []judge.Order{order}, true); err != nil {
			t.Fatal(err)
		}
	}
	finish := func(phase int) {
		t.Helper()
		for _, action := range []string{"lock", "start-resolution", "resolve", "open-next"} {
			if err := store.Advance(ctx, id, phase, action); err != nil {
				t.Fatal(err)
			}
		}
	}
	check := func(position json.RawMessage, want string) {
		t.Helper()
		var board struct{ Territory map[string]string }
		if err := json.Unmarshal(position, &board); err != nil {
			t.Fatal(err)
		}
		if got := board.Territory["l_albania"]; got != want {
			t.Fatalf("Albania: got %q, want %q", got, want)
		}
		if _, ok := board.Territory["s_adriatic_sea"]; ok {
			t.Fatal("Sea acquired a land affiliation")
		}
	}
	move(1, "austria", "l_trieste_c1", "l_albania_c1")
	move(1, "italy", "l_naples_c1", "s_ionian_sea_s")
	finish(1)
	move(2, "austria", "l_albania_c1", "s_adriatic_sea_s")
	finish(2)
	seat, err := store.ForSeat(ctx, id, tokens["italy"])
	if err != nil {
		t.Fatal(err)
	}
	check(seat.Board, "austria")
	finish(3) // Winter changes neither occupation nor affiliation here.
	move(4, "italy", "s_ionian_sea_s", "l_albania_c1")
	finish(4)
	seat, err = store.ForSeat(ctx, id, tokens["austria"])
	if err != nil {
		t.Fatal(err)
	}
	check(seat.Board, "italy")
	frozen, err := store.Snapshot(ctx, id, 2)
	if err != nil {
		t.Fatal(err)
	}
	check(frozen, "austria")
}
