package variant

import "testing"

func TestStandardAnnualCycle(t *testing.T) {
	rules, _ := standard(t)
	for _, tc := range []struct {
		from, to string
		retreats bool
		year     int
	}{
		{"spring_movement", "fall_movement", false, 1901},
		{"spring_movement", "spring_retreats", true, 1901},
		{"spring_retreats", "fall_movement", false, 1901},
		{"fall_movement", "winter_adjustments", false, 1901},
		{"fall_movement", "fall_retreats", true, 1901},
		{"fall_retreats", "winter_adjustments", false, 1901},
		{"winter_adjustments", "spring_movement", false, 1902},
	} {
		got, year, err := rules.NextPhase(tc.from, 1901, tc.retreats)
		if err != nil || got != tc.to || year != tc.year {
			t.Errorf("after %s (retreats=%t): got %s %d, %v; want %s %d", tc.from, tc.retreats, got, year, err, tc.to, tc.year)
		}
	}
}
