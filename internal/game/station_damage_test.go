package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/workerai"
)

// What a fight breaks aboard, and who mends it (ship_combat_plan.md, stage
// 1, piece 2b).

// mustHit damages the station of kind aboard sh.
func mustHit(t *testing.T, sh *playerShip, kind string) {
	t.Helper()
	if _, err := sh.hitStation(kind); err != nil {
		t.Fatal(err)
	}
}

// quietFight is a fight in which the other ship never fires.
func quietFight(t *testing.T, vessel string) (*WorldManager, *playerShip) {
	t.Helper()
	wm, sh := fightScene(t, 12, vessel, 0)
	clearDoorways(sh)
	mustFight(t, wm)
	for i := range wm.Campaign.Fight.Load {
		wm.Campaign.Fight.Load[i] = -1e9
	}
	return wm, sh
}

// A hit damages a station only in the room it lands in, one of them.
func TestHitDamagesItsOwnRoom(t *testing.T) {
	_, sh := quietFight(t, "scout")
	comps := findCompartments(sh.level(), sh.mapHull(sh.level()))
	rooms := map[int]bool{}
	for _, st := range sh.hittable() {
		rooms[comps.at(st.at[0], st.at[1], st.at[2])] = true
	}
	empty, struck := 0, 0
	rng := hitSource(1, sh.rec)
	for _, at := range hullDeck(sh.level()) {
		room := comps.at(at[0], at[1], at[2])
		got := sh.damageStation(at, rng) != ""
		if got && !rooms[room] {
			t.Fatalf("a hit at %v damaged a station of another room", at)
		}
		if got {
			struck++
		} else {
			empty++
		}
	}
	if struck == 0 || empty == 0 {
		t.Errorf("%d tiles with a station to hit in their room, %d without", struck, empty)
	}
}

// A gun knocked out does not fire until someone called to it has mended it;
// then it fires, and all is whole in the end at no cost.
func TestGunKnockedOutIsMended(t *testing.T) {
	wm, sh := quietFight(t, "transport")
	enemy, _ := enemyOf(wm)
	for i := 0; i < 3000 && enemy.Hits == 0; i++ {
		shipTicks(wm, 1)
	}
	metal := sh.aboard("metal")
	mustHit(t, sh, "gun")
	mustHit(t, sh, "gun")
	if out, of := sh.gunsOut(); out != of || !strings.Contains(wm.gunStates(sh)[0].State, "knocked out") {
		t.Fatalf("%d of %d guns out", out, of)
	}
	if a, ok := gunsEmergency(sh.ms); !ok || !strings.Contains(a.Text, "KNOCKED OUT") {
		t.Errorf("the alert says %q", a.Text)
	}
	from := enemy.Hits
	shipTicks(wm, 300)
	if enemy.Hits != from {
		t.Error("a gun knocked out fired")
	}
	if sh.mendCalled == nil && !workerai.AtWorkAs(sh.level(), sh.name(), jobEngineer) {
		t.Error("nobody called to mend it")
	}
	for i := 0; i < 4000 && enemy.Hits == from; i++ {
		shipTicks(wm, 1)
	}
	if enemy.Hits == from {
		t.Fatal("the gun never fired again")
	}
	if got := sh.aboard("metal"); got != metal {
		t.Errorf("%d metal aboard, %d before the mending", got, metal)
	}
}

// Of two guns out, the one someone is at is mended first, and the alert does
// not call the guns firing while it is out.
func TestMannedGunIsMendedFirst(t *testing.T) {
	wm, sh := quietFight(t, "transport")
	placeEntity(t, sh.ms, "autocannon", 0, 0, 0) // out in space: nobody comes to it
	enemy, _ := enemyOf(wm)
	for i := 0; i < 3000 && enemy.Hits == 0; i++ {
		shipTicks(wm, 1)
	}
	for _, st := range sh.hittable() {
		if st.kind == "gun" {
			st.land()
			st.land()
		}
	}
	shipTicks(wm, 10)
	if a, _ := gunsEmergency(sh.ms); !strings.Contains(a.Text, "KNOCKED OUT") {
		t.Errorf("the alert says %q", a.Text)
	}
	from := enemy.Hits
	for i := 0; i < 2500 && enemy.Hits == from; i++ {
		shipTicks(wm, 1)
	}
	if out, _ := sh.gunsOut(); enemy.Hits == from || out != 1 {
		t.Errorf("%d hits since, %d guns out", enemy.Hits-from, out)
	}
}

// The order of mending: a gun that is out, the drive, life support (at its
// own unit), then the rest.
func TestMendingOrder(t *testing.T) {
	wm, sh := quietFight(t, "transport")
	wm.holdFire(sh, "")
	for _, k := range []string{"shield", "air", "drive", "gun", "gun"} {
		mustHit(t, sh, k)
	}
	r := sh.rec
	var order []string
	seen := map[string]bool{}
	note := func(k string, done bool) {
		if done && !seen[k] {
			seen[k] = true
			order = append(order, k)
		}
	}
	for i := 0; i < 12000 && sh.damaged(); i++ {
		shipTicks(wm, 1)
		out, _ := sh.gunsOut()
		note("gun fires", out == 0)
		note("drive", r.DriveHurt == 0)
		note("air", r.AirHurt == 0)
		note("shield", r.ShieldHurt == 0)
		note("gun whole", len(r.GunHurt) == 0)
	}
	if got := strings.Join(order, ", "); got != "gun fires, drive, air, shield, gun whole" {
		t.Errorf("mended in order: %s", got)
	}
	shipTicks(wm, 20)
	if sh.mendCalled != nil {
		t.Error("still called to mend with nothing damaged")
	}
	if sh.driveCondition() < 99 || sh.shieldCondition() < 99 {
		t.Errorf("drive %.1f, shield %d", sh.driveCondition(), sh.shieldCondition())
	}
}

// With two awake, the one who patches mends too while there is no hole they
// can reach, and a hole comes first.
func TestTwoAwakeMendAndPatch(t *testing.T) {
	wm, sh := fightScene(t, 12, "transport", 0)
	clearDoorways(sh)
	nobodyAwake(sh)
	mustFight(t, wm)
	wm.Campaign.Fight.Load[0] = -1e9
	shipTicks(wm, 400)
	if len(sh.colonists()) != 2 || sh.patchCalled == nil {
		t.Fatalf("%d awake", len(sh.colonists()))
	}
	second := sh.patchCalled
	mustHit(t, sh, "drive")
	shipTicks(wm, 200)
	if sh.mendCalled != second || sh.patchCalled != nil {
		t.Fatal("the one standing by does not mend")
	}
	x, y, z := sh.hull().Center()
	holes := openHull(sh.level(), sh.patchableDeck(hullDeck(sh.level())), [3]int{x, y, z}, 1, hitSource(1, sh.rec))
	for _, h := range holes {
		orderPatch(sh.ms.MainSettlement, sh.level(), h[0], h[1], h[2], nil)
	}
	shipTicks(wm, 200)
	if sh.patchCalled != second || sh.mendCalled != nil {
		t.Error("a hole in reach does not come before the mending")
	}
	for i := 0; i < 6000 && (len(sh.breaches()) > 0 || sh.damaged()); i++ {
		shipTicks(wm, 1)
	}
	if len(sh.breaches()) > 0 || sh.damaged() {
		t.Errorf("%d holes, damaged %v", len(sh.breaches()), sh.damaged())
	}
}

// A damaged drive makes breaking off likelier to fail; at nothing it makes
// no FTL hop, and regular speed still goes.
func TestDamagedDrive(t *testing.T) {
	wm, sh := quietFight(t, "scout")
	f := wm.Campaign.Fight
	if got := sh.breakFails(f); got != f.Catch {
		t.Errorf("a sound drive: fails %.2f, met %.2f", got, f.Catch)
	}
	last := f.Catch
	for sh.driveCondition() > 0 {
		if ftlRefuses(sh, campaign.ModeFTL) != "" {
			t.Fatal("FTL refused with some drive left")
		}
		mustHit(t, sh, "drive")
		if got := sh.breakFails(f); got <= last && got < fightCfg().CatchMost {
			t.Errorf("drive %.0f: fails %.2f, was %.2f", sh.driveCondition(), got, last)
		}
		last = sh.breakFails(f)
	}
	if ftlRefuses(sh, campaign.ModeFTL) == "" || ftlRefuses(sh, campaign.ModeRegular) != "" {
		t.Error("a drive at nothing: FTL allowed, or regular speed refused")
	}
	if sh.breakFails(&campaign.Fight{Catch: 0.95}) != 0.95 {
		t.Error("the damage made a hopeless try likelier to work")
	}
}

// Hits put life support no lower than wear does: stale air, never none.
func TestDamagedLifeSupport(t *testing.T) {
	_, sh := quietFight(t, "scout")
	floor := lifeSupportCfg().Floor
	for i := 0; i < 10; i++ {
		_, _ = sh.hitStation("air")
		if c := sh.airCondition(); c < floor {
			t.Fatalf("life support at %.1f, floor %.1f", c, floor)
		}
	}
	if !sh.airStale() || sh.airCondition() != floor {
		t.Errorf("life support %.1f after ten hits", sh.airCondition())
	}
}

// The wear of the drive and life support is the same with damage and
// without, and with none nothing here acts.
func TestDamageLeavesWearAlone(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	run := func(drive, air float64) (float64, float64) {
		r := sh.rec
		r.DriveWear, r.AirWear, r.DriveHurt, r.AirHurt = 10, 10, drive, air
		r.Transit = &campaign.Transit{Mode: campaign.ModeRegular}
		sh.staff = map[string]float64{}
		for i := 0; i < 24; i++ {
			wm.mendDamage(sh, history.TicksPerDay/24)
			wm.upkeep(sh, history.TicksPerDay/24)
			wm.upkeepAir(sh, history.TicksPerDay/24)
		}
		r.Transit = nil
		return r.DriveWear, r.AirWear
	}
	d0, a0 := run(0, 0)
	d1, a1 := run(40, 25)
	if d0 != d1 || a0 != a1 {
		t.Errorf("wear %.3f and %.3f without damage, %.3f and %.3f with it", d0, a0, d1, a1)
	}
	sh.rec.DriveHurt, sh.rec.AirHurt = 0, 0
	shipTicks(wm, 2000)
	if r := sh.rec; sh.damaged() || sh.mendCalled != nil || r.GunHurt != nil || r.ShieldHurt != 0 {
		t.Error("damage, or someone called to mend, with no fight")
	}
	for _, e := range sh.colonists() {
		if components.LifeOf(e).Called != "" {
			t.Errorf("%s is called", colonistName(e))
		}
	}
}

// Damage is saved.
func TestDamageSaved(t *testing.T) {
	wm, sh := quietFight(t, "scout")
	for _, k := range []string{"gun", "drive", "air", "shield"} {
		mustHit(t, sh, k)
	}
	was, shield := *sh.rec, sh.shieldCondition()
	got := soleShip(reloadCampaign(t, wm))
	r := got.rec
	if r.DriveHurt != was.DriveHurt || r.AirHurt != was.AirHurt || r.ShieldHurt != was.ShieldHurt || got.shieldCondition() != shield || len(r.GunHurt) != 1 || got.gunCondition(got.guns()[0]) != 100-fightCfg().GunHurt {
		t.Errorf("after a load: %+v", r)
	}
}
