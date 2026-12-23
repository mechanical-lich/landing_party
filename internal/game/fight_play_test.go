package game

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// fightScene is the player's ship met by a rival of vessel, with awake
// people up, a gun in the start room and munitions.
func fightScene(t *testing.T, seed int64, vessel string, awake int) (*WorldManager, *playerShip) {
	t.Helper()
	c, wm, to := rivalTrip(t, seed, vessel, "survey")
	sh := soleShip(wm)
	x, y, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "autocannon", x+2, y+3, ship.HullDeck) // a corner: not before the door
	wakeCrew(t, wm, awake)
	if sh.addToHold("munitions", 40) != 40 {
		t.Fatal("no room for munitions")
	}
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	if !c.Encounter.Pending() {
		t.Fatal("no encounter")
	}
	return wm, sh
}

// mustFight answers Contact with Fight.
func mustFight(t *testing.T, wm *WorldManager) {
	t.Helper()
	if _, err := wm.AnswerEncounter(campaign.AnswerFight); err != nil {
		t.Fatalf("fight: %v", err)
	}
	if !wm.Campaign.Fight.On() {
		t.Fatal("no fight under way")
	}
}

// Set LP_FIGHTS=scout,transport,... to print how fights go, by vessel and seed;
// LP_AWAKE more people awake, LP_CLEAR with the rubble out of the doorways.
func TestFightTable(t *testing.T) {
	if os.Getenv("LP_FIGHTS") == "" {
		t.Skip("a measurement: LP_FIGHTS=scout")
	}
	awake, _ := strconv.Atoi(os.Getenv("LP_AWAKE"))
	for _, vessel := range strings.Split(os.Getenv("LP_FIGHTS"), ",") {
		for seed := int64(12); seed < 22; seed++ {
			wm, sh := fightScene(t, seed, vessel, awake)
			if wm.Campaign.FleetByID("fl777") == nil {
				continue // gone by the time of the meeting
			}
			if os.Getenv("LP_CLEAR") != "" {
				clearDoorways(sh)
			}
			mustFight(t, wm)
			crew := sh.colonists()
			f := wm.Campaign.Fight
			hits, r := map[string]int{}, sh.rec
			was, wasHits, outTicks := [4]float64{}, 0, 0
			for i := 0; i < 30000 && f.On(); i++ {
				shipTicks(wm, 1)
				if r.Hits != wasHits { // at most one station a hit
					wasHits = r.Hits
					guns := 0.0
					for _, v := range r.GunHurt {
						guns += v
					}
					for k, v := range [4]float64{guns, r.DriveHurt, r.AirHurt, r.ShieldHurt} {
						if v > was[k] {
							hits[[4]string{"gun", "drive", "air", "shield"}[k]]++
						}
					}
				}
				was = [4]float64{0, r.DriveHurt, r.AirHurt, r.ShieldHurt}
				for _, v := range r.GunHurt {
					was[0] += v
				}
				if out, of := sh.gunsOut(); out == of {
					outTicks++
				}
			}
			ticks := f.Ticks
			shipTicks(wm, 6000)
			hurt, dead, down := 0, 0, 0
			for _, e := range crew {
				if e.HasComponent(rlcomponents.Dead) || !sh.has(e) {
					dead++
				} else if wc, ok := e.GetComponent(components.Wounds).(*components.WoundsComponent); ok && len(wc.List) > 0 {
					hurt++
					if wc.Down {
						down++
					}
				}
			}
			suits := 0
			for _, e := range sh.colonists() {
				if components.LifeOf(e).FightSuit {
					suits++
				}
			}
			t.Logf("%-9s class %-9s seed %d: %-9s %5d ticks, their shots %2d, hull %d, holes %d (open %d), theirs %s; hurt %d down %d dead %d of %d; suited after %d, day %.1f; stations hit %v, no gun %d ticks, unmended %v",
				vessel, f.Class, seed, f.Ended, ticks, f.Shots, sh.rec.HullLeft(), sh.rec.Holes, breachesOn(sh.level()), hullText(wm.Campaign.ShipByID(f.EnemyID)), hurt, down, dead, len(crew), suits, float64(wm.Campaign.StarDate), hits, outTicks, sh.damaged())
		}
	}
}

// clearDoorways takes the rubble out of the doorways of sh.
func clearDoorways(sh *playerShip) {
	for _, dw := range sh.hull().Doorways() {
		if tl := sh.level().GetTilePtr(dw.X, dw.Y, ship.HullDeck); tl != nil && !tl.Middle.IsEmpty() {
			sh.level().ClearMiddle(dw.X, dw.Y, ship.HullDeck)
		}
	}
}
