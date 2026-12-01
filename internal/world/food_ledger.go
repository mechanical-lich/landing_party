package world

// FoodLedger counts a level's food by the day (farming_plan.md, stage 1):
// what its vats grew (in crop units) and what its people ate (food points),
// today and on the last whole day.
type FoodLedger struct {
	Day   int     `json:"day"`
	Grown float64 `json:"grown,omitempty"`
	Eaten int     `json:"eaten,omitempty"`
	// Prev is the last whole day's count; HasPrev once one has passed.
	PrevGrown float64 `json:"prev_grown,omitempty"`
	PrevEaten int     `json:"prev_eaten,omitempty"`
	HasPrev   bool    `json:"has_prev,omitempty"`
}

// saved is the ledger for a level save: nil when it has counted nothing.
func (f FoodLedger) saved() *FoodLedger {
	if f == (FoodLedger{}) {
		return nil
	}
	return &f
}

// roll moves the count on to day: today becomes the last whole day when
// the day has moved on (by exactly one; a longer gap is a day of nothing).
func (f *FoodLedger) roll(day int) {
	if f.Day == day {
		return
	}
	if f.Day != 0 || f.Grown != 0 || f.Eaten != 0 {
		if day == f.Day+1 {
			f.PrevGrown, f.PrevEaten = f.Grown, f.Eaten
		} else {
			f.PrevGrown, f.PrevEaten = 0, 0
		}
		f.HasPrev = true
	}
	f.Day, f.Grown, f.Eaten = day, 0, 0
}

// NoteGrown adds crop units grown on day.
func (f *FoodLedger) NoteGrown(day int, units float64) {
	f.roll(day)
	f.Grown += units
}

// NoteEaten adds food points eaten on day.
func (f *FoodLedger) NoteEaten(day, points int) {
	f.roll(day)
	f.Eaten += points
}

// Roll brings the count up to day without adding anything.
func (f *FoodLedger) Roll(day int) { f.roll(day) }
