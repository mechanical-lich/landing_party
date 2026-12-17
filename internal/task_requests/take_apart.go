package task_requests

import "github.com/mechanical-lich/mlge/task"

// TakeApartAction takes apart the fixture on the task's tile
// (dismantling_plan.md, stage 1): a Labourer works it, and what comes back
// lands on the tile. Its Data is a TakeApartRequest.
const TakeApartAction task.TaskAction = "take_apart"

// TakeApartRequest is a take-apart's Data: the fixture's blueprint (the
// fixture is the one of that blueprint standing on the task's tile, so the
// order needs no entity pointer and saves as plain data) and the work done
// on it (Progress of Required steps).
type TakeApartRequest struct {
	Blueprint string
	Progress  int
	Required  int
	// Found: a found fixture (a wreck's, a station's, a ruin's; stage 2),
	// whose place's condition Decay (derelict.Clean..Derelict) scales its
	// share. Read when the order is given: a place keeps the condition it
	// was found in.
	Found bool `json:",omitempty"`
	Decay int  `json:",omitempty"`
	// Station: found on a station, whose factors are its own.
	Station bool `json:",omitempty"`
}
