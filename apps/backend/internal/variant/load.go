// Package variant loads authored reference data for a ruleset and one of its maps.
package variant

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
)

//go:embed data/*/ruleset.json data/*/maps/*.json
var definitions embed.FS

var canonicalID = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

type Ruleset struct {
	ID, Name        string
	Maps, UnitTypes []string
	PhaseCycle      []CycleStep
}

type Board struct {
	ID, Name                      string
	StartYear                     int
	OpeningPhaseKind              string
	VictoryThreshold              int
	Powers                        []Power
	Features                      []Feature
	Provinces                     []Province
	LandAdjacency, FleetAdjacency []Connections
}

type Power struct {
	ID, Name                     string
	HomeCenters, StartingControl []string
	StartingUnits                []StartingUnit
}

type StartingUnit struct {
	Type, Location string
}

type Feature struct {
	ID, Name string
}

type Province struct {
	ID, Name, Type string
	SupplyCenter   bool
	Locations      []Location
}

type Location struct {
	ID, Type, Label string
}

// Connections describes outgoing movement edges from one board location.
type Connections struct {
	From string
	To   []string
}

func Load(rulesetID, mapID string) (Ruleset, Board, error) {
	var ruleset Ruleset
	var board Board
	if !canonicalID.MatchString(rulesetID) || !canonicalID.MatchString(mapID) {
		return ruleset, board, fmt.Errorf("invalid ruleset or map id: %q/%q", rulesetID, mapID)
	}

	root := "data/" + rulesetID
	if err := readDefinition(root+"/ruleset.json", &ruleset); err != nil {
		return Ruleset{}, Board{}, err
	}
	if ruleset.ID != rulesetID || ruleset.Name == "" {
		return Ruleset{}, Board{}, fmt.Errorf("invalid identity in ruleset %q", rulesetID)
	}
	for _, vocabulary := range [][]string{ruleset.Maps, ruleset.UnitTypes} {
		seen := make(map[string]bool)
		if len(vocabulary) == 0 {
			return Ruleset{}, Board{}, fmt.Errorf("ruleset %q requires maps and unit types", rulesetID)
		}
		for _, id := range vocabulary {
			if !canonicalID.MatchString(id) || seen[id] {
				return Ruleset{}, Board{}, fmt.Errorf("ruleset %q: invalid or duplicate id %q", rulesetID, id)
			}
			seen[id] = true
		}
	}
	if err := ruleset.validateCycle(); err != nil {
		return Ruleset{}, Board{}, err
	}
	if !slices.Contains(ruleset.Maps, mapID) {
		return Ruleset{}, Board{}, fmt.Errorf("ruleset %q has no map %q", rulesetID, mapID)
	}
	if err := readDefinition(root+"/maps/"+mapID+".json", &board); err != nil {
		return Ruleset{}, Board{}, err
	}
	if board.ID != mapID {
		return Ruleset{}, Board{}, fmt.Errorf("expected map %q, found %q", mapID, board.ID)
	}
	if err := board.validate(ruleset); err != nil {
		return Ruleset{}, Board{}, fmt.Errorf("%s/%s: %w", rulesetID, mapID, err)
	}
	return ruleset, board, nil
}

func readDefinition(path string, target any) error {
	data, err := definitions.ReadFile(path)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return fmt.Errorf("%s: unexpected trailing content", path)
	}
	return nil
}
