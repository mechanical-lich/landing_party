package game

import (
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/state"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// Interception on the game side (phase D; docs/developer/factions.md,
// "Interception"). Travel looks for a ship the jump meets (the campaign's
// DetectInterception) before the jump's days pass; on arrival the encounter
// waits for an answer in a popup that stops the clock, like an incident.
// Boarding builds the ship's deck as an encounter location and takes the
// player into orbit of it; the fight is an ordinary landing.

// noteInterception records the encounter a jump met, if none is pending,
// and announces it. Observer mode answers Evade at once.
func (wm *WorldManager) noteInterception(e *campaign.Encounter) {
	c := wm.Campaign
	if e == nil || wm.encounterShip(e) == nil && !shiplessRun() {
		return // none, or the ship that met it is gone
	}
	if c.Fight.On() || c.Encounter.Pending() {
		if c.Fight.On() || wm.manyShips() {
			c.EncounterQueue = append(c.EncounterQueue, e) // another ship's, in turn (stage 3), saved (stage 6)
		}
		return
	}
	c.Encounter = e
	d := campaign.LoadFactionData().Doctrine(e.Doctrine)
	if d == nil {
		c.Encounter = nil
		return
	}
	message.PostMessage("Alert", wm.encounterLine(e))
	wm.logShip(wm.encounterShip(e), wm.encounterLine(e), false) // the ship's log (stage 6)
	log.Printf("[faction] interception: %s (%s) near %s", e.FleetID, e.At, e.LocationID)
	if shiplessRun() {
		// An observer run has no player ship to meet one (only Travel
		// detects interceptions); kept as a guard: Evade at once, never a
		// popup addressed to a player who is not there.
		if _, err := wm.answerEncounter(campaign.AnswerEvade); err != nil {
			log.Printf("[faction] observer evade: %v", err)
			c.Encounter = nil
		}
		message.PostMessage("Observer", "Interception: evaded.")
	}
}

// encounterText is the popup's line: what was met, and where.
func encounterText(c *campaign.Campaign, e *campaign.Encounter) string {
	d := campaign.LoadFactionData().Doctrine(e.Doctrine)
	if d == nil {
		return "A ship."
	}
	what := shipWord(d, e)
	who := d.MorphAt(nil).Singular
	if v := c.RivalVessel(e.Faction); v != nil {
		// A human rival's vessel, named at Contact (expedition_setup_plan.md,
		// stage 4): "A human expedition's military ship".
		if fd := campaign.LoadFactionData().Doctrine(c.DoctrineOf(e.Faction)); fd != nil {
			who = fd.MorphAt(nil).Singular // the faction's own word: "human expedition"
		}
		who, what = who+"'s", v.Short
	}
	where := ""
	if loc := c.Locations[e.LocationID]; loc != nil {
		where = loc.Name
	}
	if e.At == "orbit" {
		return fmt.Sprintf("A %s %s waits in orbit of %s.", who, what, where)
	}
	return fmt.Sprintf("A %s %s crosses your path on the way to %s.", who, what, where)
}

// shipWord is the ship's class: its tier's name, "mothership", or "ship".
func shipWord(d *campaign.Doctrine, e *campaign.Encounter) string {
	switch {
	case e.Mothership:
		return "mothership"
	case d.TierName(e.Tier) != "":
		return d.TierName(e.Tier)
	}
	return "ship"
}

// AnswerEncounter answers the pending encounter: an evasion takes its fuel
// from the hold (what there is); a boarding (or a failed evasion) travels
// to the boarded ship's deck at no cost and returns its level to switch to.
func (wm *WorldManager) AnswerEncounter(answer string) (*MainState, error) {
	if answer == campaign.AnswerFight {
		return wm.startFight()
	}
	boarded, err := wm.answerEncounter(answer)
	if err != nil || !boarded {
		return nil, err
	}
	return wm.EnterCurrent()
}

// answerEncounter is AnswerEncounter without entering the boarded deck:
// it reports whether the ship is now in orbit of one (observer mode stays
// where the viewer is).
func (wm *WorldManager) answerEncounter(answer string) (bool, error) {
	c := wm.Campaign
	if c.Encounter.Pending() && wm.encounterShip(c.Encounter) == nil && !shiplessRun() {
		c.Encounter = nil // the ship that met it is gone: nobody to answer for
		return false, errNoShip
	}
	e, err := c.AnswerEncounter(answer)
	if err != nil {
		return false, err
	}
	// The ship that met it answers, pays and is boarded (Travel, below):
	// the one the encounter names (multiple_ships_plan.md, stage 2), else
	// the ship in view.
	sh := wm.encounterShip(e)
	if e.FuelCost > 0 {
		hold := storage.ShipProvider{Level: sh.level()}
		owners := []string{sh.name()}
		have := storage.CountResource(hold, owners, "fuel")
		storage.Deduct(hold, owners, map[string]int{"fuel": min(have, e.FuelCost)})
	}
	switch e.Outcome {
	case "evaded":
		message.PostMessage("Star Map", fmt.Sprintf("Evaded, at %d fuel.", e.FuelCost))
		return false, nil
	case "parleyed":
		message.PostMessage("Star Map", "They let you pass.")
		if text := c.RivalMissionText(e.Faction); text != "" {
			// A human rival tells what it was sent to do (stage 4).
			c.LearnRivalMission(e.Faction)
			message.PostMessage("Star Map", "They hail you: "+text+" They came late, as you did.") // DRAFT
		}
		return false, nil
	case "caught":
		message.PostMessage("Alert", "They caught you: prepare to board.")
	}
	if e.BoardingID == "" {
		return false, nil
	}
	if sh != nil && sh != wm.viewedShip() {
		wm.view.ship = sh.rec.ID // the boarded ship comes into view
	}
	if err := wm.travel(sh, e.BoardingID); err != nil {
		return false, err
	}
	return true, nil
}

// boardingCrew are the blueprints that fight aboard a boarded ship of
// doctrine d: its crew blueprints' fighting forms ("greenish_crew" fights
// as the scenario's "greenish"), or the doctrine's boarders.
func boardingCrew(d *campaign.Doctrine, n int) []string {
	var out []string
	if d.Settlement != nil {
		for _, bp := range d.Settlement.CrewBlueprints(n) {
			out = append(out, strings.TrimSuffix(bp, "_crew"))
		}
	}
	return out
}

// materialiseBoarding builds a boarded ship's deck, once: the ship's hull
// (crashed_ship by its class, docked: no furrow) sealed, with one airlock,
// its crew armed with their own AI and tagged as the fleet's, and its hold
// (a mothership's hoard) in a locker aboard as loot.
func materialiseBoarding(c *campaign.Campaign, loc *campaign.Location, level *world.Level) {
	b := loc.Boarding
	if b == nil || b.Built || level == nil {
		return
	}
	if b.Derelict {
		materialiseDerelict(c, loc, level) // a derelict adrift: no crew (derelict_adrift.go)
		return
	}
	fd := campaign.LoadFactionData()
	d := fd.Doctrine(b.Doctrine)
	if d == nil {
		return
	}
	f := c.FleetByID(b.FleetID)
	cx, cy, cz := level.GetWidth()/2+6, level.GetHeight()/2, level.SurfaceZ
	if pts := level.Regions["boarding_ship"]; len(pts) > 0 {
		cx, cy, cz = pts[0][0], pts[0][1], pts[0][2]
	}
	w, h := 29, 17
	// A living rival's ship: its plain hull, no derelict look (looks none).
	params := map[string]any{"class": b.Class, "damage": "1", "crew": "dead", "frame": "station", "z": cz, "looks": "none"}
	if b.Class == "scout" {
		w, h = 15, 11
	}
	if v := c.RivalVessel(b.Faction); v != nil {
		// A human rival's vessel (expedition_setup_plan.md, stage 4): its
		// class at that class's size, and the ship's log on the bridge,
		// which tells what it was sent to do.
		w, h = derelictHull(b.Class)
		if text := c.RivalMissionText(b.Faction); text != "" {
			params["clue"] = "Ship's log: " + text + " The clocks disagree with the stars." // DRAFT
			params["event"] = campaign.RivalMissionPad + b.Faction
		}
		if v.ID == "science" {
			params["room_quarters"] = "Laboratory" // DRAFT
		}
	}
	if d.Ships != nil && d.Ships.Marker == "saucer" && b.Class != "mothership" {
		params["class"], w, h = "saucer", 17, 17
	}
	if b.Class == "mothership" {
		w, h = 31, 21
		params["class"] = "warship" // a mothership's deck: the largest hull
	}
	_, docked := level.Regions["starting_floor"]
	if !docked {
		// The hull alone in open space (decision 17): its deck is at cz
		// under its box, as the docking deck's was, so a hull that reads
		// the ground (the saucer) builds there.
		for y := cy - h/2; y < cy-h/2+h; y++ {
			for x := cx - w/2; x < cx-w/2+w; x++ {
				level.SetSurfaceZ(x, y, cz)
			}
		}
	}
	stampAt(level, "crashed_ship", cx, cy, w, h, params, loc.Seed)
	// Sealed, with its airlock and the gantry outside it the party beams
	// onto. With no room for one, it beams in at the hull's west end, away
	// from the crew at its middle.
	if !docked && !finishBoardedHull(level, cx-w/2, cy-h/2, w, h, cz) {
		x0 := cx - w/2
		for _, dx := range []int{2, 3, 4} {
			if x, y, z := freeLandingTile(level, x0+dx, cy, cz); x >= 0 {
				level.TagRegion("starting_floor", x, y, z)
			}
		}
	}
	placeBridgeHelm(level, cx, cy, cz) // a ship in flight is flown from its bridge (getting a ship, stage 1)
	presenceID := b.FleetID
	if f != nil {
		presenceID = f.Presence.ID
	}
	if isGreyishDoctrine(d) && f != nil {
		boardGreyCrew(level, d, f, b, presenceID, cx, cy, cz)
	}
	for i, bp := range boardingCrew(d, b.Crew) {
		if isGreyishDoctrine(d) && f != nil {
			break // typed above
		}
		x, y, z := freeLandingTile(level, cx+(i%3)-1, cy+(i/3)%3-1, cz)
		e, err := factory.Create(bp, x, y, z)
		if err != nil {
			log.Printf("[faction] boarding crew %s: %v", bp, err)
			continue
		}
		if k := components.KinOf(e); k != nil {
			k.Presence = presenceID
		} else {
			e.AddComponent(&components.KinComponent{Morph: "crew", Presence: presenceID})
		}
		armBoarder(e, d, b.Faction) // the ship's faction, never its doctrine (a rival colony's is "mirror")
		if f != nil {
			armFromHold(c, f, b.Faction, e)
		}
		level.AddEntity(e)
	}
	if f != nil && len(f.Presence.Stockpile) > 0 {
		counted := c.RivalVessel(b.Faction) != nil // a human rival's hold, item by item
		x, y, z := freeLandingTile(level, cx, cy, cz)
		if locker, err := factory.Create("storage_locker", x, y, z); err == nil {
			level.AddEntity(locker)
			sc := locker.GetComponent(components.Storage).(*components.StorageComponent)
			keys := make([]string, 0, len(f.Presence.Stockpile))
			for k := range f.Presence.Stockpile {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				n := f.Presence.Stockpile[k]
				if !counted {
					n = min(n, 1) // one of each, as every boarded hold before stage 4
				}
				for ; n > 0; n-- {
					it, err := factory.Create(k, 0, 0, 0)
					if err != nil {
						break
					}
					if it.HasComponent(components.Material) {
						it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = f.Presence.Stockpile[k]
						n = 1
					}
					sc.AddItem(it) // a human rival's hold item by item (a military ship's pistols)
				}
			}
		}
	}
	b.Built = true
}

// armFromHold gears boarder e from a human rival's hold when its vessel
// arms its crew (expedition_setup_plan.md, stage 4: a military ship's
// armoury): armour it is not already wearing, and a weapon into an empty
// hand (every colonist carries a pistol already), each piece taken out of
// the hold, by name.
func armFromHold(c *campaign.Campaign, f *campaign.Fleet, faction string, e *ecs.Entity) {
	v := c.RivalVessel(faction)
	inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	if v == nil || !v.Rival.Arms || !ok {
		return
	}
	keys := make([]string, 0, len(f.Presence.Stockpile))
	for k := range f.Presence.Stockpile {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if f.Presence.Stockpile[k] <= 0 {
			continue
		}
		it, err := factory.Create(k, 0, 0, 0)
		if err != nil || !it.HasComponent(rlcomponents.Item) {
			continue
		}
		var worn *ecs.Entity
		switch it.GetComponent(rlcomponents.Item).(*rlcomponents.ItemComponent).Slot {
		case rlcomponents.HandSlot:
			if !it.HasComponent(rlcomponents.Weapon) || inv.RightHand != nil {
				continue
			}
		case rlcomponents.HeadSlot:
			worn = inv.Head
		case rlcomponents.TorsoSlot:
			worn = inv.Torso
		case rlcomponents.LegsSlot:
			worn = inv.Legs
		case rlcomponents.FeetSlot:
			worn = inv.Feet
		default:
			continue
		}
		if worn != nil && worn.Blueprint == k {
			continue
		}
		inv.AddItem(it)
		inv.Equip(it)
		if f.Presence.Stockpile[k]--; f.Presence.Stockpile[k] == 0 {
			delete(f.Presence.Stockpile, k)
		}
	}
}

// armBoarder gives a boarded ship's crew member with no AI of its own (the
// mirror's colonists: their fighting form is the colonist blueprint, which
// the colonist AI drives only as a settlement's worker) the humanoid fighting
// script under the ship's faction, hostile: boarded, it fights back (phase
// E, closing D's gap). A crew member with its own script keeps it.
func armBoarder(e *ecs.Entity, d *campaign.Doctrine, faction string) {
	if e.HasComponent(components.ScriptedAI) {
		return
	}
	// A worker of no settlement stands idle: aboard it is a fighter.
	if e.HasComponent(components.Worker) && !e.HasComponent(components.Settlement) {
		e.RemoveComponent(components.Worker)
	}
	if e.HasComponent(rlcomponents.Description) {
		e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction = faction
	}
	e.AddComponent(&components.ScriptedAIComponent{Script: boarderScript, Vars: map[string]any{"ignored_factions": ""}})
	if !e.HasComponent(rlcomponents.AIMemory) {
		e.AddComponent(&rlcomponents.AIMemoryComponent{})
	}
	seedHostility(e, d, true)
	// Cornered aboard their own ship, they hunt the boarders (the script
	// hunts from 7), whatever the doctrine's own temper.
	if sc := e.GetComponent(components.ScriptedAI).(*components.ScriptedAIComponent); toFloat(sc.Vars["hostility"]) < boarderHostility {
		sc.Vars["hostility"] = float64(boarderHostility)
	}
}

const boarderHostility = 8

func toFloat(v any) float64 {
	f, _ := v.(float64)
	return f
}

// boarderScript is the fighting script a boarder without its own gets (the
// enforcer's and the scenario humanoids').
const boarderScript = "data/scripts/ai/faction_humanoid.basic"

// boardingAlive is the boarded ship's crew still alive on its deck.
func boardingAlive(c *campaign.Campaign, loc *campaign.Location, level *world.Level) int {
	b := loc.Boarding
	id := b.FleetID
	if f := c.FleetByID(b.FleetID); f != nil {
		id = f.Presence.ID
	}
	n := len(presenceBodies(level, id))
	for _, e := range prisonersOn(level) {
		if components.PrisonerOf(e).Presence == id {
			n++ // taken alive, still aboard (getting a ship, stage 2)
		}
	}
	return n
}

// reconcileBoarding counts a boarded ship's crew back (on every write of
// its level and once a day): none left and the ship is taken. Not while the
// player's guns are finishing her: the last of her crew dying does not stop
// that (ship_finish.go).
func reconcileBoarding(c *campaign.Campaign, loc *campaign.Location, ms *MainState) bool {
	if loc.Boarding == nil || ms == nil || ms.level == nil || beingFinished(c, loc.ID) {
		return false
	}
	return c.ReconcileBoarding(loc, boardingAlive(c, loc, ms.level))
}

// stepBoardings checks every loaded boarded deck once a day: a ship whose
// crew is all dead is taken (an alert on the deck in orbit).
func (wm *WorldManager) stepBoardings() {
	ids := make([]string, 0, len(wm.loaded))
	for id := range wm.loaded {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		loc := wm.Campaign.Locations[id]
		if loc == nil || loc.Boarding == nil {
			continue
		}
		if reconcileBoarding(wm.Campaign, loc, wm.loaded[id]) && wm.inOrbit(id) {
			message.PostMessage("Alert", fmt.Sprintf("The %s is taken: its crew is dead and its hold is yours.", loc.Name))
		}
	}
}

// ---- the popup ----

// encounterPopup is the Evade / Board / Parley modal over the campaign's
// pending encounter. Hosted where the incident popup is.
type encounterPopup struct {
	wm      *WorldManager
	modal   *minui.Modal
	label   *minui.Label
	detail  *minui.Label
	sensed  *minui.Label // what the sensors saw (ship stations, stage 2a)
	errLine *minui.Label
	turns   *minui.Label // that fighting them turns them hostile for good
	fightAt *minui.Label // what Fight would do, or why it is shut (ship_fight.go)
	evade   *minui.Button
	fight   *minui.Button
	parley  *minui.Button
	pending state.StateInterface
	// offer is what Fight would do for offerFor: the clock stands still
	// while the popup is up, so it is looked at once.
	offer    fightOffer
	offerFor *campaign.Encounter
}

func newEncounterPopup(wm *WorldManager) *encounterPopup {
	cfg := config.Global()
	// 680 wide: the longest line (a second ship's title, a human rival's
	// "exploration ship", a long place name; stage 4) is about 95
	// characters at some 6 pixels each.
	const w, h = 680, 220
	p := &encounterPopup{wm: wm, modal: minui.NewModal("encounter_popup", "Contact", w, h)}
	p.modal.SetPosition((cfg.ScreenWidth-w)/2, (cfg.ScreenHeight-h)/2)
	p.modal.Closeable = false
	p.label = minui.NewLabel("encounter_label", "")
	p.label.SetPosition(20, 14)
	p.modal.AddChild(p.label)
	p.detail = minui.NewLabel("encounter_detail", "")
	p.detail.SetPosition(20, 36)
	p.modal.AddChild(p.detail)
	p.sensed = minui.NewLabel("encounter_sensed", "")
	p.sensed.SetPosition(20, 58)
	p.modal.AddChild(p.sensed)
	p.errLine = minui.NewLabel("encounter_error", "")
	p.errLine.SetPosition(20, 170)
	p.modal.AddChild(p.errLine)
	p.turns = minui.NewLabel("encounter_fight_turns", "")
	p.turns.SetPosition(20, 150)
	p.modal.AddChild(p.turns)
	p.fightAt = minui.NewLabel("encounter_fight_note", "")
	p.fightAt.SetPosition(20, 130)
	p.modal.AddChild(p.fightAt)
	button := func(id, text string, x, w int, onClick func()) *minui.Button {
		b := minui.NewButton(id, text)
		b.SetPosition(x, 90)
		b.SetSize(w, 30)
		b.OnClick = onClick
		p.modal.AddChild(b)
		return b
	}
	answer := func(a string) func() {
		return func() {
			ms, err := wm.AnswerEncounter(a)
			if err != nil {
				p.errLine.Text = err.Error()
				return
			}
			if ms != nil {
				p.pending = ms
			}
		}
	}
	p.evade = button("encounter_evade", "Evade", 20, 140, answer(campaign.AnswerEvade))
	button("encounter_board", "Board", 170, 140, answer(campaign.AnswerBoard))
	p.fight = button("encounter_fight", "Fight", 320, 190, answer(campaign.AnswerFight)) // DRAFT
	p.parley = button("encounter_parley", "Parley", 520, 140, answer(campaign.AnswerParley))
	return p
}

func (p *encounterPopup) update() state.StateInterface {
	c := p.wm.Campaign
	e := c.Encounter
	if !e.Pending() {
		p.modal.SetVisible(false)
		p.errLine.Text = ""
		t := p.pending
		p.pending = nil
		return t
	}
	p.modal.SetVisible(true)
	p.label.Text = p.wm.encounterLine(e)
	p.sensed.Text = sensedLine(c, e)
	p.evade.Text = fmt.Sprintf("Evade (%d fuel)", e.EvadeFuel())
	if p.offerFor != e {
		p.offer, p.offerFor = p.wm.fightOffer(e), e
	}
	p.fight.Text, p.fightAt.Text = p.offer.lines()
	p.fight.SetEnabled(p.offer.why == "")
	p.turns.Text = ""
	if p.offer.why == "" {
		p.turns.Text = "Lose her hull and you may lose the ship." // DRAFT (ship_lost.go)
		if c.FightTurns(e) {
			p.turns.Text = "Fight them and they are hostile to you for good. " + p.turns.Text // DRAFT
		}
	}
	if c.CanParley(e) {
		p.parley.SetVisible(true)
		p.detail.Text = fmt.Sprintf("They are %s.", c.Stance(e.Faction))
	} else {
		p.parley.SetVisible(false)
		p.detail.Text = "They are hostile: they will not talk."
	}
	p.modal.Update()
	t := p.pending
	p.pending = nil
	return t
}

func (p *encounterPopup) draw(screen *ebiten.Image) {
	if !p.wm.Campaign.Encounter.Pending() {
		return
	}
	p.modal.Draw(screen)
}
