package httpapi

import (
	"context"
	"diplomacy/apps/backend/internal/game"
	"diplomacy/apps/backend/internal/judge"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestSupportOnlySubmissionCompletesOwnedMove(t *testing.T) {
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
	for _, seat := range admin.Seats {
		if seat.Power != "france" {
			continue
		}
		support := judge.Order{Source: "l_marseilles_l", Action: "support_move", Subject: "l_paris_l", Target: "l_burgundy_l"}
		if err := store.SaveOrders(ctx, id, 1, seat.Token, []judge.Order{support}, true); err != nil {
			t.Fatal(err)
		}
		v, err := store.ForSeat(ctx, id, seat.Token)
		if err != nil {
			t.Fatal(err)
		}
		want := judge.Order{Source: "l_paris_l", Action: "move", Target: "l_burgundy_l"}
		if len(v.Submitted) != 2 || v.Submitted[1] != want {
			t.Fatalf("unexpected submission: %+v", v.Submitted)
		}
		return
	}
	t.Fatal("French seat missing")
}

// A saved revision is private and does not silently replace a submitted set.
func TestLockSelectsLatestSubmissionNotDraft(t *testing.T) {
	db, request := newGameTest(t)
	ctx := context.Background()
	store, err := game.NewStore(db)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewServer(ServerConfig{Games: store, Logger: slog.Default()}).Handler
	id, err := store.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := store.Admin(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	france, germany := "", ""
	for _, s := range admin.Seats {
		switch s.Power {
		case "france":
			france = s.Token
		case "germany":
			germany = s.Token
		}
	}
	path := "/games/" + strconv.FormatInt(id, 10) + "/phases/1/orders/"
	post := func(mode, token, body string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", path+mode, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: status %d: %s", mode, w.Code, w.Body.String())
		}
	}
	hold := `[{"source":"l_paris_l","action":"hold"}]`
	for _, s := range admin.Seats {
		if s.Power == "austria" {
			for _, mode := range []string{"draft", "submit"} {
				post(mode, s.Token, `[{"source":"l_budapest_l","action":"move","target":"s_helgoland_bight_s"}]`, 400)
			}
		}
	}
	move := `[{"source":"l_paris_l","action":"move","target":"l_burgundy_l"}]`
	post("submit", germany, move, 400)
	post("submit", "bad", move, 404)
	post("submit", france, hold, 204)
	post("submit", france, move, 204)
	post("draft", france, hold, 204)
	post("submit", france, `[{"source":"l_paris_l","action":"move","target":"l_moscow_l"}]`, 400)
	private, err := store.ForSeat(ctx, id, france)
	if err != nil || private.Submitted[0].Action != "move" || private.Draft[0].Action != "hold" {
		t.Fatalf("draft/submission: %v", err)
	}
	var original int64
	for _, u := range private.Seat.Units {
		if u.Location == "l_paris_l" {
			original = u.ID
		}
	}
	advance := func(action string) {
		t.Helper()
		request("POST", "/admin/games/"+strconv.FormatInt(id, 10)+"/phases/1/"+action, "", true, 204, nil)
	}
	advance("lock")
	post("submit", france, hold, 409)
	advance("start-resolution")
	other, err := store.ForSeat(ctx, id, germany)
	if err != nil || other.Result != nil || other.Submitted != nil || other.Draft != nil {
		t.Fatalf("leaked private orders: %v", err)
	}
	advance("resolve")
	other, err = store.ForSeat(ctx, id, germany)
	if err != nil {
		t.Fatal(err)
	}
	var report game.Resolution
	if err := json.Unmarshal(other.Result, &report); err != nil || len(report.Orders) != 1 || report.Orders[0].Outcome != "succeeded" || report.Orders[0].Target != "l_burgundy_l" {
		t.Fatalf("reveal: %s, %v", other.Result, err)
	}
	private, err = store.ForSeat(ctx, id, france)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range private.Seat.Units {
		if u.ID == original && u.Location == "l_burgundy_l" {
			// Capture Belgium in autumn; with the Paris home center vacant France can build there.
			advance("open-next")
			play := func(number int, order string) {
				t.Helper()
				path = "/games/" + strconv.FormatInt(id, 10) + "/phases/" + strconv.Itoa(number) + "/orders/"
				post("submit", france, order, 204)
				for _, action := range []string{"lock", "start-resolution", "resolve", "open-next"} {
					request("POST", "/admin/games/"+strconv.FormatInt(id, 10)+"/phases/"+strconv.Itoa(number)+"/"+action, "", true, 204, nil)
				}
			}
			play(2, `[{"source":"l_burgundy_l","action":"move","target":"l_belgium_l"}]`)
			play(3, `[{"source":"l_paris_l","action":"build_army"}]`)
			next, err := store.ForSeat(ctx, id, france)
			if err != nil || next.Game.Year != 1902 || len(next.Seat.Units) != 4 || len(next.Seat.Centers) != 4 {
				t.Fatalf("bad next-year position: %+v, %v", next.Seat, err)
			}
			for _, built := range next.Seat.Units {
				if built.Location == "l_paris_l" && built.ID != original && built.ID > 0 {
					return
				}
			}
			t.Fatal("winter build did not receive a new identity")
		}
	}
	t.Fatal("successful move did not preserve unit identity")
}
