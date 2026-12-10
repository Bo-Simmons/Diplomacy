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
		// Support and convoy options branch first by occupied subject, then
		// by destination province. A support to the subject itself means hold.
		for action, template := range map[string]godip.Order{"support_move": orders.SupportOrder, "convoy": orders.ConvoyOrder} {
			tree := template.Options(s, unit.Nation, node.Super())
			for origin, targets := range tree[godip.SrcProvince(node)] {
				prov := origin.(godip.Province)
				piece, actual, ok := s.Unit(prov)
				if !ok {
					continue
				}
				subject := b.locations[actual][piece.Type]
				key := action + ":" + subject
				for target := range targets {
					dst := target.(godip.Province)
					if action == "support_move" && dst.Super() == prov.Super() {
						actions["support_hold"] = append(actions["support_hold"], subject)
						continue
					}
					location := b.locations[dst.Super()][godip.Army]
					if location == "" {
						location = b.locations[dst.Super()][godip.Fleet]
					}
					if location != "" {
						actions[key] = append(actions[key], location)
					}
				}
				if len(actions[key]) > 0 {
					actions[action] = append(actions[action], subject)
					slices.Sort(actions[key])
				}
			}
			slices.Sort(actions[action])
		}
		slices.Sort(actions["support_hold"])
	}
	return result, nil
}
