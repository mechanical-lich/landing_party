package game

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// entityInspector is the read-only inspector: what one entity on the level is
// (name, blueprint, owner, unit type, stats, task, needs, what it carries or
// holds, or what a datapad says) with no actions. Observer mode opens it for
// any click on an entity, where there is no player settlement for the colonist
// modal's equip and task actions to drive; a normal campaign opens it for a
// creature that is not the colony's own (the colonist modal, crafting,
// research and storage modals keep their entities). It refreshes while open,
// so health and task stay live.
type entityInspector struct {
	modal   *minui.Modal
	text    *minui.ScrollingTextArea
	Visible bool

	target *ecs.Entity
	// c and level are what it last read, for a refresh of its own.
	c     *campaign.Campaign
	level *world.Level
	// Title and Lines are what it shows, also the vmtest state's.
	Title string
	Lines []string

	// The one action it has (colonist lives, stage 0): Wake on an occupied
	// stasis pod. canWake says why not ("" when it may); onWake wakes.
	wakeBtn *minui.Button
	canWake func(*ecs.Entity) string
	onWake  func(*ecs.Entity)
	// Wake is whether the Wake button shows (the vmtest state's).
	Wake bool

	// On an empty pod (FTL plan, stage 1): the people aboard who could go
	// into it, one picked at a time (pickBtn cycles them), and Put to sleep.
	// sleepers lists them; onSleep sends the picked one to the pod.
	pickBtn  *minui.Button
	sleepBtn *minui.Button
	sleepers func(pod *ecs.Entity) []*ecs.Entity
	onSleep  func(pod, person *ecs.Entity)
	pickIdx  int
	// Pick is the picked person's name ("" none), the vmtest state's.
	Pick string

	// On a farm plot or grow tray (farming stage 2): a crop picked by
	// cropBtn (cycling every crop) and Sow, the player's sow order.
	// onSow chooses it for the plot and returns why not ("" when it may);
	// sowWhy is the last refusal, shown until the pick changes.
	cropBtn *minui.Button
	sowBtn  *minui.Button
	onSow   func(plot *ecs.Entity, crop string) string
	cropIdx int
	sowWhy  string
	// Crop is the picked crop's id ("" none), the vmtest state's.
	Crop string

	// On a kept animal (farming stage 3): Slaughter, the player's order.
	// onSlaughter orders it and returns why not ("" when it may);
	// slaughterWhy is the last refusal. Slaughter is whether the button
	// shows (the vmtest state's).
	slaughterBtn *minui.Button
	onSlaughter  func(animal *ecs.Entity) string
	slaughterWhy string
	Slaughter    bool

	// On a shipyard console (getting_a_ship_plan.md, stage 4): its yard's
	// readout (yardReadout) and Launch, the player's order. onLaunch
	// launches and returns why not ("" when launched); launchSaid is the
	// last answer, shown until the inspector moves on. Launch is whether
	// the button shows (the vmtest state's).
	launchBtn  *minui.IconButton
	onLaunch   func(console *ecs.Entity) string
	launchSaid string
	Launch     bool

	// On a prisoner (getting_a_ship_plan.md, stage 2): Let out, Keep,
	// Release and Move (to the next ship at the place with a free cell).
	// prisonerInfo is their page's lines; onPrisoner does act ("letout",
	// "keep", "release", "move") and returns what the player is told;
	// moveTo names where Move would take them ("" for nowhere).
	// prisonerSaid is the last answer, shown until the inspector moves on;
	// Prisoner is whether the buttons show and MoveTo the Move button's
	// ship (the vmtest state's).
	letOutBtn, keepBtn, releaseBtn, moveBtn *minui.Button
	prisonerInfo                            func(level *world.Level, e *ecs.Entity) []string
	onPrisoner                              func(e *ecs.Entity, act string) string
	moveTo                                  func(e *ecs.Entity) string
	prisonerSaid                            string
	// brigInfo is the brig's page on its security console: the cells and
	// the prisoners aboard.
	brigInfo func(level *world.Level) []string
	Prisoner bool
	MoveTo   string
}

const (
	eiModalW   = 560
	eiTextH    = 440
	eiCloseW   = 100
	eiCloseH   = 28
	eiTitleBar = 30
	eiModalH   = 6 + eiTextH + 10 + eiCloseH + eiTitleBar + 12
)

func newEntityInspector() *entityInspector {
	ei := &entityInspector{}
	cfg := config.Global()
	ei.modal = minui.NewModal("ei_modal", "Inspect", eiModalW, eiModalH)
	// High on the screen, so its buttons (Wake) clear the tutorial panel at
	// the bottom left (colonist lives: the tutorial's wake step).
	my := min((cfg.ScreenHeight-eiModalH)/2, 40)
	if my < 10 {
		my = 10
	}
	ei.modal.SetPosition((cfg.ScreenWidth-eiModalW)/2, my)
	ei.modal.Closeable = false
	ei.text = minui.NewScrollingTextArea("ei_text", eiModalW-24, eiTextH)
	ei.text.SetPosition(12, 6)
	ei.text.Layout()
	ei.modal.AddChild(ei.text)
	closeBtn := minui.NewButton("ei_close", "Close")
	closeBtn.SetPosition((eiModalW-eiCloseW)/2, 6+eiTextH+10)
	closeBtn.SetSize(eiCloseW, eiCloseH)
	closeBtn.OnClick = func() { ei.Close() }
	ei.modal.AddChild(closeBtn)
	ei.wakeBtn = minui.NewButton("ei_wake", "Wake") // DRAFT
	ei.wakeBtn.SetPosition((eiModalW-eiCloseW)/2-eiCloseW-16, 6+eiTextH+10)
	ei.wakeBtn.SetSize(eiCloseW, eiCloseH)
	ei.wakeBtn.OnClick = func() {
		if ei.target != nil && ei.onWake != nil {
			ei.onWake(ei.target)
		}
	}
	ei.wakeBtn.SetVisible(false)
	ei.modal.AddChild(ei.wakeBtn)
	ei.sleepBtn = minui.NewButton("ei_sleep", "Put to sleep") // DRAFT
	ei.sleepBtn.SetPosition((eiModalW-eiCloseW)/2-eiCloseW-36, 6+eiTextH+10)
	ei.sleepBtn.SetSize(eiCloseW+20, eiCloseH)
	ei.sleepBtn.OnClick = func() {
		if p := ei.picked(); p != nil && ei.onSleep != nil {
			ei.onSleep(ei.target, p)
		}
	}
	ei.sleepBtn.SetVisible(false)
	ei.modal.AddChild(ei.sleepBtn)
	ei.pickBtn = minui.NewButton("ei_pick", "")
	ei.pickBtn.SetPosition((eiModalW+eiCloseW)/2+16, 6+eiTextH+10)
	ei.pickBtn.SetSize(eiModalW-(eiModalW+eiCloseW)/2-28, eiCloseH)
	ei.pickBtn.OnClick = func() {
		ei.pickIdx++
		ei.Refresh(nil, nil)
	}
	ei.pickBtn.SetVisible(false)
	ei.modal.AddChild(ei.pickBtn)
	ei.sowBtn = minui.NewButton("ei_sow", "Sow") // DRAFT
	ei.sowBtn.SetPosition((eiModalW-eiCloseW)/2-eiCloseW-36, 6+eiTextH+10)
	ei.sowBtn.SetSize(eiCloseW+20, eiCloseH)
	ei.sowBtn.OnClick = func() { ei.sow() }
	ei.sowBtn.SetVisible(false)
	ei.modal.AddChild(ei.sowBtn)
	ei.slaughterBtn = minui.NewButton("ei_slaughter", "Slaughter") // DRAFT
	ei.slaughterBtn.SetPosition((eiModalW-eiCloseW)/2-eiCloseW-36, 6+eiTextH+10)
	ei.slaughterBtn.SetSize(eiCloseW+20, eiCloseH)
	ei.slaughterBtn.OnClick = func() {
		if ei.target != nil && ei.onSlaughter != nil {
			ei.slaughterWhy = ei.onSlaughter(ei.target)
			ei.Refresh(nil, nil)
		}
	}
	ei.slaughterBtn.SetVisible(false)
	ei.modal.AddChild(ei.slaughterBtn)
	ei.launchBtn = minui.NewIconButton("ei_launch", minui.NewIcon("icons", 160, 48, 16, 16), "Launch") // DRAFT
	ei.launchBtn.SetPosition((eiModalW-eiCloseW)/2-eiCloseW-36, 6+eiTextH+10)
	ei.launchBtn.SetSize(eiCloseW+20, eiCloseH)
	ei.launchBtn.OnClick = func() {
		if ei.target != nil && ei.onLaunch != nil {
			if why := ei.onLaunch(ei.target); why != "" {
				ei.launchSaid = "Cannot launch: " + why + "." // DRAFT
			} else {
				ei.launchSaid = "Launched. The yard is bare for the next hull." // DRAFT
			}
			ei.Refresh(nil, nil)
		}
	}
	ei.launchBtn.SetVisible(false)
	ei.modal.AddChild(ei.launchBtn)
	for _, b := range []struct {
		btn  **minui.Button
		id   string
		text string
		x, w int
	}{
		{&ei.letOutBtn, "ei_letout", "Let out", 12, 104},           // DRAFT
		{&ei.keepBtn, "ei_keep", "Keep", 122, 100},                 // DRAFT
		{&ei.releaseBtn, "ei_release", "Release", 346, 96},         // DRAFT
		{&ei.moveBtn, "ei_move", "Move", 448, eiModalW - 448 - 12}, // DRAFT
	} {
		btn := minui.NewButton(b.id, b.text)
		btn.SetPosition(b.x, 6+eiTextH+10)
		btn.SetSize(b.w, eiCloseH)
		act := strings.TrimPrefix(b.id, "ei_")
		btn.OnClick = func() {
			if ei.target != nil && ei.onPrisoner != nil {
				ei.prisonerSaid = ei.onPrisoner(ei.target, act)
				ei.Refresh(nil, nil)
			}
		}
		btn.SetVisible(false)
		ei.modal.AddChild(btn)
		*b.btn = btn
	}
	ei.cropBtn = minui.NewButton("ei_crop", "")
	ei.cropBtn.SetPosition((eiModalW+eiCloseW)/2+16, 6+eiTextH+10)
	ei.cropBtn.SetSize(eiModalW-(eiModalW+eiCloseW)/2-28, eiCloseH)
	ei.cropBtn.OnClick = func() {
		ei.cropIdx++
		ei.sowWhy = ""
		ei.Refresh(nil, nil)
	}
	ei.cropBtn.SetVisible(false)
	ei.modal.AddChild(ei.cropBtn)
	return ei
}

// pickedCrop is the crop the crop button shows on a plot, or nil.
func (ei *entityInspector) pickedCrop() *lives.CropSpecies {
	v := components.VatOf(ei.target)
	crops := lives.Get().Farm.Crops
	if v == nil || !v.Plot || ei.onSow == nil || len(crops) == 0 {
		return nil
	}
	return &crops[((ei.cropIdx%len(crops))+len(crops))%len(crops)]
}

// sow is the Sow button: the picked crop ordered for the plot.
func (ei *entityInspector) sow() {
	c := ei.pickedCrop()
	if c == nil || ei.target == nil {
		return
	}
	ei.sowWhy = ei.onSow(ei.target, c.ID)
	ei.Refresh(nil, nil)
}

// candidates is who could go into the open pod (none unless it is empty).
func (ei *entityInspector) candidates() []*ecs.Entity {
	sp := components.StasisPodOf(ei.target)
	if sp == nil || sp.Sleeper != nil || ei.sleepers == nil {
		return nil
	}
	return ei.sleepers(ei.target)
}

// picked is the person the pick button shows, or nil.
func (ei *entityInspector) picked() *ecs.Entity {
	c := ei.candidates()
	if len(c) == 0 {
		return nil
	}
	return c[((ei.pickIdx%len(c))+len(c))%len(c)]
}

// Open shows e, read from the level and campaign as they stand.
func (ei *entityInspector) Open(c *campaign.Campaign, level *world.Level, e *ecs.Entity) {
	if e == nil {
		return
	}
	if ei.target != e {
		ei.pickIdx = 0
		ei.sowWhy = ""
		ei.slaughterWhy = ""
		ei.launchSaid = ""
		ei.prisonerSaid = ""
		ei.cropIdx = 0
		// Start the crop pick on the plot's own crop.
		if v := components.VatOf(e); v != nil && v.Plot {
			for i, c := range lives.Get().Farm.Crops {
				if c.ID == v.Crop {
					ei.cropIdx = i
				}
			}
		}
	}
	ei.target = e
	ei.c, ei.level = c, level
	ei.fill(c, level, true)
	ei.Visible = true
}

// Close hides it.
func (ei *entityInspector) Close() {
	ei.Visible = false
	ei.target = nil
}

// Refresh re-reads the open entity, keeping the scroll where it is.
func (ei *entityInspector) Refresh(c *campaign.Campaign, level *world.Level) {
	if !ei.Visible || ei.target == nil {
		return
	}
	if c == nil && level == nil {
		c, level = ei.c, ei.level
	}
	ei.c, ei.level = c, level
	ei.fill(c, level, false)
}

func (ei *entityInspector) fill(c *campaign.Campaign, level *world.Level, top bool) {
	ei.Title, ei.Lines = inspectEntity(c, level, ei.target)
	ei.Wake = false
	if sp := components.StasisPodOf(ei.target); sp != nil && sp.Sleeper != nil && ei.canWake != nil {
		if why := ei.canWake(ei.target); why == "" {
			ei.Wake = true
		} else {
			ei.Lines = append(ei.Lines, "", "Cannot wake: "+why) // DRAFT
		}
	}
	ei.wakeBtn.SetVisible(ei.Wake)
	ei.Pick = ""
	if sp := components.StasisPodOf(ei.target); sp != nil && sp.Sleeper == nil && ei.sleepers != nil {
		if p := ei.picked(); p != nil {
			ei.Pick = colonistName(p)
			ei.Lines = append(ei.Lines, "", fmt.Sprintf("Free. Put %s to sleep here? (%d could go)", ei.Pick, len(ei.candidates()))) // DRAFT
		} else {
			ei.Lines = append(ei.Lines, "", "Free. Nobody aboard can be put to sleep here.") // DRAFT
		}
	}
	ei.Crop = ""
	if c := ei.pickedCrop(); c != nil {
		ei.Crop = c.ID
		if ei.sowWhy != "" {
			ei.Lines = append(ei.Lines, "", "Cannot sow: "+ei.sowWhy) // DRAFT
		}
	}
	ei.cropBtn.Text = "Crop: " + cropName(ei.pickedCrop()) + " >" // DRAFT
	ei.cropBtn.SetVisible(ei.Crop != "")
	ei.sowBtn.SetVisible(ei.Crop != "")
	ei.Slaughter = components.KeptOf(ei.target) != nil && ei.onSlaughter != nil
	if ei.Slaughter && ei.slaughterWhy != "" {
		ei.Lines = append(ei.Lines, "", "Cannot slaughter: "+ei.slaughterWhy) // DRAFT
	}
	if ei.Slaughter && ei.c != nil && ei.level != nil {
		if st := settlement.Settlements[levelSettlement(ei.level)]; st != nil && animalTask(st, task_requests.SlaughterAction, ei.target) != nil {
			ei.Lines = append(ei.Lines, "", "A Farmer is to slaughter it.") // DRAFT
		}
	}
	ei.slaughterBtn.SetVisible(ei.Slaughter)
	ei.Launch = false
	if ei.target != nil && ei.target.Blueprint == yardConsoleBlueprint && ei.level != nil {
		ei.Lines = append(ei.Lines, yardReadout(ei.level, ei.target)...)
		ei.Launch = ei.onLaunch != nil
		if ei.launchSaid != "" {
			ei.Lines = append(ei.Lines, "", ei.launchSaid)
		}
	}
	ei.launchBtn.SetVisible(ei.Launch)
	ei.fillPrisoner()
	ei.pickBtn.Text = "Who: " + ei.Pick + " >" // DRAFT
	ei.pickBtn.SetVisible(ei.Pick != "")
	ei.sleepBtn.SetVisible(ei.Pick != "")
	ei.modal.Title = ei.Title
	off := ei.text.ScrollOffset
	ei.text.Clear()
	for _, l := range ei.Lines {
		ei.text.AddText(l)
	}
	if top {
		off = 0
	}
	ei.text.ScrollOffset = min(off, max(0, len(ei.text.Lines)-ei.text.VisibleLines))
}

// fillPrisoner is a prisoner's page and buttons: how they were taken and
// are held, and Let out, Keep, Release and Move. A prisoner let out or
// released is no longer one: only the answer shows.
func (ei *entityInspector) fillPrisoner() {
	ei.Prisoner = components.PrisonerOf(ei.target) != nil && ei.onPrisoner != nil && !ei.target.HasComponent(rlcomponents.Dead)
	ei.MoveTo = ""
	if ei.Prisoner && ei.prisonerInfo != nil {
		// First: what matters about a prisoner is that they are one.
		ei.Lines = append(append(ei.prisonerInfo(ei.level, ei.target), ""), ei.Lines...)
	}
	if ei.Prisoner && ei.moveTo != nil {
		ei.MoveTo = ei.moveTo(ei.target)
	}
	if ei.prisonerSaid != "" {
		ei.Lines = append(ei.Lines, "", ei.prisonerSaid)
	}
	if ei.target != nil && ei.target.Blueprint == securityConsoleBlueprint && ei.brigInfo != nil && ei.level != nil {
		ei.Lines = append(append(ei.Lines, ""), ei.brigInfo(ei.level)...)
	}
	ei.moveBtn.Text = "To " + ei.MoveTo // DRAFT
	for _, b := range []*minui.Button{ei.letOutBtn, ei.keepBtn, ei.releaseBtn} {
		b.SetVisible(ei.Prisoner)
	}
	ei.moveBtn.SetVisible(ei.Prisoner && ei.MoveTo != "")
}

func (ei *entityInspector) Update() {
	if ei.Visible {
		ei.modal.Update()
	}
}

func (ei *entityInspector) Draw(screen *ebiten.Image) {
	if ei.Visible {
		ei.modal.Draw(screen)
	}
}

// inspectEntity is what the inspector shows for e: a title and its lines,
// section headers among them. It reads and changes nothing (a datapad is not
// revealed, its quest not unlocked).
func inspectEntity(c *campaign.Campaign, level *world.Level, e *ecs.Entity) (string, []string) {
	title := entityDisplayLabel(e)
	var out []string
	add := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	section := func(name string) { out = append(out, "", "— "+name+" —") }

	// Who it belongs to.
	faction := ""
	if e.HasComponent(rlcomponents.Description) {
		faction = e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction
	}
	add("Blueprint: %s", e.Blueprint)
	if pc, ok := entityPos(e); ok {
		add("At: %d,%d (z %d)", pc.GetX(), pc.GetY(), pc.GetZ())
	} else {
		add("Gone from the level")
	}
	if e.HasComponent(rlcomponents.Dead) {
		add("Dead")
	}

	if faction != "" {
		add("Faction: %s", faction)
	}
	if e.HasComponent(components.Settlement) {
		if n := e.GetComponent(components.Settlement).(*components.SettlementComponent).Name; n != "" {
			add("Settlement: %s", n)
		}
	}
	if e.HasComponent(components.Storage) {
		if o := e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy; o != "" {
			add("Owner: %s", o)
		}
	}
	if k := components.KinOf(e); k != nil {
		kin := k.Morph
		if k.Type != "" {
			kin = strings.TrimSpace(kin + " " + k.Type)
		}
		if kin != "" {
			add("Unit: %s", kin)
		}
		if k.Tier != "" {
			add("Tier: %s", k.Tier)
		}
		if k.Material != "" {
			add("Made of: %s", k.Material) // DRAFT
		}
		if k.Settlement != "" && !e.HasComponent(components.Settlement) {
			add("Laid by: %s", k.Settlement)
		}
		if p := findPresence(c, k.Presence); p != nil {
			add("Presence: %s (%s, stage %d, %d bodies)", p.ID, p.Faction, p.Stage, p.Population)
		} else if k.Presence != "" {
			add("Presence: %s", k.Presence)
		}
		if ups := typeUpgrades(k); len(ups) > 0 {
			add("Upgrades: %s", strings.Join(ups, ", "))
		}
	}
	if e.HasComponent(rlcomponents.Description) {
		if d := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).LongDescription; d != "" {
			out = append(out, d)
		}
	}

	if lines := lifeLines(e); len(lines) > 0 {
		section("Life") // DRAFT
		out = append(out, lines...)
	}
	if lines := sickPage(e); len(lines) > 0 {
		section("Sickness") // DRAFT
		out = append(out, lines...)
	}
	if lines := heldWoundLines(e); len(lines) > 0 {
		section("Wounds") // DRAFT
		out = append(out, lines...)
	}
	if lines := oldWoundLines(e); len(lines) > 0 {
		section("Old wounds") // DRAFT
		out = append(out, lines...)
	}
	if lines := vatLines(level, e); len(lines) > 0 {
		section("Vat") // DRAFT
		out = append(out, lines...)
	}
	if lines := plotLines(level, e); len(lines) > 0 {
		section("Crop") // DRAFT
		out = append(out, lines...)
	}
	if lines := penLines(level, e); len(lines) > 0 {
		section("Pen") // DRAFT
		out = append(out, lines...)
	}
	if lines := keptLines(level, e); len(lines) > 0 {
		section("Kept") // DRAFT
		out = append(out, lines...)
	}
	inspectStats(e, add, section)
	inspectActivity(e, add, section)
	inspectCarried(e, add, section)
	inspectStructure(e, add, section)
	inspectDatapad(c, level, e, &out, section)
	return title, out
}

// inspectStats lists a body's health, ability scores, armour, speed, attack
// and work speed, those it has.
func inspectStats(e *ecs.Entity, add func(string, ...any), section func(string)) {
	hasHealth := e.HasComponent(rlcomponents.Health)
	if !hasHealth && !e.HasComponent(rlcomponents.Stats) {
		return
	}
	section("Stats")
	if hasHealth {
		hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
		add("Health: %d / %d", hc.Health, hc.MaxHealth)
	}
	inv := inventoryOf(e)
	if e.HasComponent(rlcomponents.Stats) {
		st := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
		add("Str %d  Dex %d  Con %d  Int %d  Wis %d", st.Str, st.Dex, st.Con, st.Int, st.Wis)
		ac := st.AC
		if inv != nil {
			ac += inv.GetDefenseModifier()
		}
		add("AC: %d", ac)
		attack := st.BasicAttackDice
		if inv != nil {
			if w := weaponOf(inv.RightHand); w != nil && w.AttackDice != "" {
				attack = w.AttackDice
				if w.Ranged {
					attack += fmt.Sprintf(" ranged %d", w.Range)
				}
			}
		}
		if attack != "" {
			if st.BaseDamageType != "" {
				attack += " " + st.BaseDamageType
			}
			mod := 0
			if inv != nil {
				mod = inv.GetAttackModifier()
			}
			add("Attack: %s (%+d)", attack, mod)
		}
	}
	if e.HasComponent(rlcomponents.Initiative) {
		ic := e.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent)
		in := ic.DefaultValue
		if ic.OverrideValue > 0 {
			in = ic.OverrideValue
		}
		add("Initiative: %d (ticks a turn)", in)
	}
	if e.HasComponent(components.Worker) {
		w := e.GetComponent(components.Worker).(*components.WorkerComponent)
		m := w.WorkMult
		if m <= 0 {
			m = 1
		}
		add("Work speed: x%.2g", m)
	}
}

// inspectActivity lists a body's role, task or behaviour, and needs.
func inspectActivity(e *ecs.Entity, add func(string, ...any), section func(string)) {
	w, _ := e.GetComponent(components.Worker).(*components.WorkerComponent)
	ai, _ := e.GetComponent(components.FactionAI).(*components.FactionAIComponent)
	needs, _ := e.GetComponent(components.Needs).(*components.NeedsComponent)
	mem, _ := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	if w == nil && ai == nil && needs == nil && mem == nil {
		return
	}
	section("Activity")
	if mem != nil && mem.State != "" {
		add("State: %s", mem.State)
	}
	if w != nil {
		if w.Role != "" {
			add("Role: %s", w.Role)
		}
		if t := w.CurrentTask; t != nil && !t.Completed {
			action := string(t.Action)
			if action == "" {
				action = "move"
			}
			add("Task: %s at %d,%d (z %d)", action, t.X, t.Y, t.Z)
		} else {
			add("Task: none")
		}
		if l := workerai.AirlockLine(e); l != "" {
			add("%s", l)
		}
	}
	if ai != nil && ai.BehaviorKey != "" {
		add("Behaviour: %s", ai.BehaviorKey)
	}
	if needs != nil {
		if needs.MaxHunger > 0 {
			status := "fed"
			if needs.IsStarving() {
				status = "starving"
			} else if needs.IsHungry() {
				status = "hungry"
			}
			add("Hunger: %d / %d%s", needs.Hunger, needs.MaxHunger, sickness.HungerWords(needs, status))
		}
		if needs.MaxExhaustion > 0 {
			add("Exhaustion: %d / %d", needs.Exhaustion, needs.MaxExhaustion)
		}
	}
}

// inspectCarried lists what a body wears and carries.
func inspectCarried(e *ecs.Entity, add func(string, ...any), section func(string)) {
	inv := inventoryOf(e)
	if inv == nil {
		return
	}
	section("Equipment")
	worn := false
	for _, sl := range []struct {
		label string
		item  *ecs.Entity
	}{
		{"Right hand", inv.RightHand}, {"Left hand", inv.LeftHand}, {"Head", inv.Head},
		{"Torso", inv.Torso}, {"Legs", inv.Legs}, {"Feet", inv.Feet}, {"Back", inv.Back},
	} {
		if sl.item != nil {
			add("%s: %s", sl.label, itemLabel(sl.item))
			worn = true
		}
	}
	if !worn {
		add("(nothing equipped)")
	}
	section("Carrying")
	if len(inv.Bag) == 0 {
		add("(nothing)")
	}
	for _, it := range inv.Bag {
		add("%s", itemLabel(it))
	}
}

// inspectStructure lists a structure's contents and workings: a container's
// items by count, a station's or research building's kind, power.
func inspectStructure(e *ecs.Entity, add func(string, ...any), section func(string)) {
	if e.HasComponent(components.CraftingStation) {
		add("Crafting station: %s", e.GetComponent(components.CraftingStation).(*components.CraftingStationComponent).StationID)
	}
	if e.HasComponent(components.ResearchBuilding) {
		add("Research building")
	}
	if e.HasComponent(components.Bed) {
		add("Bed")
		if bc := e.GetComponent(components.Bed).(*components.BedComponent); bc.OwnerName != "" {
			add("Whose: %s", bc.OwnerName) // DRAFT (ship stations stage 1)
		}
	}
	if st := components.ShipStationOf(e); st != nil {
		if st.Department != "" {
			add("Department: %s", st.Department) // DRAFT (ship stations stage 1)
		}
		if l := stationLookOf(e); l != "" && l != LookNormal {
			add("Look: %s", l) // DRAFT
		}
		if st.AuxDark {
			add("Dark on auxiliary power") // DRAFT
		}
	}
	if e.HasComponent(components.Powered) {
		add("Unpowered (grid %s)", e.GetComponent(components.Powered).(*components.PoweredComponent).Grid)
	}
	if derelict.IsDeadDoor(e) {
		add("Dead door: click to have it forced open") // DRAFT
	} else if e.HasComponent(components.Repairable) {
		add("Broken: repairs into %s", e.GetComponent(components.Repairable).(*components.RepairableComponent).Into)
	}
	if e.HasComponent(components.Material) {
		add("Quantity: %d", e.GetComponent(components.Material).(*components.MaterialComponent).Quantity)
	}
	if e.HasComponent(rlcomponents.Item) {
		if d := e.GetComponent(rlcomponents.Item).(*rlcomponents.ItemComponent).Description; d != "" {
			add("%s", d)
		}
	}
	if !e.HasComponent(components.Storage) {
		return
	}
	sc := e.GetComponent(components.Storage).(*components.StorageComponent)
	slots := fmt.Sprintf("%d slots", len(sc.Items))
	if sc.Capacity > 0 {
		slots = fmt.Sprintf("%d / %d slots", len(sc.Items), sc.Capacity)
	}
	section("Contents (" + slots + ")")
	counts := map[string]int{}
	names := map[string]string{}
	for _, it := range sc.Items {
		n := 1
		if it.HasComponent(components.Material) {
			n = it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
		}
		counts[it.Blueprint] += n
		names[it.Blueprint] = entityDisplayLabel(it)
	}
	bps := make([]string, 0, len(counts))
	for bp := range counts {
		bps = append(bps, bp)
	}
	sort.Strings(bps)
	if len(bps) == 0 {
		add("(empty)")
	}
	for _, bp := range bps {
		add("%s x%d", names[bp], counts[bp])
	}
	if len(sc.AllowedTags) > 0 {
		add("Accepts: %s", strings.Join(sc.AllowedTags, ", "))
	}
}

// inspectDatapad adds a datapad's full text: what a colonist picking it up
// reads (datapadReading), or a log console's records.
func inspectDatapad(c *campaign.Campaign, level *world.Level, e *ecs.Entity, out *[]string, section func(string)) {
	dp, _ := e.GetComponent(components.Datapad).(*components.DatapadComponent)
	if dp == nil {
		return
	}
	if dp.Log {
		section("Station log")
		recs := stationLogText(c, level)
		if len(recs) == 0 {
			*out = append(*out, "(no records)")
		}
		for i, r := range recs {
			if i > 0 {
				*out = append(*out, "")
			}
			*out = append(*out, r)
		}
		return
	}
	section("Datapad")
	text, lead := datapadReading(c, dp)
	if text == "" && lead == "" {
		*out = append(*out, "(unreadable)")
	}
	if text != "" {
		*out = append(*out, text)
	}
	if lead != "" {
		*out = append(*out, "", "Lead: "+lead)
	}
}

// typeUpgrades are the names of the upgrades a typed body's presence knows
// for its type: the evolve entries of its type, and every flier's speed.
func typeUpgrades(k *components.KinComponent) []string {
	if k == nil || k.Type == "" {
		return nil
	}
	var out []string
	keys := append([]string(nil), techsOf(k.Presence)...)
	sort.Strings(keys)
	for _, key := range keys {
		r, ok := research.GetTech(key)
		if !ok || r.Evolve == nil {
			continue
		}
		if r.Evolve.Type == k.Type || (r.Evolve.FlierSpeed > 0 && k.Morph == "flier") {
			name := r.Name
			if name == "" {
				name = key
			}
			out = append(out, name)
		}
	}
	return out
}

// findPresence is the presence id anywhere in the campaign, or nil.
func findPresence(c *campaign.Campaign, id string) *campaign.FactionPresence {
	if c == nil || id == "" {
		return nil
	}
	for _, loc := range c.Locations {
		for i := range loc.Factions {
			if loc.Factions[i].ID == id {
				return &loc.Factions[i]
			}
		}
	}
	return nil
}

func inventoryOf(e *ecs.Entity) *rlcomponents.InventoryComponent {
	inv, _ := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	return inv
}

func weaponOf(item *ecs.Entity) *rlcomponents.WeaponComponent {
	if item == nil || !item.HasComponent(rlcomponents.Weapon) {
		return nil
	}
	switch w := item.GetComponent(rlcomponents.Weapon).(type) {
	case *rlcomponents.WeaponComponent:
		return w
	case rlcomponents.WeaponComponent:
		return &w
	}
	return nil
}

// itemLabel names an item, a stack with its count.
func itemLabel(it *ecs.Entity) string {
	name := entityDisplayLabel(it)
	if it.HasComponent(components.Material) {
		name = fmt.Sprintf("%s x%d", name, it.GetComponent(components.Material).(*components.MaterialComponent).Quantity)
	}
	return name
}

// settlementDoctrineKey is the doctrine key of a faction settlement's name
// ("hive" of "hive:<loc>"), "" for the player's.
func settlementDoctrineKey(name string) string {
	if i := strings.IndexByte(name, ':'); i > 0 {
		return name[:i]
	}
	return ""
}
