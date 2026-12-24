package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/mlge/ecs"
)

// Aiming, and who else comes to a fight (ship_combat_plan.md, stage 1,
// piece 3a).

// shootAt fires shots at her as the guns do, aimed at aim, until done.
func shootAt(t *testing.T, wm *WorldManager, sh *playerShip, aim string, done func() bool) (marks int) {
	t.Helper()
	wm.setAim(sh, aim)
	her, ms := enemyOf(wm)
	kind := gunsCfg().Kinds["autocannon"]
	kind.Hull = 1 // her hull is another test's
	for i := 0; !done(); i++ {
		if i > 100 {
			t.Fatalf("a hundred shots at %q did not do it", aim)
		}
		on := wm.aimedShot(sh, her, kind)
		wm.strike(her, ms, kind, on)
		if on == "" {
			continue
		}
		marks++
		if at := her.HitAt[len(her.HitAt)-1]; on == campaign.AimEngines && ms.level.RoomAt(at[0], at[1], at[2]) != fightCfg().EngineRoom {
			t.Errorf("a hit on her engines landed in %q", ms.level.RoomAt(at[0], at[1], at[2]))
		}
	}
	return marks
}

// Silence her guns and she stops firing and tries to get away; her engines
// are not touched, and neither is anything with the aim at the hull.
func TestGunsSilencedSheRuns(t *testing.T) {
	wm, sh := quietFight(t, "military")
	wm.holdFire(sh, "")
	f := wm.Campaign.Fight
	her, _ := enemyOf(wm)
	n := 0
	shootAt(t, wm, sh, campaign.AimHull, func() bool { n++; return n > 20 })
	if her.GunHurt != nil || her.DriveHurt != 0 {
		t.Fatalf("aimed at the hull: guns %v, engines %v", her.GunHurt, her.DriveHurt)
	}
	her.HullLost = 0
	shootAt(t, wm, sh, campaign.AimGuns, func() bool { return her.HerGunsLeft(2) < 2 })
	f.Load = []float64{1e6, 1e6}
	shots := f.Shots
	shipTicks(wm, 20)
	if f.Shots != shots+1 || f.Flights != 0 {
		t.Errorf("one gun of two out: %d shots, %d tries to leave", f.Shots-shots, f.Flights)
	}
	shootAt(t, wm, sh, campaign.AimGuns, func() bool { return her.HerGunsLeft(2) == 0 })
	f.Load, shots = []float64{1e6, 1e6}, f.Shots
	shipTicks(wm, 20)
	if f.Shots != shots || f.Fleeing == 0 || her.DriveHurt != 0 {
		t.Errorf("silent: %d shots, fleeing %d, engines %.0f", f.Shots-shots, f.Fleeing, her.HerEngines())
	}
	if !f.On() {
		t.Error("silencing her ended the fight")
	}
}

// Her engines out she cannot get away, low hull or not, and goes on firing;
// with her guns silent too she is crippled, and boarded.
func TestEnginesOutSheFightsOn(t *testing.T) {
	wm, sh := quietFight(t, "military")
	wm.holdFire(sh, "")
	f := wm.Campaign.Fight
	her, _ := enemyOf(wm)
	f.Fleeing = 1000
	shootAt(t, wm, sh, campaign.AimEngines, func() bool { return her.HerEngines() <= 0 })
	her.HullLost = her.FullHull() - 5
	f.Load[0] = 1e6
	shots := f.Shots
	shipTicks(wm, 20)
	if !f.On() || f.Shots != shots+1 || f.Fleeing != 0 {
		t.Fatalf("engines out: ended %q, %d shots, fleeing %d", f.Ended, f.Shots-shots, f.Fleeing)
	}
	her.HullLost = 0
	shootAt(t, wm, sh, campaign.AimGuns, func() bool { return her.HerGunsLeft(2) == 0 })
	if got := fightOver(t, wm, 20); got != campaign.FightCrippled || her.HullLeft() <= 0 {
		t.Fatalf("no guns, no engines: ended %q, hull %d", got, her.HullLeft())
	}
	if err := wm.BeamDown(sh.colonists()[0]); err != nil {
		t.Errorf("board her: %v", err)
	}
}

// Damaged engines make her less likely to get away.
func TestDamagedEnginesHoldHer(t *testing.T) {
	left := func(hurt float64) (n int) {
		wm, sh := quietFight(t, "scout")
		wm.holdFire(sh, "")
		f := wm.Campaign.Fight
		her, _ := enemyOf(wm)
		her.HullLost, her.DriveHurt = her.FullHull()-5, hurt
		for i := 0; i < 60; i++ {
			f.Ended, f.Fleeing, f.Flights = "", 1, i
			sh.stationTicks = 0
			wm.stepFight(sh, nil)
			if f.Ended == campaign.FightTheyLeft {
				n++
				if err := wm.switchOrbit(sh, her.ID); err != nil {
					t.Fatal(err)
				}
			}
		}
		return n
	}
	whole, half := left(0), left(80)
	if whole <= half || whole == 0 {
		t.Errorf("away %d times of 60 with whole engines, %d with damaged", whole, half)
	}
}

// The sensors make more of the shots go where they are aimed, and the helm
// makes breaking off likelier; nobody there is as it was.
func TestWhatTheBridgeAdds(t *testing.T) {
	_, sh := quietFight(t, "scout")
	cfg := fightCfg()
	f := &campaign.Fight{Catch: 0.45}
	for _, c := range []struct{ staff, mark, fails float64 }{
		{0, cfg.OnMark, 0.45},
		{0.5, cfg.OnMark + cfg.SensorsMark/2, 0.45 - cfg.PilotBreak/2},
		{1, cfg.OnMark + cfg.SensorsMark, 0.45 - cfg.PilotBreak},
	} {
		sh.staff = map[string]float64{jobSensors: c.staff, jobPilot: c.staff}
		if got := sh.markShare(); got != c.mark {
			t.Errorf("sensors at %.1f: %.2f on the mark, want %.2f", c.staff, got, c.mark)
		}
		if got := sh.breakFails(f); got != c.fails {
			t.Errorf("helm at %.1f: fails %.3f, want %.3f", c.staff, got, c.fails)
		}
	}
	if f.Catch = 0.02; sh.breakFails(f) != 0.02 {
		t.Error("a Pilot makes an easy escape harder")
	}
}

// Every gun gets somebody in a fight; with a way to the tactical console one
// person works them all. It ends with the fight.
func TestGunnerForEveryGun(t *testing.T) {
	for _, console := range []bool{false, true} {
		wm, sh := fightScene(t, 12, "military", 0)
		x, y, _ := ship.HullCenter()
		placeEntity(t, sh.ms, "autocannon", x-2, y+3, ship.HullDeck)
		want := 2
		if console {
			placeEntity(t, sh.ms, gunConsole, x-3, y, ship.HullDeck)
			want = 1
		}
		mustFight(t, wm)
		for i := range wm.Campaign.Fight.Load {
			wm.Campaign.Fight.Load[i] = -1e9
		}
		shipTicks(wm, 700)
		worked, shares := 0, sh.gunShares()
		for _, g := range sh.guns() {
			if shares[placeOf(g)] == 1 {
				worked++
			}
		}
		if got := workerai.WorkingAs(sh.level(), sh.name(), jobGunner); got != want || worked != 2 {
			t.Errorf("console %v: %d gunners, %d guns worked", console, got, worked)
		}
		if sh.patchCalled == nil {
			t.Error("nobody stands by to patch")
		}
		wm.endFight(sh, campaign.FightBrokeOff, "")
		shipTicks(wm, 20)
		for _, e := range sh.colonists() {
			if c := components.LifeOf(e).Called; c == jobGunner {
				t.Errorf("%s still called to the guns", colonistName(e))
			}
		}
	}
}

// Someone to patch comes before a second Gunner, and a second Gunner goes to
// mend when there is nobody else.
func TestPatchAndMendBeforeASecondGunner(t *testing.T) {
	wm, sh := fightScene(t, 12, "military", 0)
	x, y, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "autocannon", x-2, y+3, ship.HullDeck)
	clearDoorways(sh)
	for _, e := range sh.colonists()[3:] {
		sh.level().RemoveEntity(e)
	}
	mustFight(t, wm)
	for i := range wm.Campaign.Fight.Load {
		wm.Campaign.Fight.Load[i] = -1e9
	}
	shipTicks(wm, 300)
	if sh.patchCalled == nil || len(sh.moreGunners) != 1 {
		t.Fatalf("three awake: patching %v, %d more gunners", sh.patchCalled != nil, len(sh.moreGunners))
	}
	mustHit(t, sh, "drive")
	shipTicks(wm, 150)
	if sh.mendCalled == nil || sh.patchCalled == nil || len(sh.moreGunners) != 0 {
		t.Errorf("with the drive hit: mending %v, patching %v, %d more gunners", sh.mendCalled != nil, sh.patchCalled != nil, len(sh.moreGunners))
	}
}

// The Pilot and the Sensors officer, off shift, come to their posts for a
// fight and go back to their own hours; nobody without the job is sent, and
// they are the last taken for anything else.
func TestBridgeCalledToAFight(t *testing.T) {
	for _, held := range []bool{true, false} {
		wm, sh := fightScene(t, 12, "scout", 0)
		x, y, _ := ship.HullCenter()
		placeEntity(t, sh.ms, "helm", x+2, y-1, ship.HullDeck)
		placeEntity(t, sh.ms, "sensor_console", x-3, y-1, ship.HullDeck)
		people := sh.colonists()
		who := map[string]*ecs.Entity{jobPilot: people[0], jobSensors: people[1]}
		if held {
			for job, e := range who {
				workerai.SetJob(e, job)
			}
			offShift(t, wm, people[0])
		}
		mustFight(t, wm)
		for i := range wm.Campaign.Fight.Load {
			wm.Campaign.Fight.Load[i] = -1e9
		}
		shipTicks(wm, 700)
		for job, e := range who {
			if got := sh.staffOf(job); held && got != 1 || !held && got != 0 {
				t.Errorf("held %v: %s staffed %.1f", held, job, got)
			}
			if held && (e == sh.gunCalled || e == sh.patchCalled) {
				t.Errorf("the %s was taken for other work with others free", job)
			}
		}
		if held && len(sh.bridgeCalled) == 0 {
			t.Error("nobody was called to the bridge")
		}
		wm.endFight(sh, campaign.FightBrokeOff, "")
		for job, e := range who {
			if l := components.LifeOf(e); held && (l.Called != "" || l.Job != job) {
				t.Errorf("after the fight the %s is called %q, job %q", job, l.Called, l.Job)
			}
		}
	}
}

// Out of a fight none of it runs: the order to fire on an empty ship calls
// one person for two guns, nobody comes to the bridge and there is no aim.
func TestDerelictCallsNobodyMore(t *testing.T) {
	wm, sh, target, _, people := gunScene(t, 5, 40)
	at := placeOf(sh.guns()[0])
	placeEntity(t, sh.ms, "autocannon", at[0]-3, at[1], at[2])
	placeEntity(t, sh.ms, "helm", at[0]-3, at[1]-2, at[2])
	workerai.SetJob(people[0], jobPilot)
	offShift(t, wm, people[0])
	mustFire(t, wm, sh)
	wm.setAim(sh, campaign.AimGuns)
	for i := 0; i < 700; i++ {
		shipTicks(wm, 1)
		if len(sh.moreGunners)+len(sh.bridgeCalled) != 0 || len(called(sh)) > 1 {
			t.Fatalf("tick %d: %d called", i, len(called(sh)))
		}
	}
	if target.Hits == 0 || target.GunHurt != nil || target.DriveHurt != 0 {
		t.Errorf("%d hits, guns %v, engines %.0f", target.Hits, target.GunHurt, target.DriveHurt)
	}
	if v := sh.ms.gunPanelView(); strings.Contains(panelWords(v), "Aim at") {
		t.Error("the panel offers an aim at an empty ship")
	}
	if workerai.PhaseOf(people[0]) == lives.PhaseWork {
		t.Error("the Pilot is at work off shift")
	}
}

// panelWords is every word of a panel.
func panelWords(v gui.PanelView) string {
	var out []string
	for _, r := range v.Rows {
		out = append(append(out, r.Label), r.Lines...)
	}
	return strings.Join(out, "\n")
}

// The panel's three aims: one chosen, a click changes it, and the plan marks
// her engine room for someone at the sensors.
func TestAimFromThePanel(t *testing.T) {
	wm, sh := quietFight(t, "military")
	her, ms := enemyOf(wm)
	on := func() string {
		for _, r := range sh.ms.gunPanelView().Rows {
			for _, c := range r.Choices {
				if c.On {
					return c.Label
				}
			}
		}
		return ""
	}
	if on() != "Hull" {
		t.Errorf("a fight begins aimed at %q", on())
	}
	plan := func(share float64) int {
		sh.staff = map[string]float64{jobSensors: share}
		return wm.deckPlan(sh, her, wm.Campaign.Locations[her.ID], ms).Count(gui.PlanAim)
	}
	if plan(1) != 0 {
		t.Error("her engine room is marked with the aim at the hull")
	}
	for _, a := range []string{"Guns", "Engines"} {
		if !sh.ms.gunPanelAction(aimAction+strings.ToLower(a)) || on() != a {
			t.Errorf("aimed at %s, the panel says %q", a, on())
		}
	}
	if wm.Campaign.Fight.Aim != campaign.AimEngines || plan(0) != 0 || plan(0.5) == 0 {
		t.Errorf("aim %q, engine room marked %d and %d", wm.Campaign.Fight.Aim, plan(0), plan(0.5))
	}
	her.DriveHurt, her.GunHurt = 40, map[string]float64{campaign.HerGun(0): 75}
	if w := panelWords(sh.ms.gunPanelView()); !strings.Contains(w, "1 of 2 firing") || !strings.Contains(w, "engines: 60") {
		t.Errorf("the panel says:\n%s", w)
	}
}

// The aim and what it did to her are in the save.
func TestAimSaved(t *testing.T) {
	wm, sh := quietFight(t, "military")
	wm.setAim(sh, campaign.AimEngines)
	her, _ := enemyOf(wm)
	her.DriveHurt, her.GunHurt = 40, map[string]float64{campaign.HerGun(1): 75}
	loaded := reloadCampaign(t, wm)
	her, _ = enemyOf(loaded)
	if loaded.Campaign.Fight.Aim != campaign.AimEngines || her.HerEngines() != 60 || her.HerGunsLeft(2) != 1 {
		t.Errorf("after a load: aim %q, engines %.0f, %d guns", loaded.Campaign.Fight.Aim, her.HerEngines(), her.HerGunsLeft(2))
	}
}
