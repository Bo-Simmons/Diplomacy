package judge

import (
	"diplomacy/apps/backend/internal/variant"
	"slices"
	"testing"
)

func standard(t *testing.T) *Board {
	t.Helper()
	_, m, err := variant.Load("standard", "standard")
	if err != nil {
		t.Fatal(err)
	}
	return NewBoard(m)
}
func piece(id int64, power, kind, location string) Unit {
	return Unit{ID: id, Power: power, Type: kind, Location: location}
}
func findUnit(t *testing.T, p Position, id int64) Unit {
	t.Helper()
	for _, u := range p.Units {
		if u.ID == id {
			return u
		}
	}
	t.Fatalf("missing unit %d", id)
	return Unit{}
}
func TestSupportedAttackRetreatAndFallCapture(t *testing.T) {
	b := standard(t)
	start := Position{Units: []Unit{piece(1, "france", "army", "l_burgundy_l"), piece(2, "france", "army", "l_picardy_l"), piece(3, "germany", "army", "l_belgium_l")}, Centers: map[string]string{"l_belgium": "germany", "l_holland": ""}}
	result, err := b.Resolve("fall_movement", 1901, start, map[string][]Order{"france": {{Source: "l_burgundy_l", Action: "move", Target: "l_belgium_l"}, {Source: "l_picardy_l", Action: "support_move", Subject: "l_burgundy_l", Target: "l_belgium_l"}}})
	if err != nil {
		t.Fatal(err)
	}
	retreats := findUnit(t, result.Position, 3).Retreats
	if findUnit(t, result.Position, 1).Location != "l_belgium_l" || !slices.Contains(retreats, "l_holland_l") || slices.Contains(retreats, "l_burgundy_l") || result.Centers["l_belgium"] != "germany" {
		t.Fatalf("invalid dislodgement: %+v", result)
	}
	ret, err := b.Resolve("fall_retreats", 1901, result.Position, map[string][]Order{"germany": {{Source: "l_belgium_l", Action: "retreat", Target: "l_holland_l"}}})
	if err != nil {
		t.Fatal(err)
	}
	if u := findUnit(t, ret.Position, 3); u.Location != "l_holland_l" || u.Retreats != nil || ret.Centers["l_holland"] != "germany" || ret.Centers["l_belgium"] != "france" {
		t.Fatalf("invalid retreat: %+v", ret)
	}
}

func TestBurgundySupportChoicesRequireAUnitAndSharedDestination(t *testing.T) {
	units := []Unit{piece(1, "france", "army", "l_burgundy_l"), piece(2, "france", "army", "l_picardy_l"), piece(3, "france", "army", "l_portugal_l")}
	choices, err := standard(t).MoveChoices("fall_movement", 1902, units, "france")
	if err != nil {
		t.Fatal(err)
	}
	burgundy := choices["l_burgundy_l"]
	if !slices.Equal(burgundy["support_move"], []string{"l_picardy_l"}) ||
		!slices.Contains(burgundy["support_move:l_picardy_l"], "l_belgium_l") ||
		slices.Contains(burgundy["support_move:l_picardy_l"], "l_brest_l") {
		t.Fatalf("unexpected support choices: %+v", burgundy)
	}
}

func TestMoveChoicesPreserveCoastsAndPotentialConvoys(t *testing.T) {
	b := standard(t)
	units := []Unit{piece(1, "england", "army", "l_london_l"), piece(2, "france", "fleet", "s_north_sea_s"), piece(3, "england", "fleet", "l_spain_c1")}
	choices, err := b.MoveChoices("spring_movement", 1901, units, "england")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(choices["l_london_l"]["move_via_convoy"], "l_belgium_l") {
		t.Fatalf("missing possible convoy: %+v", choices)
	}
	fleet := choices["l_spain_c1"]["move"]
	if !slices.Contains(fleet, "l_gascony_c1") || slices.Contains(fleet, "l_marseilles_c1") || len(choices) != 2 {
		t.Fatalf("invalid seat or coast options: %+v", choices)
	}
}
func TestConvoyAndSplitCoastBuild(t *testing.T) {
	b := standard(t)
	start := Position{Units: []Unit{piece(1, "england", "army", "l_london_l"), piece(2, "england", "fleet", "s_north_sea_s")}, Centers: map[string]string{"l_belgium": ""}}
	r, err := b.Resolve("fall_movement", 1901, start, map[string][]Order{"england": {{Source: "l_london_l", Action: "move_via_convoy", Target: "l_belgium_l"}, {Source: "s_north_sea_s", Action: "convoy", Subject: "l_london_l", Target: "l_belgium_l"}}})
	if err != nil || findUnit(t, r.Position, 1).Location != "l_belgium_l" || r.Centers["l_belgium"] != "england" || r.Adjustments["england"] != -1 {
		t.Fatalf("convoy: %+v, %v", r, err)
	}
	r, err = b.Resolve("winter_adjustments", 1901, Position{Centers: map[string]string{"l_st_petersburg": "russia"}}, map[string][]Order{"russia": {{Source: "l_st_petersburg_c2", Action: "build_fleet"}}})
	if err != nil || len(r.Units) != 1 || r.Units[0].Location != "l_st_petersburg_c2" || r.Units[0].ID != 0 {
		t.Fatalf("build: %+v, %v", r, err)
	}
}
func TestBounceAndIllegalMoveKeepOriginalUnits(t *testing.T) {
	b := standard(t)
	start := Position{Units: []Unit{piece(1, "france", "army", "l_paris_l"), piece(2, "germany", "army", "l_munich_l"), piece(3, "italy", "army", "l_rome_l")}}
	r, err := b.Resolve("spring_movement", 1901, start, map[string][]Order{"france": {{Source: "l_paris_l", Action: "move", Target: "l_burgundy_l"}}, "germany": {{Source: "l_munich_l", Action: "move", Target: "l_burgundy_l"}}, "italy": {{Source: "l_rome_l", Action: "move", Target: "l_moscow_l"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range start.Units {
		if findUnit(t, r.Position, u.ID).Location != u.Location {
			t.Fatalf("unit moved: %+v", r)
		}
	}
	for _, o := range r.Orders {
		if o.Outcome == "succeeded" || o.Outcome == "" {
			t.Fatalf("missing failure: %+v", o)
		}
	}
}
