package game

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// fightScene is the player's ship met by a rival of vessel, with awake
// people up, a gun in the start room and munitions.
func fightScene(t *testing.T, seed int64, vessel string, awake int) (*WorldManager, *playerShip) {
	t.Helper()
	c, wm, to := rivalTrip(t, seed, vessel, "survey")
	sh := soleShip(wm)
	x, y, _ := ship.HullCenter()
	kinds := []string{"autocannon"}
	if g := os.Getenv("LP_GUNS"); g != "" {
		kinds = strings.Split(g, ",")
	}
	placeEntity(t, sh.ms, kinds[0], x+2, y+3, ship.HullDeck) // a corner: not before the door
	if len(kinds) > 1 {
		placeEntity(t, sh.ms, kinds[1], x-2, y+3, ship.HullDeck)
	}
	if os.Getenv("LP_ARMOUR") != "" {
		arm := gunsCfg().Armour // her make stays: it is her deck's map too
		arm[sh.rec.Make] = arm["military"]
		t.Cleanup(func() { delete(arm, sh.rec.Make) })
	}
	wakeCrew(t, wm, awake)
	if os.Getenv("LP_SENSORS") != "" {
		placeEntity(t, sh.ms, "sensor_console", x-3, y-1, ship.HullDeck)
		workerai.SetJob(sh.colonists()[0], jobSensors)
	}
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

// aimNext is what the guns are aimed at now by LP_AIM: what to take out, in
// turn ("engines,guns"; "hull" to the end).
func aimNext(wm *WorldManager, plan string) string {
	her, _ := enemyOf(wm)
	for _, a := range strings.Split(plan, ",") {
		switch {
		case a == campaign.AimGuns && her.HerGunsLeft(len(wm.Campaign.Fight.Load)) > 0, a == campaign.AimEngines && her.HerEngines() > 0:
			return a
		}
	}
	return campaign.AimHull
}

// Set LP_FIGHTS=scout,transport,... to print how fights go, by vessel and seed;
// LP_AWAKE more people awake, LP_CLEAR with the rubble out of the doorways;
// LP_AIM=guns or engines,guns: what is aimed at, in turn, then the hull;
// LP_GUNS=autocannon,beam_lance what is aboard, one or two guns; LP_ARMOUR hers as a military ship's, LP_SENSORS a Sensors officer at a console;
// LP_FROM and LP_TO the seeds; LP_BRIEF without the clearing up after.
func TestFightTable(t *testing.T) {
	if os.Getenv("LP_FIGHTS") == "" {
		t.Skip("a measurement: LP_FIGHTS=scout")
	}
	awake, _ := strconv.Atoi(os.Getenv("LP_AWAKE"))
	for _, vessel := range strings.Split(os.Getenv("LP_FIGHTS"), ",") {
		from, to := 12, 22
		if n, err := strconv.Atoi(os.Getenv("LP_FROM")); err == nil {
			from = n
		}
		if n, err := strconv.Atoi(os.Getenv("LP_TO")); err == nil {
			to = n
		}
		for seed := int64(from); seed < int64(to); seed++ {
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
				wm.setAim(sh, aimNext(wm, os.Getenv("LP_AIM")))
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
			ticks, her := f.Ticks, wm.Campaign.ShipByID(f.EnemyID)
			herLine := fmt.Sprintf("her guns %d of %d, engines %.0f", her.HerGunsLeft(len(f.Load)), len(f.Load), her.HerEngines())
			ours := sh.rec.HullLeft()
			if os.Getenv("LP_BRIEF") == "" {
				shipTicks(wm, 6000)
			}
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
			t.Logf("%-9s class %-9s seed %d: %-9s %5d ticks, their shots %2d, hull %d, holes %d (open %d), theirs %s, %s; hurt %d down %d dead %d of %d; suited after %d, day %.1f; stations hit %v, no gun %d ticks, unmended %v",
				vessel, f.Class, seed, f.Ended, ticks, f.Shots, ours, sh.rec.Holes, breachesOn(sh.level()), hullText(her), herLine, hurt, down, dead, len(crew), suits, float64(wm.Campaign.StarDate), hits, outTicks, sh.damaged())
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
