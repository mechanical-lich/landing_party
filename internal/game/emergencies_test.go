package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// The emergencies aboard, in one place (ship_combat_plan.md, stage 1, piece
// 3b).

func emergencyKeys(wm *WorldManager, sh *playerShip) []string {
	var out []string
	for _, e := range wm.emergencies(sh) {
		out = append(out, e.Key)
	}
	slices.Sort(out)
	return out
}

// Each kind is in the list while it lasts, the alerts show it, and the log
// has one line as it begins and one as it ends.
func TestEmergenciesBeginAndEnd(t *testing.T) {
	wm, sh := quietFight(t, "scout")
	wm.holdFire(sh, "")
	if k := emergencyKeys(wm, sh); len(k) != 0 {
		t.Fatalf("a sound ship has %v", k)
	}
	shipTicks(wm, 20)
	e := sh.colonists()[0]
	wounds.Inflict(e, "cut", "grave", "test", 1)
	sh.rec.HullLost = sh.rec.FullHull() - 10
	sh.rec.DriveHurt = 40
	for _, g := range sh.guns() {
		sh.rec.GunHurt = map[string]float64{gunKey(placeOf(g)): 100}
	}
	want := []string{"damage", "down", "guns", "hull"}
	if k := emergencyKeys(wm, sh); !slices.Equal(k, want) {
		t.Fatalf("emergencies %v, want %v", k, want)
	}
	shown := alertKeys(sh.ms.shipAlerts())
	for _, k := range append(want, "fight") {
		if !slices.Contains(shown, k) {
			t.Errorf("no alert for %s: %v", k, shown)
		}
	}
	shipTicks(wm, 20)
	for _, l := range []string{" is down.", "The hull is nearly gone.", "No gun aboard can fire."} {
		if !shipLogHas(sh, l) {
			t.Errorf("the log does not say %q", l)
		}
	}
	n := len(sh.rec.Reports)
	shipTicks(wm, 20)
	for _, r := range sh.rec.Reports[min(n, len(sh.rec.Reports)):] {
		if r.Text == "The hull is nearly gone." || r.Text == "No gun aboard can fire." {
			t.Errorf("told again: %q", r.Text)
		}
	}
	sh.rec.HullLost = 0
	shipTicks(wm, 20)
	if slices.Contains(emergencyKeys(wm, sh), "hull") {
		t.Error("the hull is whole and still an emergency")
	}
}

// Out of a fight nobody is told of a gun, and the log says nothing: of what
// is wrong now, only somebody down shows.
func TestNoFightNoNewEmergencies(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	if _, err := wm.AnswerEncounter(campaign.AnswerParley); err != nil {
		t.Fatal(err)
	}
	takeMunitions(sh, sh.munitions())
	shipTicks(wm, 100)
	if k := emergencyKeys(wm, sh); len(k) != 0 {
		t.Errorf("a sound ship has %v", k)
	}
	wounds.Inflict(sh.colonists()[0], "cut", "grave", "test", 1)
	n := len(sh.rec.Reports)
	shipTicks(wm, 100)
	if k := emergencyKeys(wm, sh); !slices.Equal(k, []string{"down"}) {
		t.Errorf("emergencies %v, want somebody down", k)
	}
	if sh.emergencies != nil {
		t.Error("a ship in no fight is watched")
	}
	for _, r := range sh.rec.Reports[min(n, len(sh.rec.Reports)):] {
		if r.Text == "No gun aboard can fire." || strings.HasSuffix(r.Text, " is down.") {
			t.Errorf("told %q", r.Text)
		}
	}
}

// Somebody down shows on their own ship's deck with no fight ever fought, at
// their place, and goes as they get up or die. Nobody of another people's
// counts, and a site shows no such line.
func TestSomebodyDownShows(t *testing.T) {
	useContentTables(t)
	_, wm := newSetupRun(t, 101, expedition.Picks{Vessel: "colony", Crew: "standard"})
	sh := soleShip(wm)
	wakeCrew(t, wm, 3)
	down := func() *shipAlert {
		for _, a := range sh.ms.shipAlerts() {
			if a.Key == "down" {
				return &a
			}
		}
		return nil
	}
	if wm.Campaign.Fight != nil || down() != nil {
		t.Fatal("somebody is down before anyone is hurt")
	}
	people := sh.colonists()
	wounds.Inflict(people[0], "cut", "serious", "test", 1)
	if down() != nil {
		t.Error("the hurt on their feet count")
	}
	wounds.Inflict(people[0], "cut", "grave", "test", 1)
	wounds.Inflict(people[1], "break", "grave", "test", 1)
	a := down()
	if a == nil || a.Text != "DOWN: 2 OF THE CREW" || a.At == nil || *a.At != placeOf(people[0]) {
		t.Fatalf("two down: %+v", a)
	}
	people[1].GetComponent(components.Settlement).(*components.SettlementComponent).Name = "Others"
	if a := down(); a == nil || a.Text != "DOWN: 1 OF THE CREW" {
		t.Errorf("one of another people's down beside them: %+v", a)
	}
	if a := (&MainState{wm: wm}).shipAlerts(); a != nil {
		t.Errorf("off the ship: %v", alertKeys(a))
	}
	components.WoundsOf(people[0]).Down = false
	if down() != nil {
		t.Error("still shown when they are up")
	}
	components.WoundsOf(people[0]).Down = true
	people[0].AddComponent(&rlcomponents.DeadComponent{})
	if down() != nil {
		t.Error("the dead count")
	}
}

// The fight's alert has the under fire icon, drawn, and its line keeps its
// place with it.
func TestFightAlertIcon(t *testing.T) {
	_, sh := quietFight(t, "scout")
	for _, l := range sh.ms.alertLayout() {
		if l.alert == nil || l.alert.Key != "fight" {
			continue
		}
		if l.alert.Icon == nil || !drawn(t, "assets/interface/icons.png", l.alert.Icon[0], l.alert.Icon[1], 16) {
			t.Errorf("the fight's line has icon %v", l.alert.Icon)
		}
		if l.x < alertLeft || l.x+l.w != alertRight || l.w < len(l.text)*alertCharW*alertScale+alertIcon {
			t.Errorf("the line is at %d, %d wide", l.x, l.w)
		}
		return
	}
	t.Error("no line for the fight")
}
