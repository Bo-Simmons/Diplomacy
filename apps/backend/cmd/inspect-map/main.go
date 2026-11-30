// Command inspect-map validates embedded map data and prints a summary or one province.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"diplomacy/apps/backend/internal/variant"
)

func main() {
	rulesetID := flag.String("ruleset", "standard", "ruleset id")
	mapID := flag.String("map", "standard", "map id under the ruleset")
	provinceID := flag.String("province", "", "playable province id to inspect")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	ruleset, board, err := variant.Load(*rulesetID, *mapID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *provinceID == "" {
		var locations, centers, units int
		for _, province := range board.Provinces {
			locations += len(province.Locations)
			if province.SupplyCenter {
				centers++
			}
		}
		for _, power := range board.Powers {
			units += len(power.StartingUnits)
		}
		fmt.Printf("%s/%s: %s\n", ruleset.ID, board.ID, board.Name)
		fmt.Printf("%d powers, %d provinces, %d locations, %d map features\n", len(board.Powers), len(board.Provinces), locations, len(board.Features))
		fmt.Printf("%d starting units, %d supply centers, %d centers to win\n", units, centers, board.VictoryThreshold)
		return
	}

	for _, province := range board.Provinces {
		if province.ID != *provinceID {
			continue
		}
		fmt.Printf("%s (%s): %s, supply center: %t\n", province.Name, province.ID, province.Type, province.SupplyCenter)
		for _, location := range province.Locations {
			graph := board.FleetAdjacency
			if location.Type == "land" {
				graph = board.LandAdjacency
			}
			fmt.Printf("  %s (%s", location.ID, location.Type)
			if location.Label != "" {
				fmt.Printf(", %s", location.Label)
			}
			fmt.Printf(") -> %s\n", strings.Join(neighbors(graph, location.ID), ", "))
		}
		return
	}
	fmt.Fprintf(os.Stderr, "map %s/%s has no playable province %q\n", ruleset.ID, board.ID, *provinceID)
	os.Exit(1)
}

func neighbors(graph []variant.Connections, from string) []string {
	for _, row := range graph {
		if row.From == from {
			return row.To
		}
	}
	return nil
}
