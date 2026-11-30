package judge

import (
	"slices"

	"github.com/zond/godip"
	"github.com/zond/godip/orders"
)

// MoveChoices are possible orders, not predicted successes. Convoy paths use the
// current fleet positions; neither this read nor submission consults private orders.
type MoveChoices map[string]map[string][]string

func (b *Board) MoveChoices(kind string, year int, units []Unit, power string) (MoveChoices, error) {
	s, err := b.newState(kind, year, units)
	if err != nil {
		return nil, err
	}
	result := MoveChoices{}
	for node, unit := range s.Units() {
		if string(unit.Nation) != power {
			continue
		}
		actions := map[string][]string{}
		result[b.locations[node][unit.Type]] = actions
		for action, template := range map[string]godip.Order{"move": orders.MoveOrder, "move_via_convoy": orders.MoveViaConvoyOrder} {
			options := template.Options(s, unit.Nation, node.Super())
			for destination := range options[godip.SrcProvince(node)] {
				dst := destination.(godip.Province)
				if location := b.locations[dst][unit.Type]; location != "" {
					actions[action] = append(actions[action], location)
				}
			}
			slices.Sort(actions[action])
		}
	}
	return result, nil
}
