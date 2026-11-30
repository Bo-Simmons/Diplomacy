package variant

import (
	"fmt"
	"slices"
)

type CycleStep struct {
	Kind             string
	RequiresRetreats bool
}

func (r Ruleset) phaseIndex(kind string) int {
	return slices.IndexFunc(r.PhaseCycle, func(step CycleStep) bool { return step.Kind == kind })
}

func (r Ruleset) validateCycle() error {
	if len(r.PhaseCycle) == 0 || r.PhaseCycle[0].RequiresRetreats {
		return fmt.Errorf("%s: annual cycle must begin with an unconditional phase", r.ID)
	}
	for i, step := range r.PhaseCycle {
		if !canonicalID.MatchString(step.Kind) || r.phaseIndex(step.Kind) != i {
			return fmt.Errorf("%s: invalid or duplicate phase kind %q", r.ID, step.Kind)
		}
	}
	return nil
}

// The first step starts a new year. Only the ruleset names seasons or marks a step conditional.
func (r Ruleset) NextPhase(kind string, year int, retreatsRequired bool) (string, int, error) {
	i := r.phaseIndex(kind)
	if i < 0 {
		return "", 0, fmt.Errorf("%s: unknown phase kind %q", r.ID, kind)
	}
	for i++; i < len(r.PhaseCycle); i++ {
		step := r.PhaseCycle[i]
		if !step.RequiresRetreats || retreatsRequired {
			return step.Kind, year, nil
		}
	}
	return r.PhaseCycle[0].Kind, year + 1, nil
}
