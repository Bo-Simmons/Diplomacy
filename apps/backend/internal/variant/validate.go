package variant

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type member struct {
	province string
	kind     string
}

var coastSuffix = regexp.MustCompile(`^c[1-9][0-9]*$`)

func (board Board) validate(ruleset Ruleset) error {
	if board.StartYear < 1 || !slices.Contains(ruleset.PhaseKinds, board.OpeningPhaseKind) {
		return fmt.Errorf("invalid opening phase %d %q", board.StartYear, board.OpeningPhaseKind)
	}
	if board.Name == "" || len(board.Powers) == 0 {
		return fmt.Errorf("map requires a name and powers")
	}
	places := make(map[string]bool)
	centers := make(map[string]bool)
	locations := make(map[string]member)
	for _, province := range board.Provinces {
		if !canonicalID.MatchString(province.ID) || province.Name == "" || places[province.ID] {
			return fmt.Errorf("invalid or duplicate province %q", province.ID)
		}
		places[province.ID] = true
		if province.SupplyCenter {
			centers[province.ID] = true
		}
		if err := province.indexLocations(locations); err != nil {
			return err
		}
	}
	if board.VictoryThreshold < 1 || board.VictoryThreshold > len(centers) {
		return fmt.Errorf("victory threshold %d outside supply center count %d", board.VictoryThreshold, len(centers))
	}
	for _, feature := range board.Features {
		if !canonicalID.MatchString(feature.ID) || feature.Name == "" || places[feature.ID] || locations[feature.ID].kind != "" {
			return fmt.Errorf("invalid or conflicting map feature %q", feature.ID)
		}
		places[feature.ID] = true
	}
	if err := validateGraph("land", board.LandAdjacency, locations); err != nil {
		return err
	}
	if err := validateGraph("fleet", board.FleetAdjacency, locations); err != nil {
		return err
	}
	return board.validateSetup(ruleset, centers, locations)
}

func (p Province) indexLocations(index map[string]member) error {
	prefix := "l_"
	if p.Type == "sea" {
		prefix = "s_"
	}
	if !strings.HasPrefix(p.ID, prefix) {
		return fmt.Errorf("province %q of type %q requires prefix %s", p.ID, p.Type, prefix)
	}
	var land, coast, sea int
	for _, location := range p.Locations {
		suffix, belongs := strings.CutPrefix(location.ID, p.ID+"_")
		if !belongs || index[location.ID].kind != "" {
			return fmt.Errorf("misnamed or duplicate location %q in %s", location.ID, p.ID)
		}
		switch {
		case location.Type == "land" && suffix == "l":
			land++
		case location.Type == "sea" && suffix == "s":
			sea++
		case location.Type == "coast" && coastSuffix.MatchString(suffix):
			coast++
		default:
			return fmt.Errorf("location %q has invalid type or suffix for %q", location.ID, location.Type)
		}
		index[location.ID] = member{province: p.ID, kind: location.Type}
	}
	switch {
	case p.Type == "inland" && land == 1 && coast == 0 && sea == 0:
	case p.Type == "coastal" && land == 1 && coast >= 1 && sea == 0:
	case p.Type == "sea" && land == 0 && coast == 0 && sea == 1:
	default:
		return fmt.Errorf("%s: %s province has %d land, %d coast and %d sea locations", p.ID, p.Type, land, coast, sea)
	}
	return nil
}

func validateGraph(graph string, rows []Connections, locations map[string]member) error {
	if rows == nil {
		return fmt.Errorf("missing %s adjacency", graph)
	}
	allowed := func(kind string) bool {
		if graph == "land" {
			return kind == "land"
		}
		return kind == "coast" || kind == "sea"
	}
	sources := make(map[string]bool)
	for _, row := range rows {
		from := locations[row.From]
		if !allowed(from.kind) || sources[row.From] {
			return fmt.Errorf("%s adjacency: invalid or duplicate source %q", graph, row.From)
		}
		sources[row.From] = true
		neighbors := make(map[string]bool, len(row.To))
		for _, id := range row.To {
			to := locations[id]
			if !allowed(to.kind) || from.province == to.province || neighbors[id] {
				return fmt.Errorf("%s adjacency: invalid or duplicate edge %s -> %s", graph, row.From, id)
			}
			neighbors[id] = true
		}
	}
	return nil
}

func (board Board) validateSetup(ruleset Ruleset, centers map[string]bool, locations map[string]member) error {
	powers := make(map[string]bool)
	controlled := make(map[string]bool)
	occupied := make(map[string]bool)
	for _, power := range board.Powers {
		if !canonicalID.MatchString(power.ID) || power.Name == "" || powers[power.ID] {
			return fmt.Errorf("invalid or duplicate power %q", power.ID)
		}
		powers[power.ID] = true
		homes := make(map[string]bool)
		for _, id := range power.HomeCenters {
			if !centers[id] || homes[id] {
				return fmt.Errorf("%s: invalid or duplicate home center %q", power.ID, id)
			}
			homes[id] = true
		}
		for _, id := range power.StartingControl {
			if !centers[id] || controlled[id] {
				return fmt.Errorf("%s: invalid or duplicate starting control %q", power.ID, id)
			}
			controlled[id] = true
		}
		for _, unit := range power.StartingUnits {
			location := locations[unit.Location]
			army := unit.Type == "army" && location.kind == "land"
			fleet := unit.Type == "fleet" && (location.kind == "coast" || location.kind == "sea")
			if !slices.Contains(ruleset.UnitTypes, unit.Type) || !(army || fleet) {
				return fmt.Errorf("%s: invalid starting %s at %q", power.ID, unit.Type, unit.Location)
			}
			// All coasts and the land location share a province's single occupancy slot.
			if occupied[location.province] {
				return fmt.Errorf("multiple starting units in %s", location.province)
			}
			occupied[location.province] = true
		}
	}
	return nil
}
