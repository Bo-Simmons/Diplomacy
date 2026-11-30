package variant

import (
	"slices"
	"strings"
	"testing"
)

func standard(t *testing.T) (Ruleset, Board) {
	t.Helper()
	ruleset, board, err := Load("standard", "standard")
	if err != nil {
		t.Fatal(err)
	}
	return ruleset, board
}

func TestStandardOpeningPosition(t *testing.T) {
	ruleset, board := standard(t)
	if !slices.Equal(ruleset.PhaseKinds, []string{"spring_movement", "spring_retreats", "fall_movement", "fall_retreats", "winter_adjustments"}) {
		t.Fatalf("standard phase kinds: %v", ruleset.PhaseKinds)
	}
	var locations, centers, units, homes, controlled int
	for _, p := range board.Provinces {
		locations += len(p.Locations)
		if p.SupplyCenter {
			centers++
		}
	}
	var russianSouthCoastFleet bool
	for _, power := range board.Powers {
		homes += len(power.HomeCenters)
		controlled += len(power.StartingControl)
		units += len(power.StartingUnits)
		if power.ID == "russia" {
			russianSouthCoastFleet = slices.Contains(power.StartingUnits, StartingUnit{"fleet", "l_st_petersburg_c2"})
		}
	}
	if len(board.Provinces) != 75 || locations != 120 || centers != 34 || board.VictoryThreshold != 18 {
		t.Errorf("board: %d provinces, %d locations, %d centers, victory at %d", len(board.Provinces), locations, centers, board.VictoryThreshold)
	}
	if len(board.Powers) != 7 || homes != 22 || controlled != 22 || units != 22 || !russianSouthCoastFleet {
		t.Errorf("setup: %d powers, %d homes, %d controlled centers, %d units, south coast fleet %t", len(board.Powers), homes, controlled, units, russianSouthCoastFleet)
	}
	for _, feature := range []Feature{{"switzerland", "Switzerland"}, {"corsica", "Corsica"}} {
		if !slices.Contains(board.Features, feature) {
			t.Errorf("missing map feature %s", feature.ID)
		}
	}
}

func TestStandardMovementGraphs(t *testing.T) {
	_, board := standard(t)
	// Symmetry is a property of the standard map. The loader preserves authored directions.
	index := func(graph []Connections, wantEdges int) map[string][]string {
		neighbors := make(map[string][]string)
		var edges int
		for _, row := range graph {
			neighbors[row.From] = row.To
			edges += len(row.To)
		}
		if edges != wantEdges {
			t.Errorf("got %d directed edges, want %d", edges, wantEdges)
		}
		for from, destinations := range neighbors {
			for _, to := range destinations {
				if !slices.Contains(neighbors[to], from) {
					t.Errorf("missing reverse edge %s -> %s", to, from)
				}
			}
		}
		return neighbors
	}
	land := index(board.LandAdjacency, 222)
	fleet := index(board.FleetAdjacency, 282)
	for id, want := range map[string][]string{
		"l_spain_c1":         {"l_gascony_c1", "l_portugal_c1", "s_mid_atlantic_ocean_s"},
		"l_spain_c2":         {"l_marseilles_c1", "l_portugal_c1", "s_gulf_of_lyon_s", "s_mid_atlantic_ocean_s", "s_western_mediterranean_s"},
		"l_bulgaria_c1":      {"l_constantinople_c1", "l_rumania_c1", "s_black_sea_s"},
		"l_bulgaria_c2":      {"l_constantinople_c1", "l_greece_c1", "s_aegean_sea_s"},
		"l_st_petersburg_c1": {"l_norway_c1", "s_barents_sea_s"},
		"l_st_petersburg_c2": {"l_finland_c1", "l_livonia_c1", "s_gulf_of_bothnia_s"},
	} {
		got := slices.Clone(fleet[id])
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s fleet neighbors: got %v, want %v", id, got, want)
		}
	}
	if !slices.Contains(land["l_denmark_l"], "l_sweden_l") || !slices.Contains(fleet["l_denmark_c1"], "l_sweden_c1") {
		t.Error("Denmark and Sweden share both land and fleet borders")
	}
	if !slices.Contains(land["l_edinburgh_l"], "l_liverpool_l") || slices.Contains(fleet["l_edinburgh_c1"], "l_liverpool_c1") {
		t.Error("Edinburgh and Liverpool share only a land border")
	}
}

func TestInvalidMapData(t *testing.T) {
	for _, tc := range []struct {
		name, diagnostic string
		change           func(*Board)
	}{
		{"membership is not movement", "invalid or duplicate edge", func(b *Board) {
			b.FleetAdjacency = append([]Connections{{"l_spain_c1", []string{"l_spain_c2"}}}, b.FleetAdjacency...)
		}},
		{"fleet cannot enter land", "invalid or duplicate edge", func(b *Board) { b.FleetAdjacency[0].To = []string{"l_portugal_l"} }},
		{"army cannot enter sea", "invalid or duplicate edge", func(b *Board) { b.LandAdjacency[0].To = []string{"s_north_sea_s"} }},
		{"feature cannot be a destination", "invalid or duplicate edge", func(b *Board) { b.LandAdjacency[0].To = []string{"switzerland"} }},
		{"two coasts share a province slot", "multiple starting units in l_spain", func(b *Board) {
			b.Powers[0].StartingUnits = append(b.Powers[0].StartingUnits, StartingUnit{"fleet", "l_spain_c1"}, StartingUnit{"fleet", "l_spain_c2"})
		}},
		{"land and coast share a province slot", "multiple starting units in l_spain", func(b *Board) {
			b.Powers[0].StartingUnits = append(b.Powers[0].StartingUnits, StartingUnit{"army", "l_spain_l"}, StartingUnit{"fleet", "l_spain_c1"})
		}},
		{"unit requires a location", "invalid starting", func(b *Board) { b.Powers[0].StartingUnits[0].Location = "l_spain" }},
		{"home must be a center", "home center", func(b *Board) { b.Powers[0].HomeCenters[0] = "l_albania" }},
		{"control has one owner", "starting control", func(b *Board) { b.Powers[0].StartingControl = b.Powers[1].StartingControl }},
		{"feature cannot also be a province", "map feature", func(b *Board) { b.Features[0].ID = b.Provinces[0].ID }},
		{"coast needs its land location", "locations", func(b *Board) { b.Provinces[0].Locations = []Location{{ID: b.Provinces[0].ID + "_c1", Type: "coast"}} }},
		{"location IDs unique within province", "duplicate location", func(b *Board) { p := &b.Provinces[0]; p.Locations = append(p.Locations, p.Locations[0]) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ruleset, board := standard(t)
			tc.change(&board)
			err := board.validate(ruleset)
			if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("expected error containing %q, got %v", tc.diagnostic, err)
			}
		})
	}
}

func TestHomeCentersAndStartingControlAreIndependent(t *testing.T) {
	ruleset, board := standard(t)
	board.Powers[0].StartingControl, board.Powers[1].StartingControl = board.Powers[1].StartingControl, board.Powers[0].StartingControl
	if err := board.validate(ruleset); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRejectsMapOutsideRuleset(t *testing.T) {
	if _, _, err := Load("standard", "unknown"); err == nil {
		t.Fatal("accepted unknown map")
	}
}
