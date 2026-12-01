package lives

import "github.com/mechanical-lich/landing_party/internal/components"

// Farming, stage 1 (docs/brainstorm/farming_plan.md, docs/developer/
// farming.md): the algae vat grows by the campaign clock while a Farmer
// tends it. The rules are data/lives.json's farm block; the growth itself
// is here, so the game and the workers read one account of it.

// FarmRules is data/lives.json's farm block.
type FarmRules struct {
	// Vat is the vat blueprint; Crop the material it grows.
	Vat  string `json:"vat"`
	Crop string `json:"crop"`
	// GrowDays is how long a tended vat takes to ripen; Yield what a
	// harvest gives.
	GrowDays int `json:"grow_days"`
	Yield    int `json:"yield"`
	// TendTicks is how long a tend keeps a vat growing; TendLead how long
	// before that runs out the next tend is queued.
	TendTicks int `json:"tend_ticks"`
	TendLead  int `json:"tend_lead"`
	// TendWork and HarvestWork are the work steps a tend and a harvest take.
	TendWork    int `json:"tend_work"`
	HarvestWork int `json:"harvest_work"`
	// Looks are the vat's sprites (SpriteX, SpriteY) by state: "empty",
	// "growing" (from GrowingAt percent grown), "ripe".
	Looks     map[string][2]int `json:"looks"`
	GrowingAt int               `json:"growing_at"`
	// RawFood is what a person eats when no food is in reach: a material's
	// blueprint and what one unit feeds.
	RawFood map[string]int `json:"raw_food"`
	// EatMoods is the mood reason eating an item (by blueprint) gives.
	EatMoods map[string]string `json:"eat_moods"`
	// MealWorth is the food points in a meal: the dashboard's food line
	// counts in meals.
	MealWorth int `json:"meal_worth"`
}

// GrowTicks is how long a tended vat takes to ripen.
func (f *FarmRules) GrowTicks() int { return max(1, f.GrowDays*TicksPerDay) }

// VatGrow brings a vat's account up to now: it grows for the part of the
// time since it was last counted that it was tended, up to ripe. It
// returns the ticks grown, for the food line. A vat seen for the first
// time starts counting now.
func VatGrow(v *components.VatComponent, now int) int {
	f := &Get().Farm
	if v.Last == 0 || now < v.Last {
		v.Last = now
		return 0
	}
	end := min(now, v.TendedUntil)
	grew := 0
	if end > v.Last && v.Grown < f.GrowTicks() {
		grew = min(end-v.Last, f.GrowTicks()-v.Grown)
		v.Grown += grew
	}
	v.Last = now
	return grew
}

// VatRipe reports whether a vat is ready to harvest.
func VatRipe(v *components.VatComponent) bool { return v.Grown >= Get().Farm.GrowTicks() }

// VatTended reports whether a vat is growing now (tended and not ripe).
func VatTended(v *components.VatComponent, now int) bool {
	return now < v.TendedUntil && !VatRipe(v)
}

// VatPercent is how far a vat has grown, 0 to 100.
func VatPercent(v *components.VatComponent) int {
	return min(100, v.Grown*100/Get().Farm.GrowTicks())
}

// VatNeedsTending reports whether a tend should be queued: not ripe, and
// its tending runs out within TendLead.
func VatNeedsTending(v *components.VatComponent, now int) bool {
	return !VatRipe(v) && v.TendedUntil-now <= Get().Farm.TendLead
}

// TendVat is a Farmer's tend: the vat grows for TendTicks from now.
func TendVat(v *components.VatComponent, now int) {
	VatGrow(v, now)
	v.TendedUntil = now + Get().Farm.TendTicks
}

// HarvestVat empties a ripe vat and starts it again, tended: what it
// gives (0 when it was not ripe).
func HarvestVat(v *components.VatComponent, now int) int {
	VatGrow(v, now)
	if !VatRipe(v) {
		return 0
	}
	v.Grown = 0
	v.TendedUntil = now + Get().Farm.TendTicks
	return Get().Farm.Yield
}

// VatLook is the vat's sprite now: "empty", "growing" or "ripe".
func VatLook(v *components.VatComponent) string {
	switch {
	case VatRipe(v):
		return "ripe"
	case VatPercent(v) >= Get().Farm.GrowingAt:
		return "growing"
	}
	return "empty"
}
