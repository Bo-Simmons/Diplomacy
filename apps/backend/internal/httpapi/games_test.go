package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"diplomacy/apps/backend/internal/game"
	"diplomacy/apps/backend/internal/migrations"
	"diplomacy/apps/backend/internal/variant"
	"github.com/jackc/pgx/v5/pgxpool"
)

type testRequest func(method, path, token string, admin bool, want int, out any)

// Each run owns a schema so local operator games survive the integration test.
func newGameTest(t *testing.T) (*pgxpool.Pool, testRequest) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration checks")
	}
	ctx := context.Background()
	control, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(control.Close)
	schema := fmt.Sprintf("opening_test_%d", time.Now().UnixNano())
	if _, err := control.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := control.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	store, err := game.NewStore(db)
	if err != nil {
		t.Fatal(err)
	}
	api := NewServer(ServerConfig{Games: store, Logger: slog.Default()}).Handler
	request := func(method, path, token string, admin bool, want int, out any) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		if admin {
			r.Header.Set("X-Local-Admin", "1")
		}
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		if out != nil {
			decoder := json.NewDecoder(w.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(out); err != nil {
				t.Fatal(err)
			}
		}
	}
	return db, request
}

func TestLocalGameOpening(t *testing.T) {
	db, request := newGameTest(t)
	create := func() string {
		var result struct{ ID int64 }
		request("POST", "/admin/games", "", true, http.StatusCreated, &result)
		return strconv.FormatInt(result.ID, 10)
	}
	request("POST", "/admin/games", "", false, 403, nil)
	first, second := create(), create()
	var view game.AdminView
	request("GET", "/admin/games/"+first, "", true, 200, &view)
	if view.Game.Kind != "spring_movement" || view.Game.Stage != "open_for_input" || view.Game.Year != 1901 || view.Game.PhaseNumber != 1 || len(view.Seats) != 7 || len(view.NeutralCenters) != 12 {
		t.Fatalf("unexpected opening: %+v; %d seats, %d neutral", view.Game, len(view.Seats), len(view.NeutralCenters))
	}
	_, board, err := variant.Load("standard", "standard")
	if err != nil {
		t.Fatal(err)
	}
	for _, seat := range view.Seats {
		var own game.SeatView
		request("GET", "/games/"+first+"/seat", seat.Token, false, 200, &own)
		if own.Seat.ID != seat.ID || own.Game.ID != view.Game.ID || own.Seat.Power != seat.Power {
			t.Fatal("seat scope mismatch")
		}
		var expected *variant.Power
		for i := range board.Powers {
			if board.Powers[i].ID == seat.Power {
				expected = &board.Powers[i]
				break
			}
		}
		if expected == nil || len(own.Seat.Units) != len(expected.StartingUnits) || len(own.Seat.Centers) != len(expected.StartingControl) {
			t.Fatalf("wrong holdings for %s", seat.Power)
		}
		for _, unit := range expected.StartingUnits {
			found := false
			for _, u := range own.Seat.Units {
				if u.ID > 0 && u.Type == unit.Type && u.Location == unit.Location {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s missing %v", seat.Power, unit)
			}
		}
		for _, center := range expected.StartingControl {
			if !slices.Contains(own.Seat.Centers, center) {
				t.Fatalf("%s missing center %s", seat.Power, center)
			}
		}
	}
	token := view.Seats[0].Token
	request("GET", "/games/"+second+"/seat", token, false, 404, nil)
	request("GET", "/games/"+first+"/seat", "", false, 401, nil)
	request("GET", "/admin/games/"+first, token, true, 403, nil)

	// Fail halfway through a new setup. Previously committed games must be the only visible ones.
	if _, err := db.Exec(context.Background(), "ALTER TABLE seats ADD CONSTRAINT fail_new_setup CHECK (power_id <> 'turkey') NOT VALID"); err != nil {
		t.Fatal(err)
	}
	request("POST", "/admin/games", "", true, 500, nil)
	var games []game.Summary
	request("GET", "/admin/games", "", true, 200, &games)
	if len(games) != 2 {
		t.Fatalf("partial game persisted: %d games", len(games))
	}
}
