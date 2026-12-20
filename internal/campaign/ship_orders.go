package campaign

import "github.com/mechanical-lich/landing_party/internal/history"

// A ship's standing orders and its log (docs/brainstorm/multiple_ships_plan.md,
// stage 6, decisions 18 and 20): the route of stops it flies leg after leg,
// and what happened aboard while the player was elsewhere. Both are the
// ship's and are saved with it.

// RouteStop is one stop of a ship's route: where, and how to fly there.
type RouteStop struct {
	To   string `json:"to"`
	Mode string `json:"mode"`
}

// ShipReport is one line of a ship's log, with the day it happened.
type ShipReport struct {
	Day  history.StarDate `json:"day"`
	Text string           `json:"text"`
	// Read is set once the player has had the log in front of them.
	Read bool `json:"read,omitempty"`
}

// MaxShipReports is how many lines a ship's log keeps, the oldest dropped
// first. DRAFT.
const MaxShipReports = 50

// AddReport adds a line to the ship's log on day.
func (s *Ship) AddReport(day history.StarDate, text string) {
	s.Reports = append(s.Reports, ShipReport{Day: day, Text: text})
	if over := len(s.Reports) - MaxShipReports; over > 0 {
		s.Reports = append([]ShipReport(nil), s.Reports[over:]...)
	}
}

// UnreadReports is how many lines of the log the player has not had in
// front of them.
func (s *Ship) UnreadReports() int {
	n := 0
	for _, r := range s.Reports {
		if !r.Read {
			n++
		}
	}
	return n
}

// MarkReportsRead marks every line of the log read.
func (s *Ship) MarkReportsRead() {
	for i := range s.Reports {
		s.Reports[i].Read = true
	}
}

// LegFrom is the ship as it would stand at fromID: what a leg of its route
// from there is planned from (Plan, FuelCost and GateJump read its place).
func (s *Ship) LegFrom(fromID string) *Ship {
	cp := *s
	cp.Transit = nil
	cp.LocationID = fromID
	return &cp
}
