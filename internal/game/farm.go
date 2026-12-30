package game

import (
	"fmt"
	"log"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Farming, stage 1 (docs/brainstorm/farming_plan.md, docs/developer/
// farming.md): the algae vat, the Farmer, the food line.

// farmEvery is how often (ticks) a level's vats are brought up to date:
// their growth counted, their look set, a Farmer's work queued. Growth is
// by the clock, so the cadence changes only how soon the look and the
// queue catch up.
const farmEvery = 10

// farmJob is the job that tends the vats.
const farmJob = "farmer"

func init() {
	workerai.OnAte = func(level *world.Level, _ *ecs.Entity, amount int) {
		if lives.Now != nil {
			level.Food.NoteEaten(lives.Now()/lives.TicksPerDay, amount)
		}
	}
}

// stepFarms brings the level's vats up to date (from both the live and the
// background step, so a vat grows the same anywhere).
func (s *MainState) stepFarms() {
	if s.level == nil || lives.Now == nil || s.tick%farmEvery != 0 {
		return
	}
	f := lives.Get().Farm
	if f.Vat == "" {
		return
	}
	now := lives.Now()
	day := now / lives.TicksPerDay
	s.level.Food.Roll(day)
	for _, vat := range workerai.Vats(s.level) {
		v := components.VatOf(vat)
		st := s.MainSettlement
		if v.Owner != "" && (st == nil || v.Owner != st.Name) {
			st = settlement.Settlements[v.Owner] // a rival colony's: its own queue
		}
		if v.Plot && v.Crop == "" && st != nil {
			pickCrop(s.level, st, vat)
		}
		g := lives.GrowTicksOf(v)
		item, yield := lives.YieldOf(v)
		if grew := lives.VatGrow(v, now); grew > 0 && item != "" && lives.IsFood(v) {
			s.level.Food.NoteGrown(day, float64(grew)*float64(yield)/float64(g)/float64(lives.MealUnits(v)))
		}
		setVatLook(vat)
		if st != nil {
			workerai.QueueVatWork(s.level, st, vat, now)
		}
	}
}

// setVatLook draws a vat empty, growing or ripe, a plot or tray tilled,
// sprouting, growing or ripe in its crop's look.
func setVatLook(vat *ecs.Entity) {
	v := components.VatOf(vat)
	if v == nil || !vat.HasComponent(components.Appearance) {
		return
	}
	ac := vat.GetComponent(components.Appearance).(*components.AppearanceComponent)
	if v.Plot {
		ac.SpriteX, ac.SpriteY = lives.PlotSprite(v)
		t := lives.PlotTint(v)
		ac.R, ac.G, ac.B = uint8(t[0]), uint8(t[1]), uint8(t[2])
		return
	}
	at, ok := lives.Get().Farm.Looks[lives.VatLook(v)]
	if !ok {
		return
	}
	ac.SpriteX, ac.SpriteY = at[0], at[1]
}

// seedVat places the starting hull's algae vat (decision 7: every human
// ship starts with one).
func seedVat(lvl *world.Level, h *ship.Hull) {
	f := lives.Get().Farm
	if f.Vat == "" {
		return
	}
	at := h.VatSpot()
	e, err := factory.Create(f.Vat, at[0], at[1], at[2])
	if err != nil {
		log.Printf("[farm] vat: %v", err)
		return
	}
	lvl.AddEntity(e)
}

// farmersOn counts the people of the level holding the Farmer job.
func farmersOn(level *world.Level) int {
	n := 0
	for _, e := range level.Entities {
		if l := components.LifeOf(e); l != nil && l.Job == farmJob && !e.HasComponent(rlcomponents.Dead) && e.HasComponent(components.Worker) {
			n++
		}
	}
	return n
}

// peopleAwakeOn counts the living people on the level.
func peopleAwakeOn(level *world.Level) int {
	n := 0
	for _, e := range level.Entities {
		if components.LifeOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			n++
		}
	}
	return n
}

// foodLine is the level's food line for the dashboard (DRAFT): food grown
// against food eaten on the last whole day (today so far before one has
// passed), in meals, and why the vats are not growing when they are not.
// "" for a level with no vats and nobody eating.
func foodLine(where string, level *world.Level) string {
	if level == nil {
		return ""
	}
	vats := workerai.Vats(level)
	f := lives.Get().Farm
	worth := max(1, f.MealWorth)
	led := level.Food
	grown, eaten, when := led.Grown, led.Eaten, "today so far"
	if led.HasPrev {
		grown, eaten, when = led.PrevGrown, led.PrevEaten, "yesterday"
	}
	if len(vats) == 0 && eaten == 0 && grown == 0 && len(workerai.Troughs(level)) == 0 {
		return ""
	}
	line := fmt.Sprintf("%s food %s: %.1f meals grown, %.1f eaten", where, when, grown, float64(eaten)/float64(worth)) // DRAFT
	var why []string
	for _, w := range []string{vatTrouble(level, vats), penTrouble(level)} {
		if w != "" {
			why = append(why, w)
		}
	}
	if len(why) > 0 {
		line += " (" + strings.Join(why, ", ") + ")"
	}
	return line
}

// vatTrouble is the plain reason a level's vats, plots and trays are not
// growing (DRAFT), "" when they are or there are none.
func vatTrouble(level *world.Level, vats []*ecs.Entity) string {
	if len(vats) == 0 || lives.Now == nil {
		return ""
	}
	now := lives.Now()
	all, ripe, idle, sow, noSeed, noCrop := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	held := map[string]int{}
	if st := levelSettlement(level); st != "" {
		held = seedHeld(level, st)
	}
	work := 0
	for _, vat := range vats {
		v := components.VatOf(vat)
		k := growerKind(v)
		all[k]++
		switch {
		case lives.VatRipe(v):
			ripe[k]++
			work++
		case v.Plot && v.Crop == "":
			noCrop[k]++
		case lives.VatNeedsSowing(v) && held[v.Crop] == 0:
			noSeed[k]++
		case lives.VatNeedsSowing(v):
			sow[k]++
			work++
		case !lives.VatTended(v, now):
			idle[k]++
			work++
		}
	}
	var why []string
	say := func(counts map[string]int, one, many string) {
		if p, single := growerPhrase(counts); p != "" {
			if single {
				why = append(why, p+" "+one)
			} else {
				why = append(why, p+" "+many)
			}
		}
	}
	if work > 0 {
		if farmersOn(level) == 0 {
			say(all, "has no Farmer", "have no Farmer")
		} else {
			say(ripe, "waits to be harvested", "wait to be harvested")
			say(sow, "waits to be sown", "wait to be sown")
			say(idle, "waits to be tended", "wait to be tended")
		}
	}
	say(noSeed, "waits for seed", "wait for seed")
	say(noCrop, "has nothing it can grow", "have nothing they can grow")
	return strings.Join(why, ", ")
}

// levelSettlement is the name of the settlement whose stores a level's
// plots sow from: the owner of the level's first player-colony store.
func levelSettlement(level *world.Level) string {
	for _, e := range level.Entities {
		if v := components.VatOf(e); v != nil {
			continue
		}
		if e.HasComponent(components.Storage) {
			if o := e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy; o != "" && !strings.Contains(o, ":") {
				return o
			}
		}
	}
	return ""
}

// dashFoodLine is the dashboard's food line: the ship in view's, then the
// site it orbits when it has one (with no ship left, the last colony).
func (wm *WorldManager) dashFoodLine() string {
	var parts []string
	sh := wm.viewedShip()
	if lvl := sh.level(); lvl != nil {
		if l := foodLine(wm.shipWord(sh), lvl); l != "" {
			parts = append(parts, l)
		}
	}
	if cur := wm.site(); cur != nil && cur.level != nil && cur != sh.state() {
		if l := foodLine("Site", cur.level); l != "" {
			parts = append(parts, l)
		}
	}
	return strings.Join(parts, "      ")
}

// vatLines is the entity inspector's Vat section (DRAFT): how far it has
// grown, whether it is growing, and what it waits for.
func vatLines(level *world.Level, e *ecs.Entity) []string {
	v := components.VatOf(e)
	if v == nil || v.Plot {
		return nil
	}
	now := 0
	if lives.Now != nil {
		now = lives.Now()
	}
	f := lives.Get().Farm
	out := []string{fmt.Sprintf("Grown: %d%% (ripe in %d days of tending, %d %s a harvest)", lives.VatPercent(v), f.GrowDays, f.Yield, f.Crop)}
	switch {
	case lives.VatRipe(v):
		out = append(out, "Ripe: waiting for a Farmer to harvest it.")
	case lives.VatTended(v, now):
		out = append(out, "Tended: growing.")
	default:
		out = append(out, "Untended: not growing until a Farmer tends it.")
	}
	if level != nil {
		if n := farmersOn(level); n == 0 {
			out = append(out, "Nobody here is a Farmer.")
		} else {
			out = append(out, fmt.Sprintf("Farmers here: %d", n))
		}
	}
	return out
}
