// Package judge adapts domain orders and authored map data to standard Diplomacy rules.
package judge

import (
	"strings"

	"diplomacy/apps/backend/internal/variant"
	"github.com/zond/godip"
	"github.com/zond/godip/graph"
)

type place struct {
	node godip.Province
	kind string
}

// Civil-disorder removals use alphabetical province names as a final tie-break.
// The platform's land/sea namespace must not sort ahead of the name.
func engineProvince(id string) godip.Province {
	terrain, name, _ := strings.Cut(id, "_")
	return godip.Province(name + "_" + terrain)
}

type Board struct {
	graph     *graph.Graph
	places    map[string]place
	locations map[godip.Province]map[godip.UnitType]string
}

// godip uses a shared node on single-coast provinces and subnodes on split coasts.
// Keep that convention inside the adapter; platform positions always use board-location IDs.
func NewBoard(b variant.Board) *Board {
	j := &Board{graph.New(), map[string]place{}, map[godip.Province]map[godip.UnitType]string{}}
	homes := map[string]godip.Nation{}
	for _, p := range b.Powers {
		for _, home := range p.HomeCenters {
			homes[home] = godip.Nation(p.ID)
		}
	}
	for _, p := range b.Provinces {
		base := engineProvince(p.ID)
		for _, l := range p.Locations {
			node, flag, unit := base, godip.Sea, godip.Fleet
			if l.Type == "land" {
				flag, unit = godip.Land, godip.Army
			}
			if l.Type == "coast" && len(p.Locations) > 2 {
				node = base.Join(godip.Province(strings.TrimPrefix(l.ID, p.ID+"_")))
			}
			j.graph.Prov(node).Flag(flag)
			j.places[l.ID] = place{node, l.Type}
			if j.locations[node] == nil {
				j.locations[node] = map[godip.UnitType]string{}
			}
			j.locations[node][unit] = l.ID
		}
		if p.SupplyCenter {
			home := homes[p.ID]
			if home == "" {
				home = godip.Neutral
			}
			j.graph.Prov(base).SC(home)
		}
	}
	// Conn replaces an edge's flags. Merge the two authored graphs for the engine only.
	type edge struct{ from, to godip.Province }
	edges := map[edge][]godip.Flag{}
	add := func(rows []variant.Connections, flag godip.Flag) {
		for _, row := range rows {
			from := j.places[row.From]
			for _, id := range row.To {
				to := j.places[id]
				e := edge{from.node, to.node}
				edges[e] = append(edges[e], flag)
				// Convoys reach a split-coast province as a whole from adjacent open sea.
				if from.kind == "sea" && to.node != to.node.Super() {
					edges[edge{from.node, to.node.Super()}] = []godip.Flag{godip.Sea}
				}
				if to.kind == "sea" && from.node != from.node.Super() {
					edges[edge{from.node.Super(), to.node}] = []godip.Flag{godip.Sea}
				}
			}
		}
	}
	add(b.LandAdjacency, godip.Land)
	add(b.FleetAdjacency, godip.Sea)
	for e, flags := range edges {
		j.graph.Prov(e.from).Conn(e.to, flags...)
	}
	return j
}
