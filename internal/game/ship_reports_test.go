package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// A ship's reports (multiple_ships_plan.md, stage 6, decisions 19, 20, 22
// and 26): kept in the ship's log, naming the ship with two or more; a
// death, someone starving, a break-out and a route stopped short end a
// fast forward.

// underWayFF sets the first ship off at regular speed, so a journey is
// under way, with the player's fast forward on.
func underWayFF(t *testing.T, wm *WorldManager, w *remoteWorld, first *playerShip) {
	t.Helper()
	if err := wm.ViewShip(first.rec.ID); err != nil {
		t.Fatal(err)
	}
	if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	wm.SetFastForward(true)
	if !wm.FastForwarding() {
		t.Fatal("setup: no fast forward")
	}
}

// killAboard has e die where it stands, as the debug kill does.
func killAboard(e *ecs.Entity) {
	if e.HasComponent(rlcomponents.Health) {
		e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health = 0
	}
	e.AddComponent(&rlcomponents.DeadComponent{})
}

func TestDeathAboardShipOutOfSightReported(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm := w.wm
	underWayFF(t, wm, w, first)
	victim := second.colonists()[0]
	name := colonistName(victim)
	if !woundDeathAboard(victim) {
		t.Error("a person aboard a ship is not aboard for the wound line")
	}
	if woundDeathAboard(w.colony[0]) {
		t.Error("a person on the colony is aboard for the wound line")
	}
	killAboard(victim)
	for i := 0; i < 5; i++ {
		wm.TickBackground(nil)
	}
	want := name + " has died aboard the " + second.title()
	if !strings.Contains(lastReport(second), want) {
		t.Fatalf("report %q, want %q", lastReport(second), want)
	}
	if wm.fastForward || !wm.autoHeld {
		t.Error("a death aboard did not stop the fast forward")
	}
}

func TestStarvingAboardReportedOncePerBout(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm, c := w.wm, w.c
	underWayFF(t, wm, w, first)
	e := second.colonists()[0]
	nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
	step := func(n int) {
		for i := 0; i < n; i++ {
			c.StarTick = (c.StarTick/shipWatchEvery + 1) * shipWatchEvery
			wm.watchShips()
		}
	}
	count := func() int {
		n := 0
		for _, r := range second.rec.Reports {
			if strings.Contains(r.Text, "starving") {
				n++
			}
		}
		return n
	}
	need := starvingReportTicks() / shipWatchEvery
	nc.Hunger = nc.StarveThreshold + 1
	step(need - 1)
	if count() != 0 {
		t.Fatal("reported before the threshold")
	}
	step(1)
	if count() != 1 || !strings.Contains(lastReport(second), colonistName(e)+" is starving aboard the "+second.title()) {
		t.Fatalf("after the threshold: %d reports, last %q", count(), lastReport(second))
	}
	if wm.fastForward {
		t.Error("starving did not stop the fast forward")
	}
	step(3 * need)
	if count() != 1 {
		t.Fatalf("reported again in the same bout: %d", count())
	}
	nc.Hunger = 0 // fed: the bout is over
	step(1)
	nc.Hunger = nc.StarveThreshold + 1
	step(need)
	if count() != 2 {
		t.Errorf("a second bout: %d reports", count())
	}
}

// After a load, someone already starving aboard is not reported again
// (their bout is not in the save); once fed, a new bout is reported, and
// so is someone who starts starving after the load.
func TestStarvingAtLoadNotReportedAgain(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm, c := w.wm, w.c
	underWayFF(t, wm, w, first)
	people := second.colonists()
	if len(people) < 2 {
		t.Fatal("the second ship needs two aboard")
	}
	a, b := people[0], people[1]
	na := a.GetComponent(components.Needs).(*components.NeedsComponent)
	nb := b.GetComponent(components.Needs).(*components.NeedsComponent)
	step := func(n int) {
		for i := 0; i < n; i++ {
			c.StarTick = (c.StarTick/shipWatchEvery + 1) * shipWatchEvery
			wm.watchShips()
		}
	}
	reports := func(e *ecs.Entity) int {
		n := 0
		for _, r := range second.rec.Reports {
			if strings.Contains(r.Text, "starving") && strings.Contains(r.Text, colonistName(e)) {
				n++
			}
		}
		return n
	}
	need := starvingReportTicks() / shipWatchEvery
	na.Hunger = na.StarveThreshold + 1
	wm.resumedFromSave()
	step(3 * need)
	if reports(a) != 0 {
		t.Fatalf("someone starving at the load was reported again: %d", reports(a))
	}
	nb.Hunger = nb.StarveThreshold + 1
	step(need)
	if reports(b) != 1 {
		t.Errorf("someone starving after the load: %d reports, want 1", reports(b))
	}
	na.Hunger = 0 // fed: the bout is over
	step(1)
	na.Hunger = na.StarveThreshold + 1
	step(need)
	if reports(a) != 1 {
		t.Errorf("a new bout after the load: %d reports, want 1", reports(a))
	}
}

// A stop holds the fast forward that runs by itself, until the player sets
// it again.
func TestReportHoldsTheFastForward(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm := w.wm
	underWayFF(t, wm, w, first)
	wm.report(second, "Alert", "Something.", true)
	if wm.fastForward || !wm.autoHeld || wm.AutoForward() || wm.FastForwarding() {
		t.Fatalf("held: ff %v held %v auto %v", wm.fastForward, wm.autoHeld, wm.AutoForward())
	}
	wm.SetFastForward(true)
	if !wm.fastForward || wm.autoHeld || !wm.FastForwarding() {
		t.Error("set again, the fast forward did not run")
	}
	wm.report(second, "Ship", "A quiet line.", false)
	if !wm.fastForward {
		t.Error("a line that does not stop stopped the fast forward")
	}
}

func TestBreakOutReportedAndStops(t *testing.T) {
	_, wm, loc, ms, party := colonyDeckScene(t, 2, 3)
	wm.forceSurrender = "yes"
	sh := claimNow(t, wm, loc, ms, party[0])
	for _, e := range sh.colonists() {
		e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = sleepingTask()
	}
	wm.forceBreakOut = "yes"
	wm.fastForward = true
	onHour(wm)
	wm.stepPrisoners()
	if !shipLogHas(sh, "may break out") || !strings.Contains(lastReport(sh), "broke out") {
		t.Fatalf("log %+v", sh.rec.Reports)
	}
	if wm.fastForward {
		t.Error("a break-out did not stop the fast forward")
	}
}

// With one ship: the same log and stops, no ship named.
func TestOneShipLogAndDeath(t *testing.T) {
	playedJourneys(t)
	w := newRemoteWorld(t, 42)
	ownCampaignFolder(t, w.c)
	wm := w.wm
	sh := soleShip(wm)
	if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(lastReport(sh), "Under way to") {
		t.Errorf("departure not logged: %q", lastReport(sh))
	}
	wm.SetFastForward(true)
	victim := sh.colonists()[0]
	killAboard(victim)
	for i := 0; i < 5; i++ {
		wm.TickBackground(nil)
	}
	if got := lastReport(sh); got != colonistName(victim)+" has died." {
		t.Errorf("one ship's death line %q", got)
	}
	if wm.fastForward {
		t.Error("a death aboard did not stop the fast forward")
	}
}

// The Ships tab: a ship's unread lines on its row, the ship in view's log
// below, read once shown; Next ship puts the next in view with its log.
func TestShipsTabLog(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm := w.wm
	wm.logShip(second, "Something happened.", false)
	wm.logShip(first, "Here too.", false)
	p := newShipsPanel(w.c, wm)
	if !strings.HasPrefix(p.list.Items[1], "  (1 new) ") || strings.Contains(p.list.Items[0], "new)") {
		t.Fatalf("rows %q", p.list.Items)
	}
	if first.rec.UnreadReports() != 0 || p.logNew != 1 || !strings.Contains(p.logList.Items[0], "Here too.") {
		t.Errorf("the ship in view's log: unread %d, new %d, %q", first.rec.UnreadReports(), p.logNew, p.logList.Items)
	}
	p.nextShip()
	if wm.viewedShip() != second || second.rec.UnreadReports() != 0 || !strings.Contains(p.logList.Items[0], "Something happened.") {
		t.Errorf("next ship: in view %v, unread %d, %q", wm.viewedShip().title(), second.rec.UnreadReports(), p.logList.Items)
	}
	// A line while the tab is up shows at once.
	wm.logShip(first, "Later.", false)
	p.Update()
	if !strings.HasPrefix(p.list.Items[0], "  (1 new) ") {
		t.Errorf("rows after a new line %q", p.list.Items)
	}
}

// With no food aboard the ship says a person is starving, and stops the fast
// forward, while they still have health to lose: starving kills a healthy
// person in about 200 ticks, so the wait has to be shorter than that.
func TestStarvingReportedBeforeTheyDie(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	noFoodAboard(sh.level())
	e := sh.colonists()[0]
	nc := needsOf(e)
	nc.Hunger = nc.StarveThreshold - 1
	reported := func() bool {
		for _, r := range sh.rec.Reports {
			if strings.Contains(r.Text, colonistName(e)+" is starving") {
				return true
			}
		}
		return false
	}
	for i := 0; i < 1000 && !reported() && !e.HasComponent(rlcomponents.Dead); i++ {
		wm.fastForward = true
		shipTicks(wm, 1)
	}
	if !reported() || e.HasComponent(rlcomponents.Dead) {
		t.Fatalf("reported %v, dead %v", reported(), e.HasComponent(rlcomponents.Dead))
	}
	if h := hpOf(e); h.Health < h.MaxHealth/2 {
		t.Errorf("reported with %d of %d health left", h.Health, h.MaxHealth)
	}
	if wm.fastForward {
		t.Error("the report did not stop the fast forward")
	}
}
