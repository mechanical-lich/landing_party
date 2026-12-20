package lives

import (
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
)

// Farming (docs/brainstorm/farming_plan.md, docs/developer/farming.md):
// stage 1's algae vat and stage 2's farm plots and grow trays grow by the
// campaign clock while a Farmer tends them. The rules are data/lives.json's
// farm block; the growth itself is here, so the game and the workers read
// one account of it. A plot or tray is a VatComponent with Plot set: it
// grows the crop sown in it, by that crop's numbers, and waits to be sown
// again after each harvest.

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

	// Stage 2. SowWork is the work steps a sowing takes. A plot's looks are
	// on PlotSheet: column 0, 32, 64, 96 tilled, sprouting, growing (from
	// PlotGrowingAt percent) and ripe, a tray's the same from TrayColumn,
	// and the crop's Row (times 32) the row. TrayClimate is what a grow
	// tray gives its crop. Crops are the species, in the order a plot picks
	// one and the inspector lists them.
	SowWork       int           `json:"sow_work"`
	PlotSheet     string        `json:"plot_sheet"`
	TrayColumn    int           `json:"tray_column"`
	PlotGrowingAt int           `json:"plot_growing_at"`
	TrayClimate   Climate       `json:"tray_climate"`
	Crops         []CropSpecies `json:"crops"`

	// VatWeariness (stage 3) is how living on vat food wears on a person.
	VatWeariness VatWeariness `json:"vat_weariness"`

	// Stage 3 (pens.go): the pens' rules and the kept animals.
	Pens    PenRules        `json:"pens"`
	Animals []AnimalSpecies `json:"animals"`
}

// Climate is what a place gives a crop, by axis (NeedAxes): a biome's
// climate (data/biomes) for a farm plot, the farm rules' tray_climate for a
// grow tray.
type Climate map[string]string

// NeedAxes are a crop's needs, in the order they are told.
var NeedAxes = []string{"light", "temp", "ground", "air"}

// CropSpecies is a crop (stage 2): what it yields, how long it takes, and
// what it needs.
type CropSpecies struct {
	ID string `json:"id"`
	// Name is its name for the player, when its harvest's is not (flax,
	// whose harvest is fibre); "" for the harvest's name.
	Name string `json:"name,omitempty"`
	// Item is its harvest; Seed the seed item one sowing takes; Wild the
	// wild plant its seed is foraged from.
	Item string `json:"item"`
	Seed string `json:"seed"`
	Wild string `json:"wild"`
	// GrowDays and Yield are as the vat's; SeedBack the seed each harvest
	// gives back; PerMeal the units of it in a meal (the food line), 0 for
	// a crop that is not food (farming stage 4: flax gives fibre, gumweed
	// resin), which the food line does not count.
	GrowDays int `json:"grow_days"`
	Yield    int `json:"yield"`
	SeedBack int `json:"seed_back"`
	PerMeal  int `json:"per_meal"`
	// Row is its row on the plot sheet (times 32); Tint, when set, the
	// colour its plot and tray are drawn in (R, G, B), for a crop that
	// borrows another's row until its own is drawn (farming stage 4).
	Row  int     `json:"row"`
	Tint *[3]int `json:"tint,omitempty"`
	// Needs are the values it grows in, by axis; an axis left out is any.
	Needs map[string][]string `json:"needs"`
}

// GrowTicks is how long a tended vat takes to ripen.
func (f *FarmRules) GrowTicks() int { return max(1, f.GrowDays*TicksPerDay) }

// CropByID is the crop species id, nil for none.
func (f *FarmRules) CropByID(id string) *CropSpecies {
	for i := range f.Crops {
		if f.Crops[i].ID == id {
			return &f.Crops[i]
		}
	}
	return nil
}

// Unmet lists what c needs that cl does not give, one "axis" per need, in
// NeedAxes order; empty when it grows there.
func (c *CropSpecies) Unmet(cl Climate) []string {
	var out []string
	for _, axis := range NeedAxes {
		want := c.Needs[axis]
		if len(want) == 0 {
			continue
		}
		ok := false
		for _, w := range want {
			if cl[axis] == w {
				ok = true
			}
		}
		if !ok {
			out = append(out, axis)
		}
	}
	return out
}

// GrowsIn reports whether c grows where cl is.
func (c *CropSpecies) GrowsIn(cl Climate) bool { return len(c.Unmet(cl)) == 0 }

// NeedText is what c needs on axis, in words: "temperate or hot".
func (c *CropSpecies) NeedText(axis string) string {
	return strings.Join(c.Needs[axis], " or ")
}

// CropOf is the crop a plot grows, nil for a vat or a plot with none.
func CropOf(v *components.VatComponent) *CropSpecies {
	if v == nil || !v.Plot {
		return nil
	}
	return Get().Farm.CropByID(v.Crop)
}

// GrowTicksOf is how long v takes to ripen once tended (and sown).
func GrowTicksOf(v *components.VatComponent) int {
	if v.Plot {
		if c := CropOf(v); c != nil {
			return max(1, c.GrowDays*TicksPerDay)
		}
	}
	return Get().Farm.GrowTicks()
}

// YieldOf is what a harvest of v gives, and the item it is.
func YieldOf(v *components.VatComponent) (string, int) {
	f := &Get().Farm
	if v.Plot {
		if c := CropOf(v); c != nil {
			return c.Item, c.Yield
		}
		return "", 0
	}
	return f.Crop, f.Yield
}

// IsFood reports whether v's harvest is food the food line counts: a vat's
// algae, a plot's crop with a per_meal.
func IsFood(v *components.VatComponent) bool {
	if !v.Plot {
		return true
	}
	c := CropOf(v)
	return c != nil && c.PerMeal > 0
}

// MealUnits is the units of v's harvest in a meal (the food line): 1 for
// algae, the crop's per_meal for a plot.
func MealUnits(v *components.VatComponent) int {
	if c := CropOf(v); c != nil && c.PerMeal > 0 {
		return c.PerMeal
	}
	return 1
}

// growing reports whether v has something in it to grow: a vat always, a
// plot once sown with a crop.
func growing(v *components.VatComponent) bool {
	return !v.Plot || v.Sown && CropOf(v) != nil
}

// VatGrow brings a vat's account up to now: it grows for the part of the
// time since it was last counted that it was tended, up to ripe. It
// returns the ticks grown, for the food line. A vat seen for the first
// time starts counting now. A plot not sown grows nothing.
func VatGrow(v *components.VatComponent, now int) int {
	if v.Last == 0 || now < v.Last {
		v.Last = now
		return 0
	}
	if !growing(v) {
		v.Last = now
		return 0
	}
	end := min(now, v.TendedUntil)
	grew := 0
	if g := GrowTicksOf(v); end > v.Last && v.Grown < g {
		grew = min(end-v.Last, g-v.Grown)
		v.Grown += grew
	}
	v.Last = now
	return grew
}

// VatRipe reports whether a vat is ready to harvest.
func VatRipe(v *components.VatComponent) bool { return growing(v) && v.Grown >= GrowTicksOf(v) }

// VatTended reports whether a vat is growing now (tended and not ripe).
func VatTended(v *components.VatComponent, now int) bool {
	return growing(v) && now < v.TendedUntil && !VatRipe(v)
}

// VatPercent is how far a vat has grown, 0 to 100.
func VatPercent(v *components.VatComponent) int {
	if !growing(v) {
		return 0
	}
	return min(100, v.Grown*100/GrowTicksOf(v))
}

// VatNeedsTending reports whether a tend should be queued: growing, not
// ripe, and its tending runs out within TendLead.
func VatNeedsTending(v *components.VatComponent, now int) bool {
	return growing(v) && !VatRipe(v) && v.TendedUntil-now <= Get().Farm.TendLead
}

// VatNeedsSowing reports whether a plot has a crop chosen and waits to be
// sown.
func VatNeedsSowing(v *components.VatComponent) bool {
	return v.Plot && !v.Sown && CropOf(v) != nil
}

// TendVat is a Farmer's tend: the vat grows for TendTicks from now.
func TendVat(v *components.VatComponent, now int) {
	VatGrow(v, now)
	v.TendedUntil = now + Get().Farm.TendTicks
}

// SowVat is a Farmer's sowing of a plot's crop: in the ground, ungrown,
// and tended (like a harvest, a sowing tends it).
func SowVat(v *components.VatComponent, now int) {
	VatGrow(v, now)
	v.Sown, v.Grown, v.Last = true, 0, now
	v.TendedUntil = now + Get().Farm.TendTicks
}

// HarvestVat empties a ripe vat and starts it again, tended: what it
// gives (0 when it was not ripe). A plot is left to be sown again; its seed
// back is the caller's (CropOf(v).SeedBack).
func HarvestVat(v *components.VatComponent, now int) int {
	VatGrow(v, now)
	if !VatRipe(v) {
		return 0
	}
	_, n := YieldOf(v)
	v.Grown = 0
	if v.Plot {
		v.Sown = false
		v.TendedUntil = now
		return n
	}
	v.TendedUntil = now + Get().Farm.TendTicks
	return n
}

// VatLook is the vat's sprite now: "empty", "growing" or "ripe"; a plot's
// "tilled", "sprouting", "growing" or "ripe".
func VatLook(v *components.VatComponent) string {
	if v.Plot {
		switch {
		case !growing(v):
			return "tilled"
		case VatRipe(v):
			return "ripe"
		case VatPercent(v) >= Get().Farm.PlotGrowingAt:
			return "growing"
		}
		return "sprouting"
	}
	switch {
	case VatRipe(v):
		return "ripe"
	case VatPercent(v) >= Get().Farm.GrowingAt:
		return "growing"
	}
	return "empty"
}

// PlotStages are a plot's looks by column on the plot sheet.
var PlotStages = map[string]int{"tilled": 0, "sprouting": 1, "growing": 2, "ripe": 3}

// PlotSprite is a plot's or tray's sprite now (SpriteX, SpriteY) on the
// plot sheet: its look's column, its crop's row (the first crop's with
// none chosen).
func PlotSprite(v *components.VatComponent) (int, int) {
	f := &Get().Farm
	x := PlotStages[VatLook(v)] * 32
	if v.Tray {
		x += f.TrayColumn
	}
	row := 0
	if c := CropOf(v); c != nil {
		row = c.Row
	}
	return x, row * 32
}

// PlotTint is the colour a plot or tray is drawn in: its crop's tint,
// white for none.
func PlotTint(v *components.VatComponent) [3]int {
	if c := CropOf(v); c != nil && c.Tint != nil {
		return *c.Tint
	}
	return [3]int{255, 255, 255}
}

// VatWeariness is data/lives.json's farm.vat_weariness (stage 3; the
// owner: vat food is a little gross for most people, so it does not hold a
// happy mood for long). Foods are the vat's; past Grace of them in a row,
// Mood is PerMeal for each more, down to Max; one of Relief clears it.
// A person with an Unbothered trait minds none of it.
type VatWeariness struct {
	Foods      []string `json:"foods"`
	Relief     []string `json:"relief"`
	Grace      int      `json:"grace"`
	PerMeal    int      `json:"per_meal"`
	Max        int      `json:"max"`
	Mood       string   `json:"mood"`
	Unbothered []string `json:"unbothered"`
}

// VatUnbothered reports whether l minds vat food not at all.
func VatUnbothered(l *components.LifeComponent) bool {
	for _, t := range Get().Farm.VatWeariness.Unbothered {
		if HasTrait(l, t) {
			return true
		}
	}
	return false
}

// IsVatFood reports whether item is the vat's food.
func IsVatFood(item string) bool { return hasString(Get().Farm.VatWeariness.Foods, item) }

// NoteVatMeal counts a meal of item toward l's weariness of vat food: a vat
// food adds one, and past the grace sets the mood by how many; a relief
// clears both; anything else leaves them.
func NoteVatMeal(l *components.LifeComponent, item string, now int) {
	w := Get().Farm.VatWeariness
	if w.Mood == "" || l == nil || VatUnbothered(l) {
		return
	}
	switch {
	case hasString(w.Foods, item):
		l.VatMeals++
		if over := l.VatMeals - w.Grace; over > 0 {
			v := max(w.Max, w.PerMeal*over)
			ticks := 0
			if r, ok := Get().Mood.Reasons[w.Mood]; ok {
				ticks = r.Ticks
			}
			AddMoodValue(l, w.Mood, v, ticks, now)
		}
	case hasString(w.Relief, item):
		l.VatMeals = 0
		DropMood(l, w.Mood, now)
	}
}
