package game

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The observer soak (phase C1; the plan's "What a soak failure looks like"):
// ten New Expeditions, each landing a party of four on its start system with
// an opening kit (soakKit), the director running the settlement and
// the world stepped headless as the game's Update does. It measures what the
// director builds and how long the colony lasts, and fails on the thresholds
// below. It takes minutes, so it only runs with LP_SOAK=1 (make soak);
// LP_SOAK_SEEDS (count), LP_SOAK_SEED (the first) and LP_SOAK_TICKS shorten
// it.

const (
	soakParty = 4
	// Thresholds, recorded with the numbers in the plan's "Phase C1 as
	// built". A seed fails a milestone when it is not reached by its tick.
	soakBedBy      = 5000  // a bed the director ordered, built
	soakLockerBy   = 8000  // a storage container it ordered, built
	soakResearchBy = 15000 // a research order given
	// More than soakMaxMisses seeds missing any milestone fails the soak.
	soakMaxMisses = 2
	// Survival: fewer than soakMinAlive of the party alive at the end, in
	// more than soakMaxMisses seeds, fails.
	soakMinAlive = 3
)

// soakKit is beamed down with the party: the colony doctrine's expedition
// kit (data/factions.json, colony expedition.kit), wood for the first beds
// since materials stage 1, cloth since stage 2, metal (was metal ore) and
// stone for the smelter since stage 3, algae to the vat's first harvest
// since the director farms (the full soaks' food).
var soakKit = map[string]int{"metal": 30, "crystal": 15, "wood": 12, "cloth": 6, "stone": 10, "algae": 48}

type soakRow struct {
	Seed                         int64
	Bed, Locker, Bench, Lab, Res int // first tick reached, -1 never
	Alive5k, Alive10k, AliveEnd  int
	FirstDeath                   int
	Techs                        int
	Built                        map[string]int
	Cancelled                    int
	Stock                        map[string]int
	// The director digging (phase C2): stairs and tunnel orders, mine
	// orders, and structures built by 10k ticks and at the end.
	Stairs, Tunnel, Mines int
	Built10k, BuiltEnd    int
	// The colony's food (farmers by choice, 2026-12-13): the first tick
	// someone held Farmer, the share of samples a vat was growing (tended,
	// not ripe) of those it was unripe, the ticks a ripe vat stood
	// unharvested, harvests and their first tick, algae mash cooked, food
	// points eaten, and algae and mash in the stores at the end.
	FarmerAt, TendedPct, RipeWait int
	Harvests, FirstHarvest, Mash  int
	Eaten, AlgaeEnd, MashEnd      int
}

func TestObserverSoak(t *testing.T) {
	if os.Getenv("LP_SOAK") == "" {
		t.Skip("set LP_SOAK=1 (make soak) to run the observer soak")
	}
	seeds := envInt("LP_SOAK_SEEDS", 10)
	ticks := envInt("LP_SOAK_TICKS", 20000)
	useContentTables(t)
	useRealCosts(t)
	useObserver(t)
	loadTutorialData(t) // maps, biomes, scenarios for generated sites

	var rows []soakRow
	for _, seed := range soakSeeds("observer", seeds, envInt("LP_SOAK_SEED", 1)) { // LP_SOAK_SEED=3 LP_SOAK_SEEDS=1: seed 3 alone
		row := soakOne(t, seed, ticks)
		if soakRowOut(t, "observer", fmt.Sprint(seed), row) {
			continue // one process of make soak-observer: the join applies the thresholds
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return
	}
	observerSoakCheck(t, rows, ticks)
}

// TestObserverSoakJoin reads the rows a parallel make soak-observer wrote
// (LP_SOAK_ROWS) and prints and checks them as one run.
func TestObserverSoakJoin(t *testing.T) {
	var rows []soakRow
	if !soakRowsIn(t, "observer", &rows) {
		t.Skip("set LP_SOAK_ROWS (make soak-observer) to join a parallel observer soak")
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Seed < rows[j].Seed })
	observerSoakCheck(t, rows, envInt("LP_SOAK_TICKS", 20000))
}

// soakFull reports the full soak set (make soak-full: LP_SOAK_FULL=1), whose
// runs cover the days a check needs (a landing, a launch, a stay ending,
// nobody starving over days; day length plan, decision 9).
func soakFull() bool { return os.Getenv("LP_SOAK_FULL") != "" }

// soakSeeds is the seeds first.. of a soak, or the one LP_SOAK_ONLY names
// for it ("observer:3", "expedition:3").
func soakSeeds(kind string, n, first int) []int64 {
	if only, ok := strings.CutPrefix(os.Getenv("LP_SOAK_ONLY"), kind+":"); ok {
		if seed, err := strconv.ParseInt(only, 10, 64); err == nil {
			return []int64{seed}
		}
	}
	var out []int64
	for i := 0; i < n; i++ {
		out = append(out, int64(first+i))
	}
	return out
}

// observerSoakCheck prints the observer soak's table and applies its
// thresholds.
func observerSoakCheck(t *testing.T, rows []soakRow, ticks int) {
	t.Helper()
	t.Log("\n" + soakTable(rows, ticks))
	t.Log("\n" + soakFoodTable(rows))
	misses := 0
	for _, r := range rows {
		if miss(r.Bed, soakBedBy) || miss(r.Locker, soakLockerBy) || (ticks >= soakResearchBy && miss(r.Res, soakResearchBy)) {
			misses++
		}
	}
	dying := 0
	for _, r := range rows {
		if r.AliveEnd < soakMinAlive {
			dying++
		}
	}
	if dying > soakMaxMisses {
		t.Errorf("%d of %d seeds ended with fewer than %d alive; at most %d may", dying, len(rows), soakMinAlive, soakMaxMisses)
	}
	if misses > soakMaxMisses {
		t.Errorf("%d of %d seeds missed a milestone (bed by %d, storage by %d, research by %d); at most %d may",
			misses, len(rows), soakBedBy, soakLockerBy, soakResearchBy, soakMaxMisses)
	}
}

func miss(at, by int) bool { return at < 0 || at > by }

func soakOne(t *testing.T, seed int64, ticks int) soakRow {
	t.Helper()
	deterministicTaskStops(t) // same seed, same run (seedSimRand seeds the rest)
	isolateSettlements(t)
	c, wm, err := newExpedition(fmt.Sprintf("Soak %d", seed), seed, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	crew := soleShip(wm).colonists()
	for i := 0; i < soakParty && i < len(crew); i++ {
		if err := wm.BeamDown(crew[i]); err != nil {
			t.Fatal(err)
		}
	}
	ms, err := wm.EnterCurrent()
	if err != nil {
		t.Fatal(err)
	}
	// The opening kit a player beams down with the party (the tutorial
	// beams 10 metal): the director never beams, it builds from what is on
	// the site and what it mines.
	for bp, q := range soakKit {
		if err := wm.BeamResourceDown(bp, q); err != nil {
			t.Logf("seed %d: kit %s: %v", seed, bp, err)
		}
	}
	r := soakRow{Seed: seed, Bed: -1, Locker: -1, Bench: -1, Lab: -1, Res: -1, FirstDeath: -1, FarmerAt: -1, FirstHarvest: -1}
	_ = c
	food := soakFoodWatch(t, ms, &r)
	progress := soakProgress(fmt.Sprintf("observer:%d", seed), ticks)
	for tick := 1; tick <= ticks; tick++ {
		progress(tick)
		fspath.ResetFrameCounter() // the game's Update does this before each step
		ms.stepWorld()
		wm.TickBackground(ms)
		food.step(tick)
		if ms.tick%30 == 0 {
			ms.purgeCompletedTasks()
		}
		ms.advanceClock()
		if tick%50 != 0 && tick != ticks {
			continue
		}
		food.sample(tick)
		st := ms.settlementStats()
		if os.Getenv("LP_SOAK_DEBUG") != "" && tick%1000 == 0 {
			t.Logf("seed %d tick %d stats %+v stock %v", seed, tick, st, ms.buildEvalContext().ResourceCounts)
			if ms.director != nil {
				t.Logf("  log %v", ms.director.Log)
			}
			for _, e := range append(append([]*ecs.Entity(nil), ms.level.Entities...), ms.level.StaticEntities...) {
				if e != nil && (e.Blueprint == "bed" || e.Blueprint == "storage_locker") {
					if pc, ok := entityPos(e); ok {
						t.Logf("  %s at %d,%d,%d", e.Blueprint, pc.GetX(), pc.GetY(), pc.GetZ())
					}
				}
			}
			if os.Getenv("LP_SOAK_MAP") != "" {
				st := ms.MainSettlement
				for y := st.CenterY - 8; y <= st.CenterY+8; y++ {
					row := ""
					for x := st.CenterX - 12; x <= st.CenterX+12; x++ {
						ch := "."
						ti := ms.level.GetTileAt(x, y, st.CenterZ)
						if ti == nil {
							ch = " "
						} else if tl := ti.(*world.Tile); tl.Floor.IsEmpty() {
							ch = "_"
						} else if !tl.Middle.IsEmpty() && world.TileDefinitions[tl.Middle.Type].Solid {
							ch = "#"
						}
						if e := ms.level.GetSolidEntityAt(x, y, st.CenterZ); e != nil {
							ch = string(e.Blueprint[0])
						}
						for _, tk := range st.Tasks.GetTasks() {
							if tk.X == x && tk.Y == y {
								ch = "T"
							}
						}
						row += ch
					}
					t.Logf("  %d %s", y, row)
				}
			}
			for _, e := range colonyWorkers(ms) {
				pc, _ := entityPos(e)
				mem := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
				wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
				task := "none"
				if wc.CurrentTask != nil {
					task = fmt.Sprintf("%s@%d,%d", wc.CurrentTask.Action, wc.CurrentTask.X, wc.CurrentTask.Y)
				}
				t.Logf("  crew %s at %d,%d,%d state %s task %s bag %d", e.Blueprint, pc.GetX(), pc.GetY(), pc.GetZ(), mem.State, task,
					len(e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag))
			}
			for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
				t.Logf("  task %s @%d,%d,%d inprog=%v stopped=%v %+v", tk.Action, tk.X, tk.Y, tk.Z, tk.InProgress, tk.ManuallyStopped, tk.Data)
			}
		}
		first := func(at *int, ok bool) {
			if *at < 0 && ok {
				*at = tick
			}
		}
		first(&r.Bed, st.Built["bed"] > 0)
		first(&r.Locker, st.Built["storage_locker"] > 0)
		first(&r.Bench, st.Built["basic_workbench"] > 0)
		first(&r.Lab, st.Built["research_lab"] > 0)
		first(&r.Res, ms.director != nil && researchOrdered(ms.director.Ordered))
		first(&r.FirstDeath, st.Dead > 0)
		switch tick {
		case 5000:
			r.Alive5k = st.Alive
		case 10000:
			r.Alive10k = st.Alive
			r.Built10k = sumBuilt(st.Built)
		}
		if tick == ticks {
			r.AliveEnd, r.Techs, r.Built, r.Cancelled = st.Alive, st.Techs, st.Built, st.Cancelled
			r.Stock = ms.buildEvalContext().ResourceCounts
			r.BuiltEnd = sumBuilt(st.Built)
			r.AlgaeEnd, r.MashEnd = r.Stock["algae"], r.Stock["algae_mash"]
			food.end()
			if ms.director != nil {
				r.Stairs, r.Tunnel = ms.director.Ordered["dig:stairs"], ms.director.Ordered["dig:tunnel"]
				for k, v := range ms.director.Ordered {
					if strings.HasPrefix(k, "mine:") {
						r.Mines += v
					}
				}
			}
		}
	}
	ms.teardown()
	return r
}

func sumBuilt(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

func researchOrdered(m map[string]int) bool {
	for k := range m {
		if strings.HasPrefix(k, "research:") {
			return true
		}
	}
	return false
}

// soakFood watches an observer run's food: who farms, the vat, harvests,
// mash cooked, food eaten.
type soakFood struct {
	ms              *MainState
	r               *soakRow
	cooked          map[*task.Task]bool
	unripe, growing int
}

// soakFoodWatch starts the watch, counting harvests and food eaten through
// workerai's hooks (restored after).
func soakFoodWatch(t *testing.T, ms *MainState, r *soakRow) *soakFood {
	t.Helper()
	oldHarvest, oldAte := workerai.OnHarvest, workerai.OnAte
	t.Cleanup(func() { workerai.OnHarvest, workerai.OnAte = oldHarvest, oldAte })
	f := &soakFood{ms: ms, r: r, cooked: map[*task.Task]bool{}}
	workerai.OnHarvest = func(level *world.Level, vat *ecs.Entity, n int) {
		if oldHarvest != nil {
			oldHarvest(level, vat, n)
		}
		if level == ms.level {
			r.Harvests++
			if r.FirstHarvest < 0 {
				r.FirstHarvest = ms.tick
			}
		}
	}
	workerai.OnAte = func(level *world.Level, e *ecs.Entity, amount int) {
		if oldAte != nil {
			oldAte(level, e, amount)
		}
		if level == ms.level {
			r.Eaten += amount
		}
	}
	return f
}

// step counts algae mash cooked (a finished cook_algae, before the
// queue is purged).
func (f *soakFood) step(int) {
	if f.ms.MainSettlement == nil {
		return
	}
	for _, tk := range f.ms.MainSettlement.Tasks.GetTasks() {
		if cr, ok := tk.Data.(task_requests.CraftRequest); ok && tk.Completed && cr.RecipeID == "cook_algae" && !f.cooked[tk] {
			f.cooked[tk] = true
			f.r.Mash++
		}
	}
}

// sample notes who farms and how the vats stand.
func (f *soakFood) sample(tick int) {
	if f.r.FarmerAt < 0 {
		for _, e := range colonyWorkers(f.ms) {
			if l := components.LifeOf(e); l != nil && l.Job == farmJob {
				f.r.FarmerAt = tick
			}
		}
	}
	now := lives.Now()
	for _, vat := range workerai.Vats(f.ms.level) {
		v := components.VatOf(vat)
		if v.Plot {
			continue
		}
		if lives.VatRipe(v) {
			f.r.RipeWait += 50
			continue
		}
		f.unripe++
		if lives.VatTended(v, now) {
			f.growing++
		}
	}
}

func (f *soakFood) end() {
	if f.unripe > 0 {
		f.r.TendedPct = f.growing * 100 / f.unripe
	}
}

// soakFoodTable is the observer soak's second table: the colony's food.
func soakFoodTable(rows []soakRow) string {
	var b strings.Builder
	b.WriteString("| Seed | Farmer from | Vat tended % | Ripe unharvested | Harvests | First harvest (day) | Mash cooked | Eaten | Algae / mash at end |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|\n")
	at := func(n int) string {
		if n < 0 {
			return "—"
		}
		return strconv.Itoa(n)
	}
	for _, r := range rows {
		first := "—"
		if r.FirstHarvest >= 0 {
			first = fmt.Sprintf("%d (%.1f)", r.FirstHarvest, float64(r.FirstHarvest)/float64(lives.TicksPerDay))
		}
		fmt.Fprintf(&b, "| %d | %s | %d | %d | %d | %s | %d | %d | %d / %d |\n",
			r.Seed, at(r.FarmerAt), r.TendedPct, r.RipeWait, r.Harvests, first, r.Mash, r.Eaten, r.AlgaeEnd, r.MashEnd)
	}
	return b.String()
}

func soakTable(rows []soakRow, ticks int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "| Seed | Bed | Locker | Bench | Lab | Research | First death | Alive 5k | Alive 10k | Alive %d | Techs | Stairs | Tunnel | Mines | Built 10k / end | Built | Cancelled |\n", ticks)
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	at := func(n int) string {
		if n < 0 {
			return "—"
		}
		return strconv.Itoa(n)
	}
	for _, r := range rows {
		var built []string
		for k, v := range r.Built {
			built = append(built, fmt.Sprintf("%s %d", k, v))
		}
		sort.Strings(built)
		fmt.Fprintf(&b, "| %d | %s | %s | %s | %s | %s | %s | %d | %d | %d | %d | %d | %d | %d | %d / %d | %s | %d |\n",
			r.Seed, at(r.Bed), at(r.Locker), at(r.Bench), at(r.Lab), at(r.Res), at(r.FirstDeath),
			r.Alive5k, r.Alive10k, r.AliveEnd, r.Techs, r.Stairs, r.Tunnel, r.Mines, r.Built10k, r.BuiltEnd,
			strings.Join(built, ", "), r.Cancelled)
	}
	return b.String()
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v > 0 {
		return v
	}
	return def
}
