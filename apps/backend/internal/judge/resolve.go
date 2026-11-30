package judge

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/zond/godip"
	"github.com/zond/godip/orders"
	"github.com/zond/godip/state"
	"github.com/zond/godip/variants/classical"
)

type Order struct {
	Source  string `json:"source"`
	Action  string `json:"action"`
	Subject string `json:"subject,omitempty"`
	Target  string `json:"target,omitempty"`
}

type Unit struct {
	ID                    int64
	Power, Type, Location string
	Retreats              []string // nil for an occupying unit; otherwise the legal destinations after dislodgement.
}
type Position struct {
	Units   []Unit
	Centers map[string]string // Includes uncontrolled centers with an empty power.
}
type Outcome struct {
	Order
	Power   string `json:"power"`
	Outcome string `json:"outcome"`
}
type Result struct {
	Position
	Orders      []Outcome
	Adjustments map[string]int
}

var phases = map[string]struct {
	season godip.Season
	kind   godip.PhaseType
}{
	"spring_movement": {godip.Spring, godip.Movement}, "spring_retreats": {godip.Spring, godip.Retreat},
	"fall_movement": {godip.Fall, godip.Movement}, "fall_retreats": {godip.Fall, godip.Retreat},
	"winter_adjustments": {godip.Fall, godip.Adjustment},
}

func (b *Board) command(o Order, priority int) godip.Adjudicator {
	src, sub, dst := b.places[o.Source].node, b.places[o.Subject].node, b.places[o.Target].node
	at := time.Unix(0, int64(priority))
	switch o.Action {
	case "hold":
		return orders.Hold(src)
	case "move", "retreat":
		return orders.Move(src, dst)
	case "move_via_convoy":
		return orders.Move(src, dst).ViaConvoy()
	case "support_hold":
		return orders.SupportHold(src, sub.Super())
	case "support_move":
		return orders.SupportMove(src, sub.Super(), dst.Super())
	case "convoy":
		return orders.Convoy(src, sub.Super(), dst.Super())
	case "build_army":
		return orders.Build(src, godip.Army, at)
	case "build_fleet":
		return orders.Build(src, godip.Fleet, at)
	case "disband":
		return orders.Disband(src, at)
	}
	return nil
}

func (b *Board) newState(kind string, year int, units []Unit) (*state.State, error) {
	phase, ok := phases[kind]
	if !ok {
		return nil, fmt.Errorf("unsupported phase kind %q", kind)
	}
	s := state.New(b.graph, classical.NewPhase(year, phase.season, phase.kind), classical.BackupRule, nil, nil)
	for _, u := range units {
		loc := b.places[u.Location]
		typ := godip.Army
		if u.Type == "fleet" {
			typ = godip.Fleet
		}
		if b.locations[loc.node][typ] != u.Location {
			return nil, fmt.Errorf("invalid position for unit %d", u.ID)
		}
		piece := godip.Unit{Type: typ, Nation: godip.Nation(u.Power)}
		var err error
		if u.Retreats != nil {
			err = s.SetDislodged(loc.node, piece)
		} else {
			err = s.SetUnit(loc.node, piece)
		}
		if err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (b *Board) Resolve(kind string, year int, position Position, submitted map[string][]Order) (Result, error) {
	s, err := b.newState(kind, year, position.Units)
	if err != nil {
		return Result{}, err
	}
	active, dislodged := map[godip.Province]Unit{}, map[godip.Province]Unit{}
	for _, u := range position.Units {
		node := b.places[u.Location].node
		if u.Retreats != nil {
			dislodged[node] = u
		} else {
			active[node] = u
		}
	}
	for p, power := range position.Centers {
		if power != "" {
			s.SetSC(engineProvince(p), godip.Nation(power))
		}
	}
	result := Result{Orders: []Outcome{}, Position: Position{Centers: map[string]string{}}}
	// Validate before Next: the engine supplies default holds for invalid lines, but the
	// original submission and its failure must still be revealed, not reported as a successful hold.
	var powers []string
	for power := range submitted {
		powers = append(powers, power)
	}
	sort.Strings(powers)
	for _, power := range powers {
		for i, o := range submitted[power] {
			verdict := ""
			src := b.places[o.Source].node
			unit := active[src]
			if s.Phase().Type() == godip.Retreat {
				unit = dislodged[src]
			}
			cmd := b.command(o, i)
			switch {
			case cmd == nil:
				verdict = "unsupported order"
			case o.Action == "retreat" && !slices.Contains(unit.Retreats, o.Target):
				verdict = "not a legal retreat"
			case (o.Action == "move" || o.Action == "retreat" || o.Action == "move_via_convoy") && ((unit.Type == "army") != (b.places[o.Target].kind == "land")):
				verdict = "destination location does not match unit type"
			case o.Action == "build_army" && b.places[o.Source].kind != "land", o.Action == "build_fleet" && b.places[o.Source].kind == "land":
				verdict = "build location does not match unit type"
			default:
				owner, err := cmd.Validate(s)
				if err != nil {
					verdict = err.Error()
				} else if owner != godip.Nation(power) {
					verdict = "order does not belong to power"
				} else if cmd.Type() == godip.Move && cmd.Targets()[1] != b.places[o.Target].node {
					verdict = "cannot reach the specified board location"
				} else if err = s.SetOrder(src, cmd); err != nil {
					verdict = err.Error()
				}
			}
			result.Orders = append(result.Orders, Outcome{o, power, verdict})
		}
	}
	if err := s.Next(); err != nil {
		return Result{}, err
	}
	// A successful move transfers the source unit's ID, even when several identical units rotate.
	arrivals := map[godip.Province]int64{}
	for i, out := range result.Orders {
		if out.Outcome != "" {
			continue
		}
		src := b.places[out.Source].node
		if err := s.Resolutions()[src]; err != nil {
			result.Orders[i].Outcome = err.Error()
			continue
		}
		result.Orders[i].Outcome = "succeeded"
		switch out.Action {
		case "move", "move_via_convoy":
			arrivals[b.places[out.Target].node] = active[src].ID
		case "retreat":
			arrivals[b.places[out.Target].node] = dislodged[src].ID
		}
	}
	for node, u := range s.Units() {
		id := active[node].ID
		if moved, ok := arrivals[node]; ok {
			id = moved
		}
		loc := b.locations[node][u.Type]
		if loc == "" {
			return Result{}, fmt.Errorf("unmapped resulting unit at %s", node)
		}
		result.Units = append(result.Units, Unit{ID: id, Type: unitType(u.Type), Power: string(u.Nation), Location: loc})
	}
	for node, piece := range s.Dislodgeds() {
		u := active[node]
		u.Retreats = []string{}
		for dst := range s.Graph().Edges(node, false) {
			loc := b.locations[dst][piece.Type]
			if loc == "" {
				continue
			}
			if _, err := orders.Move(node, dst).Validate(s); err == nil && !s.Bounce(node, dst) {
				u.Retreats = append(u.Retreats, loc)
			}
		}
		sort.Strings(u.Retreats)
		result.Units = append(result.Units, u)
	}
	// The engine finalizes autumn ownership at the end of retreats, even when the
	// platform correctly omits an empty retreat phase.
	if kind == "fall_movement" && len(s.Dislodgeds()) == 0 {
		if err := s.Next(); err != nil {
			return Result{}, err
		}
	}
	for p := range position.Centers {
		result.Centers[p] = string(s.SupplyCenters()[engineProvince(p)])
	}
	if s.Phase().Type() == godip.Adjustment {
		result.Adjustments = map[string]int{}
		for _, nation := range b.graph.Nations() {
			_, _, balance := orders.AdjustmentStatus(s, nation)
			result.Adjustments[string(nation)] = balance
		}
	}
	sort.Slice(result.Units, func(i, j int) bool {
		a, c := result.Units[i], result.Units[j]
		if a.Location == c.Location {
			return a.Retreats == nil && c.Retreats != nil
		}
		return a.Location < c.Location
	})
	return result, nil
}

func unitType(t godip.UnitType) string {
	if t == godip.Fleet {
		return "fleet"
	}
	return "army"
}
