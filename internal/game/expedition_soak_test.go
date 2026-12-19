package game

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
)

// The expedition soak (observer runs; docs/developer/factions.md, "Observer
// mode"): ten observer runs at Rival factions 2 (the hive and a mirror,
// whose ship flies by the same table), nobody at the controls. The world
// steps as the dashboard does until the expedition fleet lands on a site;
// then the viewer opens that planet (View) and it steps live, the
// settlement director running the expedition's colony, for the rest of
// LP_SOAK_TICKS. It runs with the observer soak (make soak).

const (
	// More than expSoakMaxMisses seeds that never land, or that end with
	// fewer than expSoakMinAlive of the expedition alive, fail; a jump that
	// leaves the fuel under the reserve fails in any seed.
	expSoakMaxMisses = 2
	expSoakMinAlive  = 3
)

type expSoakRow struct {
	Seed            int64
	LandTick        int // -1 never
	Site, Tier      string
	Crew, Alive     int
	Builds, Orders  int
	FuelEnd         int
	Broke           bool
	Mirror          map[string]int // the mirror ships' lift-offs by why
	Day             int
	LastMove, Where string
}

func TestExpeditionSoak(t *testing.T) {
	if os.Getenv("LP_SOAK") == "" {
		t.Skip("set LP_SOAK=1 (make soak) to run the expedition soak")
	}
	seeds := envInt("LP_SOAK_SEEDS", 10)
	ticks := envInt("LP_SOAK_TICKS", 20000)
	var rows []expSoakRow
	for _, seed := range soakSeeds("expedition", seeds, envInt("LP_SOAK_SEED", 1)) {
		row := expSoakOne(t, seed, ticks)
		if soakRowOut(t, "expedition", fmt.Sprint(seed), row) {
			continue // one process of make soak-expedition: the join applies the thresholds
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return
	}
	expSoakCheck(t, rows, ticks)
}

// TestExpeditionSoakJoin reads the rows a parallel make soak-expedition
// wrote (LP_SOAK_ROWS) and prints and checks them as one run.
func TestExpeditionSoakJoin(t *testing.T) {
	var rows []expSoakRow
	if !soakRowsIn(t, "expedition", &rows) {
		t.Skip("set LP_SOAK_ROWS (make soak-expedition) to join a parallel expedition soak")
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Seed < rows[j].Seed })
	expSoakCheck(t, rows, envInt("LP_SOAK_TICKS", 20000))
}

// expSoakCheck prints the expedition soak's table and applies its
// thresholds.
func expSoakCheck(t *testing.T, rows []expSoakRow, ticks int) {
	t.Helper()
	t.Log("\n" + expSoakTable(rows, ticks))
	noLand, dying := 0, 0
	for _, r := range rows {
		if r.LandTick < 0 {
			noLand++
		}
		if r.Alive < expSoakMinAlive {
			dying++
		}
		if r.Broke {
			t.Errorf("seed %d: the expedition's fuel fell under the reserve after a jump", r.Seed)
		}
	}
	// The landing (day 4 by the table) and the landed colony's survival take
	// days: the full set's checks alone (make soak-full; day length plan,
	// decision 9). The quick set (about a day) checks the fuel.
	if !soakFull() {
		t.Logf("quick soak: the landing and survival checks are the full set's (make soak-full-expedition)")
		return
	}
	if noLand > expSoakMaxMisses {
		t.Errorf("%d of %d seeds never landed; at most %d may", noLand, len(rows), expSoakMaxMisses)
	}
	if dying > expSoakMaxMisses {
		t.Errorf("%d of %d seeds ended with fewer than %d of the expedition alive; at most %d may", dying, len(rows), expSoakMinAlive, expSoakMaxMisses)
	}
}

func expSoakOne(t *testing.T, seed int64, ticks int) expSoakRow {
	t.Helper()
	deterministicTaskStops(t) // same seed, same run (seedSimRand seeds the rest)
	c, wm := observerRunWorld(t, seed, 2)
	reserve := campaign.PlayerDoctrine(c).Expedition.FuelReserve
	r := expSoakRow{Seed: seed, LandTick: -1, Mirror: map[string]int{}}
	launched := map[string]bool{}
	watch := func() {
		for i := range c.Flights() {
			f := c.Flights()[i]
			if f.Landed() || f.LastMove == "" {
				continue
			}
			k := fmt.Sprintf("%s@%d", f.ID, f.LaunchDay)
			if launched[k] {
				continue
			}
			launched[k] = true
			if f.IsExpedition() && f.Presence.Fuel < reserve {
				r.Broke = true
			}
			if f.Presence.Doctrine == campaign.RivalColonyDoctrine {
				r.Mirror[f.LastMove]++
			}
		}
	}
	progress := soakProgress(fmt.Sprintf("expedition:%d", seed), ticks)
	tick := 0
	for ; tick < ticks; tick++ {
		progress(tick)
		flyDashboard(wm, 1, nil)
		watch()
		if f := c.Expedition(); f != nil && f.Landed() && c.Locations[f.LandedID].HasSite() {
			r.LandTick, r.Site = tick, f.LandedID
			r.Crew = f.Presence.Population
			break
		}
	}
	name := campaign.ExpeditionFaction + ":" + r.Site
	if r.Site != "" {
		r.Tier = c.LocationTier(c.Locations[r.Site])
		ms, err := wm.ViewLocation(r.Site)
		if err != nil {
			t.Fatal(err)
		}
		done := tick
		stepLevel(ms, ticks-tick, func(int) { watch(); done++; progress(done) })
		r.Alive = len(settlementWorkers(ms.level, name))
		if dir := ms.factionDirectors[name]; dir != nil {
			for k, v := range dir.Ordered {
				r.Orders += v
				if strings.HasPrefix(k, "build:") {
					r.Builds += v
				}
			}
			if os.Getenv("LP_SOAK_DEBUG") != "" {
				t.Logf("seed %d director: %v\n%s", seed, dir.Ordered, strings.Join(dir.Log, "\n"))
			}
		}
		ms.openDashboard()
	}
	if f := c.Expedition(); f != nil {
		r.FuelEnd, r.LastMove = f.Presence.Fuel, f.LastMove
		r.Where = f.LandedID
		if !f.Landed() {
			r.Where = "> " + f.ToID
		}
	}
	r.Day = c.Day()
	progress(ticks) // a run that never lands, or lands on no site
	return r
}

func expSoakTable(rows []expSoakRow, ticks int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "expedition soak, %d ticks (land@: tick of the first landing, -1 never; alive: the expedition's colony at the end; mir t/s/f: mirror lift-offs by table or pack-up, stay over, fallback)\n", ticks)
	fmt.Fprintf(&b, "%5s %6s %8s %7s %5s %5s %6s %6s %5s %4s %9s  %s\n",
		"seed", "land@", "site", "tier", "crew", "alive", "builds", "orders", "fuel", "day", "mir t/s/f", "where")
	for _, r := range rows {
		mir := fmt.Sprintf("%d/%d/%d", r.Mirror["table"]+r.Mirror["pack_up"], r.Mirror["stay"], r.Mirror["fallback"])
		fmt.Fprintf(&b, "%5d %6d %8s %7s %5d %5d %6d %6d %5d %4d %9s  %s\n",
			r.Seed, r.LandTick, r.Site, r.Tier, r.Crew, r.Alive, r.Builds, r.Orders, r.FuelEnd, r.Day, mir, r.Where)
	}
	return b.String()
}
