package game

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"diplomacy/apps/backend/internal/judge"
	"github.com/jackc/pgx/v5"
)

var ErrInvalidOrders = errors.New("invalid orders")

func (s *Store) buildSites(seat Seat) []string {
	sites := []string{}
	for _, p := range s.board.Powers {
		if p.ID == seat.Power {
			for _, location := range s.locations {
				province := s.provinceOf[location]
				if slices.Contains(p.HomeCenters, province) && slices.Contains(seat.Centers, province) {
					sites = append(sites, location)
				}
			}
		}
	}
	return sites
}

func (s *Store) validateOrders(kind string, seat Seat, lines []judge.Order) error {
	if lines == nil || len(lines) > len(s.board.Provinces) {
		return fmt.Errorf("%w: expected an order list", ErrInvalidOrders)
	}
	seen := map[string]bool{}
	retreat := strings.HasSuffix(kind, "_retreats")
	winter := kind == "winter_adjustments"
	for i, o := range lines {
		invalid := func(msg string) error { return fmt.Errorf("%w: line %d: %s", ErrInvalidOrders, i+1, msg) }
		province := s.provinceOf[o.Source]
		if province == "" || seen[province] {
			return invalid("unknown or repeated source province")
		}
		seen[province] = true
		build := o.Action == "build_army" || o.Action == "build_fleet"
		if build {
			if !winter || !slices.Contains(seat.Centers, province) {
				return invalid("build must name a controlled center in winter")
			}
		} else {
			owns := slices.ContainsFunc(seat.Units, func(u Unit) bool { return u.Location == o.Source && (u.Retreats != nil) == retreat })
			if !owns {
				return invalid("source must be this seat's acting unit")
			}
		}
		var subject, target bool
		switch o.Action {
		case "build_army", "build_fleet":
		case "disband":
			if !retreat && !winter {
				return invalid("disband requires retreat or adjustment phase")
			}
		case "retreat":
			if !retreat {
				return invalid("not a retreat phase")
			}
			target = true
		case "hold", "move", "move_via_convoy", "support_hold", "support_move", "convoy":
			if retreat || winter {
				return invalid("not a movement phase")
			}
			subject = o.Action == "support_hold" || o.Action == "support_move" || o.Action == "convoy"
			target = o.Action != "hold" && o.Action != "support_hold"
		default:
			return invalid("unknown action")
		}
		if (o.Subject != "") != subject || (subject && s.provinceOf[o.Subject] == "") || (o.Target != "") != target || (target && s.provinceOf[o.Target] == "") {
			return invalid("unexpected, missing, or unknown order location")
		}
	}
	return nil
}

func (s *Store) moveChoices(ctx context.Context, tx pgx.Tx, id int64, kind string, year int, power string) (judge.MoveChoices, error) {
	units, err := readUnits(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	return s.judge.MoveChoices(kind, year, units, power)
}

func (s *Store) SaveOrders(ctx context.Context, id int64, number int, token string, lines []judge.Order, submit bool) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		// Authenticate and lock the phase before reading the units that may act.
		// Resolution and order entry must never validate against different turns.
		var kind string
		var stage Stage
		var year int
		var seat Seat
		err := tx.QueryRow(ctx, `SELECT p.kind,p.stage,p.year,s.id FROM phases p JOIN seats s USING (game_id)
			WHERE p.game_id=$1 AND p.number=$2 AND s.dev_token::text=$3 FOR UPDATE OF p`, id, number, token).Scan(&kind, &stage, &year, &seat.ID)
		if err != nil {
			return err
		}
		if stage != openForInput {
			return ErrPhaseConflict
		}
		err = tx.QueryRow(ctx, "SELECT "+seatColumns+" FROM seats s WHERE s.game_id=$1 AND s.id=$2", id, seat.ID).Scan(&seat.ID, &seat.Power, &seat.Name, &seat.Units, &seat.Centers)
		if err != nil {
			return err
		}
		if err = s.validateOrders(kind, seat, lines); err != nil {
			return err
		}
		var choices judge.MoveChoices
		for i, line := range lines {
			if line.Action != "move" && line.Action != "move_via_convoy" && line.Action != "support_move" {
				continue
			}
			if choices == nil {
				choices, err = s.moveChoices(ctx, tx, id, kind, year, seat.Power)
				if err != nil {
					return err
				}
			}
			if line.Action == "support_move" {
				matchesTarget := func(target string) bool { return s.provinceOf[target] == s.provinceOf[line.Target] }
				if !slices.ContainsFunc(choices[line.Source]["support_move:"+line.Subject], matchesTarget) {
					return fmt.Errorf("%w: unsupported subject or destination", ErrInvalidOrders)
				}
				// Only complete our own submission. Never inspect another seat's orders.
				moves, owned := choices[line.Subject]
				if !submit || !owned {
					continue
				}
				idx := slices.IndexFunc(lines, func(o judge.Order) bool { return o.Source == line.Subject })
				if idx >= 0 {
					o := lines[idx]
					if (o.Action != "move" && o.Action != "move_via_convoy") || !matchesTarget(o.Target) {
						return fmt.Errorf("%w: supported unit has a conflicting order", ErrInvalidOrders)
					}
					continue
				}
				var target string
				for _, dst := range moves["move"] {
					if !matchesTarget(dst) {
						continue
					}
					if target != "" {
						return fmt.Errorf("%w: choose a coast for the supported move", ErrInvalidOrders)
					}
					target = dst
				}
				if target == "" {
					return fmt.Errorf("%w: specify the supported move explicitly", ErrInvalidOrders)
				}
				lines = append(lines, judge.Order{Source: line.Subject, Action: "move", Target: target})
				continue
			}
			if !slices.Contains(choices[line.Source][line.Action], line.Target) {
				return fmt.Errorf("%w: line %d: %s cannot %s to %s", ErrInvalidOrders, i+1, line.Source, strings.ReplaceAll(line.Action, "_", " "), line.Target)
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO order_drafts VALUES ($1,$2,$3,$4) ON CONFLICT (game_id,phase_number,seat_id)
  DO UPDATE SET orders=excluded.orders`, id, number, seat.ID, lines)
		if err != nil || !submit {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO order_submissions (game_id,phase_number,seat_id,orders) VALUES ($1,$2,$3,$4)", id, number, seat.ID, lines)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO game_events (game_id,phase_number,kind) VALUES ($1,$2,'orders.submitted')", id, number)
		return err
	})
}
