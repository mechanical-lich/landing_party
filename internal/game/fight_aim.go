package game

import (
	"fmt"
	"hash/fnv"
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// Aiming in a fight (docs/brainstorm/ship_combat_plan.md, stage 1, piece
// 3a). One choice for the ship (Fight.Aim): her hull, her guns or her
// engines. A shot takes its hull; a share of those aimed at her guns or
// engines go where they are aimed (markShare), and take off one gun or the
// engines, and only a part of the hull (mark_hull). Both are numbers on her record (Ship.GunHurt by HerGun,
// DriveHurt): there is no gun on her deck, and a hit on her engines lands in
// her engine room. A gun out is silent; with none left she tries to get
// away; with her engines at nothing she cannot, but fires on; with neither
// she is crippled (stepFight). Rolls are from a source of their own.

// aims is the choices, in the panel's order, with their words (DRAFT).
var aims = []struct{ Aim, Label string }{
	{campaign.AimHull, "Hull"},
	{campaign.AimGuns, "Guns"},
	{campaign.AimEngines, "Engines"},
}

// setAim aims sh's guns at aim for the rest of the fight.
func (wm *WorldManager) setAim(sh *playerShip, aim string) {
	if wm.fighting(sh) {
		wm.Campaign.Fight.Aim = aim
	}
}

// markShare is the share of sh's aimed shots that go where they are aimed.
func (sh *playerShip) markShare() float64 {
	cfg := fightCfg()
	return min(cfg.OnMark+cfg.SensorsMark*sh.staffOf(jobSensors), 1)
}

// aimedShot is a shot of a gun of kind from sh on rec, the ship she fights:
// what of hers it takes its mark on, and has now hurt; "" for her hull, a
// shot off its mark, or nothing left there to hit.
func (wm *WorldManager) aimedShot(sh *playerShip, rec *campaign.Ship, kind campaign.GunKind) string {
	f := wm.Campaign.Fight
	if f.Aim == campaign.AimHull {
		return ""
	}
	h := fnv.New64a()
	fmt.Fprintf(h, "aim:%d:%s:%d", wm.Campaign.Seed, rec.ID, rec.Hits)
	if rand.New(rand.NewSource(int64(h.Sum64()))).Float64() >= sh.markShare() {
		return ""
	}
	say := func(line string) { wm.report(sh, wm.shipWord(sh), line, false) }
	switch f.Aim {
	case campaign.AimEngines:
		if rec.HerEngines() <= 0 {
			return ""
		}
		if rec.DriveHurt = min(rec.DriveHurt+kind.EnginesHurt, 100); rec.HerEngines() <= 0 {
			say("Her engines are out: she cannot get away.") // DRAFT
		}
		return campaign.AimEngines
	case campaign.AimGuns:
		for i := range f.Load {
			if rec.HerGunOut(i) {
				continue
			}
			if rec.GunHurt == nil {
				rec.GunHurt = map[string]float64{}
			}
			k := campaign.HerGun(i)
			rec.GunHurt[k] = min(rec.GunHurt[k]+kind.GunsHurt, 100)
			switch left := rec.HerGunsLeft(len(f.Load)); {
			case !rec.HerGunOut(i):
			case left == 0:
				say("Her guns are silent.") // DRAFT
			default:
				say(fmt.Sprintf("One of her guns is silent: %d still firing.", left)) // DRAFT
			}
			return campaign.AimGuns
		}
	}
	return ""
}

// engineRoom is the tiles of deck in the engine room on lvl; none on a deck
// with no room of that name (a grey saucer).
func engineRoom(lvl *world.Level, deck [][3]int) [][3]int {
	var out [][3]int
	for _, t := range deck {
		if lvl.RoomAt(t[0], t[1], t[2]) == fightCfg().EngineRoom {
			out = append(out, t)
		}
	}
	return out
}

// herState is the other ship's guns and engines for the panel (DRAFT).
func (wm *WorldManager) herState(rec *campaign.Ship) []string {
	of := len(wm.Campaign.Fight.Load)
	guns := fmt.Sprintf("Her guns: %d of %d firing.", rec.HerGunsLeft(of), of) // DRAFT
	if rec.HerGunsLeft(of) == 0 {
		guns = "Her guns: silent." // DRAFT
	}
	engines := fmt.Sprintf("Her engines: %d.", int(rec.HerEngines())) // DRAFT
	if rec.HerEngines() <= 0 {
		engines = "Her engines: out. She cannot get away." // DRAFT
	}
	return []string{guns, engines}
}

// aimLine says what the shots do as they are aimed now (DRAFT).
func (wm *WorldManager) aimLine(sh *playerShip, rec *campaign.Ship) string {
	mark := int(sh.markShare()*100 + 0.5)
	switch f := wm.Campaign.Fight; {
	case f.Aim == campaign.AimGuns && rec.HerGunsLeft(len(f.Load)) == 0:
		return "Her guns are out: aim elsewhere." // DRAFT
	case f.Aim == campaign.AimEngines && rec.HerEngines() <= 0:
		return "Her engines are out: aim elsewhere." // DRAFT
	case f.Aim != campaign.AimHull:
		return fmt.Sprintf("%d shots in 100 go where they are aimed.", mark) // DRAFT
	}
	return ""
}
