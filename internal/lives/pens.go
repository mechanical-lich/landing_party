package lives

import (
	"math"

	"github.com/mechanical-lich/landing_party/internal/components"
)

// Farming stage 3 (docs/brainstorm/farming_plan.md, "Animals";
// docs/developer/farming.md, "Stage 3"): animals caught alive, kept in a pen
// round a trough, fed from it, breeding, giving produce and slaughtered on
// order. The rules are data/lives.json's farm.pens and farm.animals; the
// pen's account (feed eaten, hunger, breeding, produce) is here, by the
// campaign clock, so it runs the same watched, in the background and in
// transit, as the vat's growth does.

// PenRules is data/lives.json's farm.pens block.
type PenRules struct {
	// Trough, Gate and Fence are the pen's blueprints and tile: a pen is the
	// ground a trough stands in, closed round by walls, fences and doors,
	// with at least one gate in its edge.
	Trough string `json:"trough"`
	Gate   string `json:"gate"`
	Fence  string `json:"fence"`
	// MaxTiles is the most ground a pen may hold; an area bigger than that
	// (or open to the map's edge) is not closed in.
	MaxTiles int `json:"max_tiles"`
	// OpenGround is the share (percent) of a pen's ground that must be
	// natural, open ground for a large animal (one not Aboard).
	OpenGround int `json:"open_ground"`
	// Feed are the items a trough takes, one unit one feed, in the order
	// a Farmer reaches for them.
	Feed []string `json:"feed"`
	// FillDays is how many days of the pen's eating a fill brings it up
	// to; FeedLead how long before the feed runs out the fill is queued.
	FillDays float64 `json:"fill_days"`
	FeedLead int     `json:"feed_lead"`
	// The work steps of a fill, a catch, a collecting and a slaughter.
	FeedWork      int `json:"feed_work"`
	CatchWork     int `json:"catch_work"`
	CollectWork   int `json:"collect_work"`
	SlaughterWork int `json:"slaughter_work"`
	// CollectAt is the units of a produce waiting before a collecting is
	// queued; ProduceCapDays the most days of it a pen holds (the rest is
	// lost: eggs trodden on, milk not taken).
	CollectAt      float64 `json:"collect_at"`
	ProduceCapDays float64 `json:"produce_cap_days"`
	// Looks are the trough's sprites (SpriteX, SpriteY): "empty", "full".
	Looks map[string][2]int `json:"looks"`
	// MealUnits is the units of an animal's food in a meal (the food line):
	// meat, egg, milk.
	MealUnits map[string]float64 `json:"meal_units"`
	// Wander is the chance (percent) a penned animal steps each pen step.
	Wander int `json:"wander"`
	// The moods: KeptMood for the people of a level with animals penned
	// (refreshed each day), SlaughterMood for a soft-hearted person
	// (SoftHearted traits) within WitnessRange of a slaughter.
	KeptMood      string   `json:"kept_mood"`
	SlaughterMood string   `json:"slaughter_mood"`
	SoftHearted   []string `json:"soft_hearted"`
	WitnessRange  int      `json:"witness_range"`
}

// AnimalSpecies is a kept animal (stage 3): which wild creature it is, where
// it can live, what it eats and what it gives.
type AnimalSpecies struct {
	ID string `json:"id"`
	// Blueprint is the wild creature caught (and born): data/blueprints.
	Blueprint string `json:"blueprint"`
	// Aboard: a small animal, kept in a pen room on the ship too; a large
	// one only on a site, in a pen on open ground.
	Aboard bool `json:"aboard"`
	// Room is the pen ground (tiles) one animal needs.
	Room int `json:"room"`
	// FeedPerDay is what one animal eats; StarveDays how long a pen goes
	// unfed before one of its animals dies, and another each as long again.
	FeedPerDay float64 `json:"feed_per_day"`
	StarveDays float64 `json:"starve_days"`
	// BreedDays is how long a fed pair takes to have a young one (with
	// room for it); GrowDays how long the young takes to grow up.
	BreedDays float64 `json:"breed_days"`
	GrowDays  float64 `json:"grow_days"`
	// Produce is what a fed adult gives, ProducePerDay of it a day.
	Produce       string  `json:"produce,omitempty"`
	ProducePerDay float64 `json:"produce_per_day,omitempty"`
	// Slaughter is what a slaughter gives, by item (a young one half).
	Slaughter map[string]int `json:"slaughter"`
	// YoungSheet is the young one's texture: the adult's cell on it.
	YoungSheet string `json:"young_sheet"`
}

// AnimalByID is the kept animal species id, nil for none.
func (f *FarmRules) AnimalByID(id string) *AnimalSpecies {
	for i := range f.Animals {
		if f.Animals[i].ID == id {
			return &f.Animals[i]
		}
	}
	return nil
}

// AnimalByBlueprint is the kept animal species a creature of blueprint bp
// is, nil when it cannot be kept.
func (f *FarmRules) AnimalByBlueprint(bp string) *AnimalSpecies {
	for i := range f.Animals {
		if f.Animals[i].Blueprint == bp {
			return &f.Animals[i]
		}
	}
	return nil
}

// IsFeed reports whether item is a trough's feed.
func (f *FarmRules) IsFeed(item string) bool {
	for _, it := range f.Pens.Feed {
		if it == item {
			return true
		}
	}
	return false
}

// daysTicks is n days in ticks, at least 1.
func daysTicks(n float64) int { return max(1, int(math.Round(n*float64(TicksPerDay)))) }

// GrowTicks is how long the young take to grow up.
func (a *AnimalSpecies) GrowTicks() int { return daysTicks(a.GrowDays) }

// BreedTicks is how long a fed pair takes to have a young one.
func (a *AnimalSpecies) BreedTicks() int { return daysTicks(a.BreedDays) }

// StarveTicks is how long a pen goes unfed before one of them dies.
func (a *AnimalSpecies) StarveTicks() int { return daysTicks(a.StarveDays) }

// PenAnimal is one animal of a pen, as its account counts it.
type PenAnimal struct {
	Species *AnimalSpecies
	Young   bool
}

// PenNeed is what a pen's animals eat a day.
func PenNeed(animals []PenAnimal) float64 {
	n := 0.0
	for _, a := range animals {
		if a.Species != nil {
			n += a.Species.FeedPerDay
		}
	}
	return n
}

// PenRoomUsed is the ground a pen's animals take.
func PenRoomUsed(animals []PenAnimal) int {
	n := 0
	for _, a := range animals {
		if a.Species != nil {
			n += a.Species.Room
		}
	}
	return n
}

// PenOutcome is what one step of a pen's account did: the young born (by
// species id), the animals that starved (how many), the produce grown (by
// item), the feed eaten.
type PenOutcome struct {
	Born     map[string]int
	Starved  int
	Produced map[string]float64
	Eaten    float64
}

// PenStep brings a pen's account up to now: its animals eat from the
// trough for the time since it was last counted, the fed time breeds the
// pairs (up to room) and grows the adults' produce, and a pen unfed for its
// starve days loses an animal (and another each as long again). A trough
// seen for the first time starts counting now.
func PenStep(t *components.TroughComponent, animals []PenAnimal, room, now int) PenOutcome {
	out := PenOutcome{}
	if t.Last == 0 || now < t.Last {
		t.Last = now
		return out
	}
	dt := now - t.Last
	t.Last = now
	if len(animals) == 0 {
		t.UnfedSince = 0
		return out
	}
	need := PenNeed(animals) / float64(TicksPerDay) // per tick
	fed := dt
	if need > 0 {
		eat := need * float64(dt)
		if t.Feed+1e-9 >= eat {
			t.Feed = math.Max(0, t.Feed-eat)
			out.Eaten = eat
			t.UnfedSince = 0
		} else {
			fed = int(t.Feed / need)
			out.Eaten = t.Feed
			t.Feed = 0
			if t.UnfedSince == 0 {
				t.UnfedSince = now - dt + fed
			}
		}
	}
	f := &Get().Farm
	// Produce, from the adults, for the fed time, up to the pen's cap.
	adults := map[string]int{}
	for _, a := range animals {
		if a.Species != nil && !a.Young {
			adults[a.Species.ID]++
		}
	}
	for id, n := range adults {
		sp := f.AnimalByID(id)
		if sp == nil || sp.Produce == "" || sp.ProducePerDay <= 0 || fed <= 0 {
			continue
		}
		grow := sp.ProducePerDay * float64(n) * float64(fed) / float64(TicksPerDay)
		if t.Produce == nil {
			t.Produce = map[string]float64{}
		}
		capN := math.Max(f.Pens.CollectAt, sp.ProducePerDay*float64(n)*f.Pens.ProduceCapDays)
		before := t.Produce[sp.Produce]
		t.Produce[sp.Produce] = math.Min(capN, before+grow)
		if got := t.Produce[sp.Produce] - before; got > 0 {
			if out.Produced == nil {
				out.Produced = map[string]float64{}
			}
			out.Produced[sp.Produce] += got
		}
	}
	// Breeding: each species' pairs, fed, while there is room for a young.
	used := PenRoomUsed(animals)
	for _, sp := range f.Animals {
		pairs := adults[sp.ID] / 2
		if pairs == 0 || fed <= 0 || used+sp.Room > room {
			continue
		}
		if t.Breed == nil {
			t.Breed = map[string]int{}
		}
		t.Breed[sp.ID] += fed * pairs
		for t.Breed[sp.ID] >= sp.BreedTicks() && used+sp.Room <= room {
			t.Breed[sp.ID] -= sp.BreedTicks()
			used += sp.Room
			if out.Born == nil {
				out.Born = map[string]int{}
			}
			out.Born[sp.ID]++
		}
		if used+sp.Room > room {
			t.Breed[sp.ID] = 0 // full: it starts again once there is room
		}
	}
	// Hunger: one dies each starve period the pen stays unfed (the
	// quickest to starve of its kinds sets the pace).
	if t.UnfedSince > 0 {
		starve := 0
		for _, a := range animals {
			if a.Species != nil && (starve == 0 || a.Species.StarveTicks() < starve) {
				starve = a.Species.StarveTicks()
			}
		}
		if starve > 0 {
			for now-t.UnfedSince >= starve && out.Starved < len(animals) {
				out.Starved++
				t.UnfedSince += starve
			}
		}
	}
	return out
}

// FeedLeftTicks is how long the trough's feed lasts the pen's animals (-1
// with nothing eating).
func FeedLeftTicks(t *components.TroughComponent, animals []PenAnimal) int {
	need := PenNeed(animals)
	if need <= 0 {
		return -1
	}
	return int(t.Feed / need * float64(TicksPerDay))
}

// FillWanted is the feed a fill should bring: up to FillDays of the pen's
// eating, at least one unit; 0 with nothing eating.
func FillWanted(t *components.TroughComponent, animals []PenAnimal) int {
	need := PenNeed(animals)
	if need <= 0 {
		return 0
	}
	want := need*Get().Farm.Pens.FillDays - t.Feed
	return max(1, int(math.Ceil(want)))
}
