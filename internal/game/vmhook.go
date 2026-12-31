//go:build ebitenginevmguest

package game

// VM play-testing hook, linked only into guest builds (-tags ebitenginevmguest).
// Game.Run wraps the game with mlge's vmtest/guest, which serves this hook to
// the vmtest host over the sidecar socket: a state summary, named UI targets
// and debug commands, under a lock that the wrapped Update and Draw also take.
// The current screen is StateMachine.Current().

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/prisoners"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/tutorial"
	"github.com/mechanical-lich/landing_party/internal/view"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/state"
	"github.com/mechanical-lich/mlge/ui/minui"
	"github.com/mechanical-lich/mlge/vmtest/guest"
	"github.com/mechanical-lich/mlge/vmtest/guest/minuitarget"
)

func init() {
	vmHook = func(g *Game) guest.Hook {
		// The scripts written before played journeys travel at once;
		// `debug journeys played` turns journeys on (journey.go).
		instantJourneys = true
		// And with a sound ship (the damaged opening, expedition plan
		// stage 0); `debug opening damaged` turns the opening on for the
		// next new run.
		soundOpening = true
		// And the colony ship with a standard crew for rows left on Random
		// (expedition plan, stage 1); `debug expedition random` rolls them.
		randomIsColony = true
		// A fast-forwarded journey runs its ticks a frame by count, not by
		// the wall clock, so it arrives on the same tick every run.
		fastForwardWallBudget = false
		// Entities' stable IDs repeat run to run (who a pairing names
		// first, a grief mood's key).
		components.SeedStableIDs(1)
		return &lpHook{g: g}
	}
}

// lpHook is Landing Party's guest.Hook.
type lpHook struct{ g *Game }

func (h *lpHook) cur() state.StateInterface             { return h.g.StateMachine.Current() }
func (h *lpHook) State() any                            { return vmState(h.cur()) }
func (h *lpHook) Target(name string) (guest.Rect, bool) { return vmTarget(h.cur(), name) }
func (h *lpHook) Candidates() []string                  { return vmCandidates(h.cur()) }
func (h *lpHook) Debug(cmd string) (string, error)      { return vmDebug(h.cur(), cmd) }

// vmWorld returns the campaign's world manager behind the current state.
func vmWorld(cur state.StateInterface) *WorldManager {
	switch s := cur.(type) {
	case *DashboardState:
		return s.wm
	case *MainState:
		return s.wm
	}
	return nil
}

// ---- state summary ----

var titleScreenNames = map[titleScreen]string{screenMain: "main", screenNewSettlement: "new", screenLoad: "load"}

func vmState(cur state.StateInterface) map[string]any {
	out := map[string]any{}
	out["alerts"] = vmShipAlerts(nil) // none off the ship's level; a MainState sets its own
	var modals []string
	switch s := cur.(type) {
	case nil:
		out["state"] = "none"
	case *TitleState:
		out["state"] = "title"
		out["title_screen"] = titleScreenNames[s.screen]
		out["title_fields"] = map[string]any{"name": s.nameInput.Text, "seed": s.seedInput.Text, "tutorial": s.tutorialToggle.IsOn(), "factions": s.factions, "size": s.sizeID(), "max_derelicts": s.derelictsInput.Text}
		if s.setupShown() {
			tf := out["title_fields"].(map[string]any)
			tf["setup"], tf["setup_locked"] = s.setupNames(), s.setupLocked()
		}
		if s.rivalBoxes() {
			var names []any
			var groups []any
			for i := 0; i < s.factions && i < len(s.rivals); i++ {
				names = append(names, s.rivalPickName(s.rivals[i].pick))
				groups = append(groups, s.rivals[i].group)
			}
			tf := out["title_fields"].(map[string]any)
			tf["rivals"], tf["rival_groups"], tf["player_group"] = names, groups, s.playerGroup
		}
		if s.errMsg != "" {
			out["title_error"] = s.errMsg
		}
	case *SettingsState:
		out["state"] = "settings"
	case *CampaignEndState:
		out["state"] = "end"
	case *DashboardState:
		out["state"] = "dashboard"
		if s.active >= 0 && s.active < len(s.tabs) {
			out["dash_tab"] = s.tabs[s.active].id
		}
		out["status"] = s.status
		if s.active >= 0 && s.active < len(s.tabs) {
			if lp, ok := s.tabs[s.active].panel.(*legendsPanel); ok {
				out["legends"] = vmList(lp.lines)
				out["legends_text"] = strings.Join(lp.lines, "\n")
				vis, top, bottom := lp.visible()
				out["legends_visible"] = strings.Join(vis, "\n")
				out["legends_at_top"], out["legends_at_bottom"] = top, bottom
			}
		}
		if s.storageInspector != nil && s.storageInspector.Visible {
			modals = append(modals, "inspector")
		}
		if p := s.starMapPanel(); p != nil {
			if p.scanOpen {
				modals = append(modals, "scan")
			}
			if loc := p.selectedLocation(); loc != nil {
				out["selected_location"] = map[string]any{"id": loc.ID, "name": loc.Name, "fuel_cost": s.campaign.FuelCost(s.wm.viewedShip().record(), loc.ID),
					"summary": loc.Summary, "history_summary": vmHistorySummary(s.campaign, loc), "tier": s.campaign.LocationTier(loc),
					"known_factions": len(loc.KnownPresences()), "gate_jump": s.campaign.GateJump(s.wm.viewedShip().record(), loc.ID),
					"travel_days": s.campaign.TravelDays(s.wm.viewedShip().record(), loc.ID), "map_id": loc.MapID}
				if loc.Summary != "" {
					// The condition line the info pane shows (derelicts stage 2).
					out["selected_location"].(map[string]any)["condition"] = p.conditionLine(loc)
				}
				if y, ok := yieldFor(loc.MapID); ok && loc.Identified {
					// The Star Map's resource hint, in its words (starmap_yield.go).
					out["selected_location"].(map[string]any)["yield"] = map[string]any{
						"wood": yieldWord(y.Wood), "fibre": yieldWord(y.Fibre), "metal": yieldWord(y.Metal)}
					out["selected_location"].(map[string]any)["crops"] = cropsHint(loc.MapID)
					out["selected_location"].(map[string]any)["air"] = airLine(s.campaign, loc)
				}
			}
			out["travel_button"] = p.travelBtn.Text
			out["map_status"] = p.status // the Star Map's own line (a beam, a warning)
			out["scan_button"] = p.scanBtn.Text
			if p.travelOpen {
				modals = append(modals, "travel")
				out["travel_modal"] = map[string]any{"to": p.travelTo, "ftl": p.tmFTL.Text, "shield": p.tmShield.Text, "regular": p.tmRegular.Text,
					"awake": p.tmAwake.Text, "ftl_button": p.tmFTLBtn.Text, "armed": p.ftlArmed}
			}
		}
		out["paused"] = s.wm.ClockStopped()
	case *MainState:
		if s.wm != nil && s == s.wm.viewedShip().state() {
			out["state"] = "ship"
		} else {
			out["state"] = "site"
		}
		out["tick"] = s.tick
		out["radiation"] = vmRadiationState(s) // radiation_avoidance_plan.md
		if s.level != nil {
			out["hour"] = s.level.Hour
			out["level_day"] = s.level.Day
		}
		out["paused"] = s.clockStopped()
		out["pause_text"] = s.pauseIndicatorText()
		_, out["speed_text"] = s.guiManager.PauseIndicator()
		out["cursor_mode"] = string(s.CursorMode)
		out["build_mode"] = s.buildMode
		// The label by the cursor ("Mine", "Build: Bed"; "" in the default
		// mode) and the tasks the hovered tile's panel names.
		_, out["cursor_label"], _ = s.cursorLook()
		out["hover_task"] = ""
		out["hover_waiting"] = ""                               // the hovered order's "Waiting:" reason (task_waiting.go)
		out["take_apart_tasks"] = vmCountTasks(s, "take_apart") // open take-apart orders (dismantling stage 1)
		out["hover_pen"] = ""                                   // the hover panel's extra lines: a pen's on a trough or kept animal (farming stage 3), a dead door's (derelicts stage 2)
		if s.hoverActive {
			out["hover_task"] = s.taskNamesAt(s.hoverTileX, s.hoverTileY, s.camera.Z)
			out["hover_waiting"] = s.taskWaitingAt(s.hoverTileX, s.hoverTileY, s.camera.Z)
			if s.level != nil {
				var buf []*ecs.Entity
				s.level.GetEntitiesAt(s.hoverTileX, s.hoverTileY, s.camera.Z, &buf)
				for _, e := range buf {
					hl := penHover
					if gui.EntityHoverLines != nil {
						hl = func(_ *world.Level, e *ecs.Entity) []string { return gui.EntityHoverLines(e) }
					}
					if lines := hl(s.level, e); len(lines) > 0 {
						out["hover_pen"] = strings.Join(lines, "\n")
						break
					}
				}
			}
		}
		out["alerts"] = vmShipAlerts(s) // the ship alerts on screen (ship_alerts.go)
		if a := s.vmAirlockState(); a != nil {
			out["airlock"] = a // the doors of the airlock on screen (airlock_orders.go)
		}
		out["camera"] = map[string]any{"x": s.camera.X, "y": s.camera.Y, "z": s.camera.Z, "tile_w": s.camera.TileW}
		if s.level != nil {
			// What the view is centred on: its named room and station
			// module, and how many of each blueprint stand in view.
			st := s.camera.SidebarTiles()
			cx, cy := s.camera.X+st+(s.camera.ViewW()-st)/2, s.camera.Y+s.camera.ViewH()/2
			out["view_room"] = s.roomName(cx, cy, s.camera.Z)
			// The ship stations on the level (ship stations stage 1): how many
			// in each look, how many drawn dark now (on auxiliary power), and
			// the hull's rooms by department.
			looks := map[string]any{}
			darkNow := 0
			for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
				for _, e := range list {
					if l := stationLookOf(e); l != "" {
						n, _ := looks[l].(int)
						looks[l] = n + 1
						if s.wm != nil && darkLook(s.wm.shipOfState(s), e) {
							darkNow++
						}
					}
				}
			}
			stations := map[string]any{"looks": looks, "dark_now": darkNow}
			if s.aboardShip() {
				rooms := map[string]any{}
				for _, r := range s.wm.viewedShip().hull().Rooms() {
					if d := departmentOf(s.level, r, ship.HullDeck); d != "" {
						n, _ := rooms[d].(int)
						rooms[d] = n + 1
					}
				}
				stations["rooms"] = rooms
			}
			out["stations"] = stations
			growths := 0
			for _, e := range s.level.StaticEntities {
				if e != nil && strings.HasPrefix(e.Blueprint, "growth_") {
					growths++
				}
			}
			dd := map[string]any{"last": vmDerelictLast, "growths": growths}
			// Stage 2: what decay left on the level.
			deadDoors, forced, turrets, deadLights, breached := 0, 0, 0, 0, 0
			for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
				for _, e := range list {
					if e == nil {
						continue
					}
					name := ""
					if e.HasComponent(rlcomponents.Description) {
						name = e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
					}
					switch {
					case derelict.IsDeadDoor(e):
						deadDoors++
					case e.HasComponent(rlcomponents.Door) && strings.HasSuffix(name, derelict.ForcedSuffix):
						forced++
					case e.Blueprint == "sentry_turret":
						turrets++
					case derelict.IsLight(e) && strings.HasSuffix(name, derelict.DeadSuffix):
						deadLights++
					}
				}
			}
			for _, r := range s.level.Rooms {
				if r.Name == "Breached Section" {
					breached++
				}
			}
			dd["dead_doors"], dd["forced_doors"], dd["turrets"], dd["dead_lights"], dd["breached"] = deadDoors, forced, turrets, deadLights, breached
			dd["decay"], dd["power"] = s.level.Flags["station_decay"], s.level.Flags["power:main"]
			out["derelict"] = dd
			if m := s.level.ModuleAt(cx, cy, s.camera.Z); m != nil {
				out["view_module"] = m.ID
			} else {
				out["view_module"] = ""
			}
			inView := map[string]any{}
			for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
				for _, e := range list {
					if pc, ok := entityPos(e); ok && e.Blueprint != "" && s.camera.Contains(pc.GetX(), pc.GetY(), pc.GetZ()) {
						n, _ := inView[e.Blueprint].(int)
						inView[e.Blueprint] = n + 1
					}
				}
			}
			out["in_view"] = inView
			if n, ok := vmVaultGuards(s); ok {
				out["vault_guards"] = n
			}
		}
		if st := s.MainSettlement; st != nil {
			out["settlement"] = map[string]any{"name": st.Name, "x": st.CenterX, "y": st.CenterY, "z": st.CenterZ}
		}
		if y := vmShipyards(s); y != nil {
			out["shipyard"] = y
		}
		if f := vmFaction(s); f != nil {
			out["faction"] = f
		}
		if r := vmRival(s); r != nil {
			out["rival"] = r
		}
		if a := vmAutonz(s); a != nil {
			out["autonz"] = a
		}
		if s.guiManager != nil {
			// Phase F: the HUD the doctrine's interface block draws.
			res := map[string]any{}
			for _, id := range s.guiManager.ResourceSlots() {
				res[id] = s.guiManager.ResourceValue(id)
			}
			out["panel"] = map[string]any{"title": s.guiManager.StructurePanelTitle(), "rows": vmList(s.guiManager.StructurePanelShown())}
			if prints := vmPrints(s); len(prints) > 0 {
				out["prints"] = prints
			}
			if ids := s.guiManager.CraftingRecipeIDs(); len(ids) > 0 {
				out["craft_recipes"] = vmList(ids) // the crafting modal's rows' recipe keys ("" locked)
			}
			if pr := s.playerPresenceHere(); pr != nil {
				out["taken_over"] = vmList(append([]string(nil), pr.TakenOver...))
				out["launch_target"] = pr.LaunchTarget
			}
			out["hud"] = map[string]any{"resources": res, "slots": vmList(s.guiManager.ResourceSlots()),
				"orders": vmList(s.guiManager.OrderIDs()), "unit_modal": vmList(s.guiManager.UnitModalShown()),
				"unit_jobs": vmList(s.guiManager.UnitJobActions()),
				"unit_tabs": vmList(s.guiManager.UnitTabs()), "unit_tab": s.guiManager.UnitTab(),
				"unit_tooltip": s.guiManager.UnitTooltip(), "unit_title": s.guiManager.UnitModalTitle(),
				"research_title": s.guiManager.ResearchTitle(), "research_hull": vmList(s.guiManager.ResearchHull())}
		}
		if s.level != nil {
			out["settlement_stats"] = vmStats(s.settlementStats())
			out["observer"] = observerMode()
		}
		out["location"] = s.locationID
		if s.guiManager != nil {
			out["view_label"] = s.guiManager.ViewIndicator()
		}
		out["context"] = map[string]any{"title": s.contextTitle, "body": s.contextBody}
		if s.selectedEntity != nil {
			out["selected"] = map[string]any{"blueprint": s.selectedEntity.Blueprint, "name": entityDisplayName(s.selectedEntity)}
		}
		if s.mapModal != nil && s.mapModal.Visible {
			modals = append(modals, "map")
		}
		if s.cheatModal != nil && s.cheatModal.Visible {
			modals = append(modals, "cheat")
		}
		if s.storageInspector != nil && s.storageInspector.Visible {
			modals = append(modals, "inspector")
		}
		if s.inspectorUp() {
			modals = append(modals, "entity_inspector")
			ei := s.inspector
			bp := ""
			if ei.target != nil {
				bp = ei.target.Blueprint
			}
			out["entity_inspector"] = map[string]any{"title": ei.Title, "blueprint": bp,
				"lines": vmList(ei.Lines), "text": strings.Join(ei.Lines, "\n"), "wake": ei.Wake, "pick": ei.Pick, "crop": ei.Crop, "slaughter": ei.Slaughter}
			if ei.Launch {
				out["entity_inspector"].(map[string]any)["launch"] = true // a shipyard console (getting a ship, stage 4)
			}
			if ei.Prisoner {
				out["entity_inspector"].(map[string]any)["prisoner"] = true // a prisoner (getting a ship, stage 2)
				out["entity_inspector"].(map[string]any)["move_to"] = ei.MoveTo
			}
		}
		if s.guiManager != nil {
			for _, m := range []string{"mainMenu", "saveModal", "loadModal", "craftingModal", "researchModal", "colonistModal", "structurePanel"} {
				if s.guiManager.ModalElement(m, "") != nil {
					modals = append(modals, m)
				}
			}
		}
	default:
		out["state"] = fmt.Sprintf("%T", s)
	}
	if wm := vmWorld(cur); wm != nil {
		if wm.ActiveIncident() != nil {
			modals = append(modals, "incident")
		}
		if wm.Campaign != nil && wm.Campaign.Encounter.Pending() {
			modals = append(modals, "encounter")
		}
		vmWorldState(out, wm)
	}
	sort.Strings(modals)
	out["modal"] = vmList(modals)
	n := len(message.MessageLog)
	out["messages"] = vmList(append([]string(nil), message.MessageLog[max(0, n-10):]...))
	return out
}

func vmList(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// vmShipPlace is where the ship in view is ("" under way, or with no ship).
func vmShipPlace(wm *WorldManager) string {
	if r := wm.viewedShip().record(); r != nil {
		return r.LocationID
	}
	return ""
}

func vmWorldState(out map[string]any, wm *WorldManager) {
	c := wm.Campaign
	// The keys a single ship had keep their names: they are the ship in view's.
	sh := wm.viewedShip()
	loc := c.ShipLocation(sh.record())
	camp := map[string]any{
		"name": c.Name, "seed": c.Seed, "location_id": vmShipPlace(wm),
		"adrift": c.ShipAdrift(sh.record()), "in_orbit": wm.Current() != nil, "lost": c.Lost,
		"day": c.Day(),
		// Rival factions: the New Expedition count and every presence (known
		// or not) as id -> population, for scripts that check seeding.
		"faction_count": c.FactionCount, "presences": vmPresences(c), "factions": vmFactionTable(c),
		"fleets": len(c.Flights()), "known_fleets": len(c.KnownFleets()),
		"ships": vmShips(c), "diplomacy": vmDiplomacy(c), "ship_fleets": vmFleets(c),
		"encounter": vmEncounter(c),
	}
	if vmAdriftCount != nil {
		out["adrift_count"] = *vmAdriftCount // asked for by "adrift count"
	}
	if m := vmDerelicts(c); len(m) > 0 {
		camp["derelicts"] = m // found derelicts adrift only: an unfound one is not the player's to see
	}
	// A journey under way (FTL plan, stage 2).
	out["transit"] = nil
	if t := sh.transit(); t != nil {
		out["transit"] = map[string]any{"from": t.From, "to": t.To, "mode": t.Mode, "ticks": t.Ticks, "done": t.Done,
			"days_left": t.DaysLeft(), "fast_forward": wm.FastForwarding(), "auto": wm.AutoForward()}
	}
	if p := vmPosts(wm); p != nil {
		out["posts"] = p // the bridge and the Engineer (ship stations, stage 2a), once there is something to say
	}
	if sh := wm.viewedShip(); sh != nil && sh.rec.HullLost > 0 {
		out["player_hull"] = sh.rec.HullLeft()
	}
	if l := vmLost(wm); l != nil {
		out["lost_ship"] = l // coming apart, or lost (ship_lost.go)
	}
	if g := vmGuns(wm); g != nil {
		out["guns"] = g // the ship's guns (ship combat, stage 1), with any aboard
	}
	out["awake"] = vmList(wm.viewedShip().awakeAboard())
	if wm.viewedShip().hasShieldRun() {
		out["shield"] = map[string]any{"condition": wm.viewedShip().shieldCondition(), "band": wm.viewedShip().shieldBand()}
	}
	out["opening"] = vmOpeningState(wm) // the damaged opening (expedition plan, stage 0)
	out["breach"] = vmBreachState(wm)   // hull breaches and suits (hull breach plan, stage 1)
	if a := vmAirState(wm); a != nil {
		out["air"] = a // rooms without air aboard (ship stations, stage 2b), while there are any
	}
	out["setup"] = nil // the vessel, mission and crew size (expedition plan, stages 1 and 2)
	if st := c.Setup; st != nil {
		out["setup"] = map[string]any{"vessel": st.Vessel, "mission": st.Mission, "crew": st.Crew, "sleepers": st.Sleepers,
			"asleep": wm.SleepersLeft(), "pods": len(wm.viewedShip().pods()), "hull": wm.viewedShip().hull().ID}
	}
	out["mission"] = nil // the mission's place (expedition plan, stage 3)
	if m := c.Mission; m != nil {
		ml := c.Locations[m.LocationID]
		out["mission"] = map[string]any{"id": m.ID, "outcome": m.Outcome, "location": m.LocationID, "found": m.Found(),
			"line": missionLine(c), "seen": ml != nil && c.IsSeen(ml), "identified": ml != nil && ml.Identified,
			"survivors": m.Survivors, "found_pods": vmFoundPods(wm)}
	}
	if loc != nil {
		camp["location_name"] = loc.Name
		camp["scenario"] = loc.ScenarioID
		chapter := ""
		if site := c.SiteHistory(loc); site != nil && site.Chapter != "" {
			if ev := c.History.Event(site.Chapter); ev != nil {
				chapter = ev.Type
			}
		}
		camp["chapter"] = chapter
		camp["tier"] = c.LocationTier(loc)
	}
	camp["known_events"] = c.KnownEventCount()
	// The galaxy (pregenerated_galaxy_plan.md): its size and shape, how
	// many of its systems are identified, the start system and the gate.
	known, total := c.IdentifiedCount()
	camp["identified"], camp["systems"] = known, total
	camp["seen"] = c.SeenCount()
	camp["sight_range"] = c.SightRange()
	camp["start_id"] = c.StartID
	if g := c.Galaxy; g != nil {
		camp["galaxy_size"], camp["galaxy_shape"] = g.Size, g.Shape
		// The first gate keeps the single-gate keys; "gates" lists them all.
		var gates []map[string]any
		for i, gt := range c.Gates() {
			gl := c.GateLocationOf(gt)
			if i == 0 {
				camp["gate_identified"] = gl != nil && gl.Identified
				camp["gate_on"], camp["gate_on_by"] = gt.On, gt.OnBy
				camp["controls_id"] = gt.ControlsID
			}
			gates = append(gates, map[string]any{
				"id": gt.ID, "controls_id": gt.ControlsID, "on": gt.On, "on_by": gt.OnBy,
				"seen": c.IsSeen(gl), "identified": gl != nil && gl.Identified, "guardians": gt.Guardians,
			})
		}
		camp["gates"] = gates
		camp["gate_count"], camp["gates_lit"] = len(c.Gates()), len(c.LitGates())
	}
	if loc != nil {
		camp["location_identified"] = loc.Identified
	}
	techs := append([]string(nil), c.KnownTechs()...)
	sort.Strings(techs)
	camp["known_techs"] = vmList(techs)
	out["campaign"] = camp
	out["day"] = c.Day()
	// The people's clock (day_length_plan.md): the hour of the day, the
	// day's tick, and the speed keys' factor.
	out["star_tick"] = c.StarTick
	out["speed"] = max(wm.speed, 1)
	// Observer runs: the expedition fleet (where it is, landed on a site
	// or not, crew, fuel, why it last lifted off), and the planet the viewer
	// is on.
	out["observer_run"] = c.Observer
	// Phase F: a spreading race's run, its race and the worlds it holds.
	out["spread_run"] = c.SpreadRun()
	out["race"] = campaign.PlayerDoctrineKey(c)
	var held []string
	for _, l := range c.PlayerSites() {
		held = append(held, l.ID)
	}
	out["player_sites"] = vmList(held)
	out["player_site_count"] = len(held)
	// What the Star Map shows of the factions (faction_view.go): every
	// presence and fleet in an observer run, the seen ones otherwise.
	shownP := 0
	for _, loc := range c.Locations {
		shownP += len(shownPresences(loc))
	}
	out["shown_presences"] = shownP
	out["shown_fleets"] = len(shownFleets(c))
	if f := c.Expedition(); f != nil {
		site := ""
		if f.Landed() && c.Locations[f.LandedID].HasSite() {
			site = f.LandedID
		}
		out["expedition"] = map[string]any{"landed": f.Landed(), "site": site, "to": f.ToID,
			"crew": f.Presence.Population, "fuel": f.Presence.Fuel, "last_move": f.LastMove}
	}
	out["viewing"] = wm.view.world
	if ships := vmPlayerShips(wm); ships != nil {
		out["player_ships"] = ships // two or more ships (multiple ships, stage 2)
	}
	if held, fighting := vmPrisoners(wm); held != nil || fighting > 0 {
		out["prisoners"] = held // getting a ship, stage 2 (absent with none)
		out["crew_fighting"] = fighting
	}
	var loadedIDs []string
	for id := range wm.loaded {
		loadedIDs = append(loadedIDs, id)
	}
	sort.Strings(loadedIDs)
	out["loaded"] = vmList(loadedIDs)

	shipOwners := []string{wm.viewedShip().name()}
	ship := storage.ShipProvider{Level: wm.viewedShip().level()}
	out["fuel"] = storage.CountResource(ship, shipOwners, "fuel")
	out["hold"] = vmStock(ship, shipOwners)
	if cur := wm.Current(); cur != nil && cur.level != nil {
		out["site_storage"] = vmStock(storage.LevelProvider{Level: cur.level}, []string{cur.colonyName()})
		out["site_structures"] = vmStructures(cur)
	}

	var crew []any
	hurt := map[string]any{}     // wounds stage 1: name -> wounds, down, carried, in_bed
	ill := map[string]any{}      // stage 3: name -> sick, down, in_bed, keeps_to_bed, page, health
	underfed := map[string]any{} // stage 3, piece 5: name -> "underfed", "badly underfed"
	caught := map[string]any{}   // stage 3, piece 4: name -> what they have caught that does not show yet
	// phases counts the crew everywhere by the phase of their day (working,
	// free, sleeping: their hours), and those resting (in_bed: a sleep task;
	// lying_down: passed out, or on the floor or a bedroll; resting: both).
	phases := map[string]int{"working": 0, "free": 0, "sleeping": 0, "in_bed": 0, "lying_down": 0, "resting": 0}
	reasons := map[string]int{} // the crew's mood reasons, counted by id (ship stations stage 1)
	addCrew := func(ms *MainState, where string) {
		if ms == nil || ms.level == nil {
			return
		}
		colony := ms.colonyName()
		if ms == wm.viewedShip().state() {
			colony = wm.viewedShip().name()
		}
		var rows []map[string]any
		for _, e := range ms.level.Entities {
			if !components.IsColonyWorker(e, colony) {
				continue
			}
			row := map[string]any{"name": entityDisplayName(e), "where": where}
			if e.HasComponent(rlcomponents.Position) {
				pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
				row["x"], row["y"], row["z"] = pc.GetX(), pc.GetY(), pc.GetZ()
			}
			if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.CurrentTask != nil {
				row["task"] = string(wc.CurrentTask.Action)
			}
			if l := components.LifeOf(e); l != nil {
				row["age"], row["origin"], row["traits"] = l.Age, l.Origin, vmList(l.Traits)
				row["job"], row["mood"], row["drafted"] = l.Job, l.Mood, l.Drafted
				moods := []string{}
				for _, m := range l.Moods {
					moods = append(moods, m.ID)
				}
				for _, id := range moods {
					reasons[id]++
				}
				row["moods"] = moods // the reasons' ids (ship stations stage 1)
				row["phase"] = workerai.PhaseOf(e).String()
				switch workerai.PhaseOf(e) {
				case lives.PhaseWork:
					phases["working"]++
				case lives.PhaseFree:
					phases["free"]++
				case lives.PhaseSleep:
					phases["sleeping"]++
				}
				if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.CurrentTask != nil && !wc.CurrentTask.Completed {
					switch wc.CurrentTask.Action {
					case task_requests.SleepAction:
						phases["in_bed"]++ // day_length_plan.md: the day's script counts these
						phases["resting"]++
					case task_requests.PassoutAction:
						phases["lying_down"]++
						phases["resting"]++
					}
				}
				ties := map[string]any{}
				for _, t := range l.Ties {
					ties[t.Name] = t.Opinion
				}
				row["ties"] = ties
			}
			// Wounds stage 1: "cut serious untreated" each, down and carried.
			if wc := components.WoundsOf(e); wc != nil && len(wc.List) > 0 {
				var ws []any
				for _, w := range wc.List {
					t := "untreated"
					if w.Treated() {
						t = w.Treatment
					}
					ws = append(ws, w.Kind+" "+w.Severity+" "+t)
				}
				row["wounds"], row["down"], row["carried"] = ws, wc.Down, workerai.Carried(ms.level, e)
				row["infected"] = wounds.Infected(wc) // stage 2
				hurt[colonistName(e)] = map[string]any{"wounds": ws, "down": wc.Down,
					"carried": workerai.Carried(ms.level, e), "in_bed": workerai.InBed(e), "infected": wounds.Infected(wc), "food": wc.Food, "food_by": wc.FoodBy}
				if nc, ok := e.GetComponent(components.Needs).(*components.NeedsComponent); ok {
					hurt[colonistName(e)].(map[string]any)["hunger"] = nc.Hunger
				}
			}
			// Stage 3, piece 5: how underfed, in the page's words.
			if nc, ok := e.GetComponent(components.Needs).(*components.NeedsComponent); ok && sickness.UnderfedStep(nc) != nil {
				underfed[colonistName(e)] = sickness.UnderfedStep(nc).Name
			}
			// Stage 3, piece 4: caught, and not showing yet.
			if sc := components.SicknessOf(e); sc != nil && len(sc.Caught) > 0 {
				caught[colonistName(e)] = sc.Caught[0].Kind + " " + sc.Caught[0].By
			}
			// Stage 3: "radiation_sickness serious untreated" each, and what
			// the sick are at.
			if workerai.Sick(e) {
				var ss []any
				for _, c := range components.SicknessOf(e).List {
					t := "untreated"
					if c.Treated() {
						t = c.Treatment
					}
					ss = append(ss, c.Kind+" "+c.Severity+" "+t)
				}
				row["sick"] = ss
				is := map[string]any{"sick": ss, "down": workerai.IsDown(e), "in_bed": workerai.InBed(e),
					"keeps_to_bed": workerai.KeepsToBed(ms.level, e), "page": strings.Join(sickLines(e), " | ")}
				if hc, ok := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent); ok {
					is["health"] = hc.Health
				}
				ill[colonistName(e)] = is
			}
			// Wounds stage 2: the lasting marks old wounds left ("Limp").
			if marks := lives.WoundMarks(components.LifeOf(e)); len(marks) > 0 {
				row["marks"] = strings.Join(marks, ", ")
			}
			rows = append(rows, row)
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i]["name"].(string) < rows[j]["name"].(string) })
		for _, r := range rows {
			crew = append(crew, r)
		}
	}
	addCrew(wm.viewedShip().state(), "ship")
	ids := make([]string, 0, len(wm.loaded))
	for id := range wm.loaded {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	owed := map[string]any{}
	for _, id := range ids {
		addCrew(wm.loaded[id], id)
		owed[id] = wm.owed[id]
	}
	if crew == nil {
		crew = []any{}
	}
	out["crew"] = crew
	out["crew_phases"] = phases
	out["crew_moods"] = reasons
	out["hurt"] = hurt
	out["ill"] = ill
	out["caught"] = caught
	out["underfed"] = underfed
	out["sleepers"] = wm.SleepersLeft()
	// Wounds stages 1 and 3: medkits and medicine held aboard and on the site
	// in view (stores and bags), as the crew list counts them.
	heldInView := func(item string) int {
		n := 0
		if wm.viewedShip().state() != nil {
			n += heldOn(wm.viewedShip().level(), item)
		}
		if cur := wm.Current(); cur != nil && cur != wm.viewedShip().state() {
			n += heldOn(cur.level, item)
		}
		return n
	}
	out["medkits"] = heldInView(wounds.Get().Medkit)
	out["medicine"] = heldInView(sickness.Get().Medicine)
	out["pods"] = len(wm.viewedShip().pods())
	out["free_pods"] = wm.FreePods()
	going := []any{}
	for _, e := range wm.viewedShip().colonists() {
		if wm.goingToPod(e) {
			going = append(going, colonistName(e))
		}
	}
	out["to_pods"] = going
	young := []any{}
	for _, ms := range []*MainState{wm.viewedShip().state(), wm.Current()} {
		if ms == nil || ms.level == nil || lives.Now == nil {
			continue
		}
		for _, e := range ms.level.Entities {
			l := components.LifeOf(e)
			if l == nil || l.Born == 0 || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			young = append(young, map[string]any{"name": colonistName(e), "stage": lives.StageOf(l, lives.Now()),
				"days": lives.DaysOld(l, lives.Now()), "blueprint": e.Blueprint, "partner": lives.Partner(l) != ""})
		}
	}
	out["young"] = young
	out["farm"] = vmFarmState(wm)
	out["materials"] = vmMaterialsState(wm)
	out["life_hour"] = lives.HourOf(wm.Campaign.StarTick)
	at := map[string]any{}
	for _, r := range crew {
		w := r.(map[string]any)["where"].(string)
		n, _ := at[w].(int)
		at[w] = n + 1
	}
	out["crew_at"] = at
	onSite := 0
	if wm.Current() != nil {
		onSite, _ = at[wm.viewedShip().orbit()].(int) // its place, or a ship's deck there
	}
	out["crew_on_site"] = onSite
	out["loaded"] = vmList(ids)
	out["owed"] = owed

	if inc := wm.ActiveIncident(); inc != nil {
		out["incident"] = map[string]any{"location_id": inc.LocationID, "where": inc.Where, "victim": inc.Victim}
	} else {
		out["incident"] = nil
	}
	var notes []string
	for _, n := range wm.RecentNotifications(5) {
		notes = append(notes, notificationLine(n))
	}
	out["notifications"] = vmList(notes)

	if b := activeTutorial; b != nil && b.wm == wm {
		out["tutorial"] = map[string]any{
			"step": b.dir.StepID(), "index": b.dir.Index(), "count": b.dir.Count(),
			"done": b.dir.Done(), "skipped": b.dir.Skipped(), "ended": b.ended,
			// panel_covered: the panel is down to its title row below an open
			// storage inspector or HUD modal.
			"panel_covered": b.panel != nil && b.panel.covered,
		}
	} else {
		out["tutorial"] = nil
	}
}

// vmStructures counts the buildable structures (entity buildables such as
// lockers, beds, benches, labs) standing on a level, by blueprint.
func vmStructures(ms *MainState) map[string]any {
	builds := construction.ListBuildables()
	out := map[string]any{}
	for _, ents := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range ents {
			if e == nil || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			if b, ok := builds[e.Blueprint]; ok && b.IsEntity {
				n, _ := out[e.Blueprint].(int)
				out[e.Blueprint] = n + 1
			}
		}
	}
	return out
}

// vmStock maps each resource in storage to its count, fuel included.
func vmStock(p storage.Provider, owners []string) map[string]any {
	names := storage.ListResources(p, owners)
	if !slices.Contains(names, "fuel") {
		names = append(names, "fuel")
	}
	out := map[string]any{}
	for name, n := range storage.CountAll(p, owners, names) {
		if n > 0 {
			out[name] = n
		}
	}
	return out
}

// ---- named targets ----

// vmBridge is a throwaway tutorialBridge for the current frame, so the
// tutorial's highlight resolvers serve as script targets with the tutorial off.
func vmBridge(cur state.StateInterface) *tutorialBridge {
	wm := vmWorld(cur)
	if wm == nil {
		return nil
	}
	b := &tutorialBridge{c: wm.Campaign, wm: wm}
	switch s := cur.(type) {
	case *DashboardState:
		b.lastDash = s
		b.lastCtx = "dash:"
		if s.active >= 0 && s.active < len(s.tabs) {
			b.lastCtx += s.tabs[s.active].id
		}
	case *MainState:
		b.lastSite = s
		b.lastCtx = tutorial.ContextSite
		if s == wm.viewedShip().state() {
			b.lastCtx = tutorial.ContextShip
		}
	}
	return b
}

// vmTarget resolves a script target name to a rectangle (a ring becomes the
// square around its centre). Kinds that depend on the screen are tried
// first, then the tutorial's highlight resolvers.
func vmTarget(cur state.StateInterface, name string) (guest.Rect, bool) {
	var r guest.Router
	switch s := cur.(type) {
	case *TitleState:
		r.Handle("title", func(rest string) (guest.Rect, bool) { return vmTitleTarget(s, rest) })
	case *DashboardState:
		r.Handle("tab", func(rest string) (guest.Rect, bool) { return minuitarget.Tab(s.tabBar, rest) })
		r.Handle("row", func(rest string) (guest.Rect, bool) { return vmDashRow(s, rest) })
		r.Handle("gi", func(rest string) (guest.Rect, bool) { return vmGITarget(s, rest) })
		// factions:site:<location id> is the Factions tab's first row that
		// selects that site.
		r.Handle("factions", func(rest string) (guest.Rect, bool) {
			id, ok := strings.CutPrefix(rest, "site:")
			if !ok || s.active < 0 || s.active >= len(s.tabs) {
				return guest.Rect{}, false
			}
			fp, isF := s.tabs[s.active].panel.(*factionsPanel)
			if !isF {
				return guest.Rect{}, false
			}
			return fp.rowRect(id)
		})
		// legends:chronicle is the chronicle text; legends:datapads the
		// filter row that lists the datapads read.
		r.Handle("legends", func(rest string) (guest.Rect, bool) {
			if s.active < 0 || s.active >= len(s.tabs) {
				return guest.Rect{}, false
			}
			lp, ok := s.tabs[s.active].panel.(*legendsPanel)
			if !ok {
				return guest.Rect{}, false
			}
			if rest == "datapads" {
				if i := slices.Index(lp.keys, datapadsKey); i >= 0 {
					return minuitarget.ListRow(lp.filters, i)
				}
				return guest.Rect{}, false
			}
			if rest != "chronicle" {
				return guest.Rect{}, false
			}
			b := lp.text.GetBounds()
			return guest.Rect{X: float64(b.X), Y: float64(b.Y), W: float64(b.Width), H: float64(b.Height)}, true
		})
	case *MainState:
		r.Handle("hud", func(rest string) (guest.Rect, bool) {
			if s.guiManager == nil {
				return guest.Rect{}, false
			}
			x, y, w, h, ok := s.guiManager.ElementBounds(rest)
			return guest.Rect{X: float64(x), Y: float64(y), W: float64(w), H: float64(h)}, ok
		})
		// menu:<id> is a button in the HUD main menu (Esc): save, load, newgame, quit.
		r.Handle("menu", func(rest string) (guest.Rect, bool) { return vmModalTarget(s, "mainMenu:"+rest) })
		r.Handle("modal", func(rest string) (guest.Rect, bool) { return vmModalTarget(s, rest) })
		r.Handle("tile", func(rest string) (guest.Rect, bool) { return vmTileTarget(s, rest) })
		// settle:dx,dy is the tile dx,dy from the colony's centre, on the
		// level the camera shows.
		r.Handle("settle", func(rest string) (guest.Rect, bool) {
			st := s.MainSettlement
			var dx, dy int
			if st == nil {
				return guest.Rect{}, false
			}
			if _, err := fmt.Sscanf(rest, "%d,%d", &dx, &dy); err != nil {
				return guest.Rect{}, false
			}
			return vmTileTarget(s, fmt.Sprintf("%d,%d,%d", st.CenterX+dx, st.CenterY+dy, s.camera.Z))
		})
		// inspect:close is the entity inspector's Close button.
		r.Handle("inspect", func(rest string) (guest.Rect, bool) {
			if !s.inspectorUp() {
				return guest.Rect{}, false
			}
			switch {
			case rest == "close":
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_close"))
			case rest == "wake" && s.inspector.Wake:
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_wake"))
			case rest == "sleep" && s.inspector.Pick != "":
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_sleep"))
			case rest == "pick" && s.inspector.Pick != "":
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_pick"))
			case rest == "crop" && s.inspector.Crop != "":
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_crop"))
			case rest == "sow" && s.inspector.Crop != "":
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_sow"))
			case rest == "slaughter" && s.inspector.Slaughter:
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_slaughter"))
			case rest == "launch" && s.inspector.Launch:
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_launch"))
			case (rest == "letout" || rest == "keep" || rest == "release") && s.inspector.Prisoner:
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_" + rest))
			case rest == "move" && s.inspector.MoveTo != "":
				return minuitarget.Element(s.inspector.modal.FindChildByID("ei_move"))
			}
			return guest.Rect{}, false
		})
		// unittab:<id> is a tab of the unit modal (who, work, status, gear).
		r.Handle("unittab", func(rest string) (guest.Rect, bool) {
			if s.guiManager == nil {
				return guest.Rect{}, false
			}
			rc, ok := s.guiManager.UnitTabRect(rest)
			if !ok {
				return guest.Rect{}, false
			}
			return guest.Rect{X: float64(rc.X), Y: float64(rc.Y), W: float64(rc.Width), H: float64(rc.Height)}, true
		})
		// yard:gap and yard:helm are the tiles the "yard hull" debug command
		// left: the gap in its wall, a free floor inside it; yard:helm_up and
		// yard:stairs the "yard deck" command's: a floor on the upper deck,
		// the stairs up to it; yard:spot the "yard spot" command's.
		r.Handle("yard", func(rest string) (guest.Rect, bool) {
			p, ok := vmYardTiles[rest]
			if !ok {
				return guest.Rect{}, false
			}
			return vmTileTarget(s, fmt.Sprintf("%d,%d,%d", p[0], p[1], p[2]))
		})
		// airlock:<n> is the nth tile of the floor between the airlock's
		// doors, in reading order; airlock:in<n> and airlock:out<n> of the
		// free floor on the ship's side of it and outside it, nearest
		// first; airlock:waiting the first person waiting at it.
		r.Handle("airlock", func(rest string) (guest.Rect, bool) {
			_, _, ch := airlockDoorsOf(s.level)
			if rest == "waiting" {
				ch = nil
				for _, e := range colonyWorkersOn(s.level, s.colonyName()) {
					if x, y, z, ok := entityXYZ(e); ok && workerai.AirlockLine(e) != "" {
						ch = append(ch, [3]int{x, y, z})
					}
				}
				rest = "0"
			} else if n, ok := strings.CutPrefix(rest, "in"); ok {
				ch, rest = airlockSide(s.level, false), n
			} else if n, ok := strings.CutPrefix(rest, "out"); ok {
				ch, rest = airlockSide(s.level, true), n
			}
			n, err := strconv.Atoi(rest)
			if err != nil || n < 0 || n >= len(ch) {
				return guest.Rect{}, false
			}
			return vmTileTarget(s, fmt.Sprintf("%d,%d,%d", ch[n][0], ch[n][1], ch[n][2]))
		})
		// focused is the tile of the entity the last "focus" debug command
		// centred the camera on, where it stands now.
		r.Handle("focused", func(string) (guest.Rect, bool) {
			pc, ok := entityPos(vmFocused)
			if !ok {
				return guest.Rect{}, false
			}
			return vmTileTarget(s, fmt.Sprintf("%d,%d,%d", pc.GetX(), pc.GetY(), pc.GetZ()))
		})
		// alert:<n> is the nth ship alert's line (0: the top one).
		r.Handle("alert", func(rest string) (guest.Rect, bool) {
			var n int
			if _, err := fmt.Sscanf(rest, "%d", &n); err != nil {
				return guest.Rect{}, false
			}
			lines := s.alertLayout()
			if n < 0 || n >= len(lines) {
				return guest.Rect{}, false
			}
			l := lines[n]
			return guest.Rect{X: float64(l.x), Y: float64(l.y), W: float64(l.w), H: float64(l.h)}, true
		})
		r.Handle("btn", func(rest string) (guest.Rect, bool) {
			if rest == "dashboard" && s.dashboardBtn != nil {
				return minuitarget.Element(s.dashboardBtn)
			}
			if rest == "ff" && s.ffShown() {
				return minuitarget.Element(s.ffBtn)
			}
			return guest.Rect{}, false
		})
	}
	if b := vmBridge(cur); b != nil {
		r.Fallback(func(name string) (guest.Rect, bool) { return vmBridgeTarget(b, name) })
	}
	return r.Target(name)
}

func fromHL(hl highlight, found bool) (guest.Rect, bool) {
	if !found {
		return guest.Rect{}, false
	}
	if hl.radius > 0 {
		return guest.Rect{X: float64(hl.x - 1), Y: float64(hl.y - 1), W: 2, H: 2}, true
	}
	return guest.Rect{X: float64(hl.x), Y: float64(hl.y), W: float64(hl.w), H: float64(hl.h)}, true
}

// vmBridgeTarget resolves the kinds backed by the tutorial's highlights.
func vmBridgeTarget(b *tutorialBridge, name string) (guest.Rect, bool) {
	kind, rest, _ := strings.Cut(name, ":")
	switch kind {
	case "dash":
		return fromHL(b.dashHighlight(rest))
	case "star":
		return fromHL(b.starHighlight(rest))
	case "job":
		return fromHL(b.jobHighlight(rest))
	case "ship":
		if rest == "pod" { // the first occupied pod on screen (colonist lives)
			return fromHL(b.shipPodHighlight())
		}
		if rest == "vat" { // the first algae vat on screen (farming)
			return fromHL(b.shipVatHighlight())
		}
		if rest == "drive" { // the FTL drive (the damaged opening)
			return fromHL(b.shipDriveHighlight())
		}
		return fromHL(b.shipHoldHighlight())
	case "inspector":
		if rest == "beam" || rest == "list" {
			return fromHL(b.inspectorHighlight(rest))
		}
		return vmInspectorTarget(b.openInspector(), rest)
	case "region":
		return fromHL(b.regionHighlight(rest))
	case "entity":
		if bp, n, has := strings.Cut(rest, ":"); has {
			return vmNthEntity(b, bp, n)
		}
		if b.lastCtx == tutorial.ContextShip {
			return fromHL(b.entityHighlightOn(b.lastSite, rest)) // aboard (a grey run's vat)
		}
		return fromHL(b.entityHighlight(rest))
	case "holding":
		// "holding:<blueprint>" is the first container on the site on screen
		// that holds some (the damaged opening: wherever the part was put).
		return vmHolding(b, rest)
	case "tutorial":
		return vmTutorialTarget(rest)
	case "popup":
		return vmPopupTarget(b.wm, rest)
	}
	return guest.Rect{}, false
}

func vmTitleTarget(s *TitleState, name string) (guest.Rect, bool) {
	var el minui.Element
	switch s.screen {
	case screenMain:
		switch name {
		case "new":
			el = s.newBtn
		case "load":
			el = s.loadBtn
		case "settings":
			el = s.settingsBtn
		case "quit":
			el = s.quitBtn
		}
	case screenNewSettlement:
		switch name {
		case "name":
			el = s.nameInput
		case "seed":
			el = s.seedInput
		case "tutorial":
			el = s.tutorialToggle
		case "factions_minus":
			el = s.factionsMinus
		case "factions_plus":
			el = s.factionsPlus
		case "size_prev":
			el = s.sizePrev
		case "size_next":
			el = s.sizeNext
		case "max_derelicts":
			el = s.derelictsInput
		case "race_prev":
			el = s.racePrev
		case "race_next":
			el = s.raceNext
		case "vessel_prev", "vessel_next", "mission_prev", "mission_next", "crew_prev", "crew_next":
			for _, r := range s.setupRows {
				if s.setupShown() && !s.setupLocked() {
					if name == r.key+"_prev" {
						el = r.prev
					} else if name == r.key+"_next" {
						el = r.next
					}
				}
			}
		case "launch":
			el = s.generateBtn
		case "cancel":
			el = s.cancelBtn
		case "player_group_minus":
			el = s.playerGMinus
		case "player_group_plus":
			el = s.playerGPlus
		default:
			// rival_prev_N, rival_next_N, rival_group_minus_N, rival_group_plus_N
			var kind string
			var n int
			for _, k := range []string{"rival_group_minus_", "rival_group_plus_", "rival_prev_", "rival_next_"} {
				if v, ok := strings.CutPrefix(name, k); ok {
					if i, err := strconv.Atoi(v); err == nil {
						kind, n = k, i
					}
					break
				}
			}
			if kind != "" && n >= 0 && n < len(s.rivals) {
				r := s.rivals[n]
				el = map[string]minui.Element{"rival_prev_": r.prev, "rival_next_": r.next,
					"rival_group_minus_": r.gMinus, "rival_group_plus_": r.gPlus}[kind]
			}
		}
	case screenLoad:
		switch name {
		case "load_confirm":
			el = s.loadConfirm
		case "load_cancel":
			el = s.loadCancel
		}
		if strings.HasPrefix(name, "save:") {
			for i, n := range s.campaignNames {
				if n == strings.TrimPrefix(name, "save:") {
					return minuitarget.ListRow(s.saveListBox, i)
				}
			}
		}
	}
	if el == nil {
		return guest.Rect{}, false
	}
	if t, ok := el.(*minui.Toggle); ok {
		// A toggle's bounds can be zero-sized; its box sits at its position.
		x, y := t.GetAbsolutePosition()
		r := t.GetBounds()
		return guest.Rect{X: float64(x), Y: float64(y), W: float64(max(r.Width, 20)), H: float64(max(r.Height, 20))}, true
	}
	return minuitarget.Element(el)
}

// vmDashRow resolves row:locList:<location id>, row:shipList:<n>,
// row:planList:<n> and row:crew:<n> on the dashboard.
func vmDashRow(d *DashboardState, rest string) (guest.Rect, bool) {
	list, key, _ := strings.Cut(rest, ":")
	n, nerr := strconv.Atoi(key)
	if cp, ok := d.tabs[d.active].panel.(*coloniesPanel); ok && list == "colonies" {
		// row:colonies:<n> is the Colonies tab's nth row; row:colonies:<id>
		// that world's (remote command).
		for i, r := range cp.rows {
			if r.ID == key {
				n, nerr = i, nil
			}
		}
		if nerr == nil && n >= 0 && n < len(cp.rows) {
			return minuitarget.ListRow(cp.list, n)
		}
		return guest.Rect{}, false
	}
	if sp, ok := d.tabs[d.active].panel.(*shipsPanel); ok && (list == "xferPeople" || list == "xferCargo") {
		// row:xferPeople:<n> and row:xferCargo:<n|blueprint>: the Ships
		// tab's transfer lists (stage 4).
		lb, rows := sp.xfer.people, len(sp.xfer.awake)+len(sp.xfer.pods)
		if list == "xferCargo" {
			lb, rows = sp.xfer.cargo, len(sp.xfer.stocks)
			for i, bp := range sp.xfer.stocks {
				if bp == key {
					n, nerr = i, nil
				}
			}
		}
		if nerr == nil && n >= 0 && n < rows {
			lb.ScrollTo(n) // a row scrolled out of view does not resolve (the hold lists the suit locker's outfits too)
			return minuitarget.ListRow(lb, n)
		}
		return guest.Rect{}, false
	}
	if sp, ok := d.tabs[d.active].panel.(*shipsPanel); ok && list == "ships" {
		// row:ships:<n> is the Ships tab's nth row; row:ships:<ship id>
		// that ship's (multiple ships stage 2).
		for i, id := range sp.ids {
			if id == key {
				n, nerr = i, nil
			}
		}
		if nerr == nil && n >= 0 && n < len(sp.ids) {
			return minuitarget.ListRow(sp.list, n)
		}
		return guest.Rect{}, false
	}
	if cp, ok := d.tabs[d.active].panel.(*crewPanel); ok && list == "crew" {
		// row:crew:<n> is the Crew tab's nth row (wounds stage 1's script
		// picks the downed).
		if nerr == nil && n >= 0 && n < len(cp.crew) {
			return minuitarget.ListRow(cp.list, n)
		}
		return guest.Rect{}, false
	}
	if p := d.starMapPanel(); p != nil && d.tabs[d.active].id == "starmap" {
		switch list {
		case "locList":
			// row:locList:start is the landfall system's row;
			// row:locList:unidentified:<n> the nth nearest system nobody has
			// identified (the galaxy's ids move with the seed).
			if key == "start" && d.campaign.Locations["start"] == nil {
				key = d.campaign.StartID
			}
			key = vmGateAlias(d.campaign, key)
			if n, ok := strings.CutPrefix(key, "unidentified:"); ok {
				i, err := strconv.Atoi(n)
				for _, lid := range p.locIDs {
					if l := d.campaign.Locations[lid]; l != nil && !l.Identified && l.HasSite() {
						if err == nil && i == 0 {
							key = lid
							break
						}
						i--
					}
				}
			}
			if !strings.HasPrefix(key, "yours:") {
				// Every system is listed, so most rows sit below the box:
				// scroll the row into view.
				for j, lid := range p.locIDs {
					if lid == key {
						p.locList.ScrollTo(j)
						return minuitarget.ListRow(p.locList, j)
					}
				}
			}
			if n, ok := strings.CutPrefix(key, "yours:"); ok {
				// row:locList:yours:<n>: the nth world the player holds
				// (a spreading race's run).
				i, err := strconv.Atoi(n)
				held := d.campaign.PlayerSites()
				if err != nil || i < 0 || i >= len(held) {
					return guest.Rect{}, false
				}
				key = held[i].ID
				for j, lid := range p.locIDs {
					if lid == key {
						p.locList.ScrollTo(j) // a row scrolled out of view does not resolve
						return minuitarget.ListRow(p.locList, j)
					}
				}
			}
			if r, ok := p.rowRect(key); ok {
				return minuitarget.FromRect(r), true
			}
			return guest.Rect{}, false
		case "shipList":
			if nerr == nil {
				return minuitarget.ListRow(p.shipList, n)
			}
		case "planList":
			if nerr == nil {
				return minuitarget.ListRow(p.planList, n)
			}
		}
	}
	return guest.Rect{}, false
}

// vmGITarget resolves the Global Inventory tab's buttons: gi:beam_down, gi:beam_up.
func vmGITarget(d *DashboardState, name string) (guest.Rect, bool) {
	if d.tabs[d.active].id != "inventory" {
		return guest.Rect{}, false
	}
	p, ok := d.tabs[d.active].panel.(*globalInvPanel)
	if !ok {
		return guest.Rect{}, false
	}
	switch name {
	case "beam_down":
		return minuitarget.Element(p.beamDownBtn)
	case "beam_up":
		return minuitarget.Element(p.beamUpBtn)
	}
	return guest.Rect{}, false
}

// vmInspectorTarget resolves inspector:amount, :all, :close and :item:<blueprint>.
func vmInspectorTarget(insp *StorageInspectorModal, name string) (guest.Rect, bool) {
	if insp == nil {
		return guest.Rect{}, false
	}
	switch {
	case name == "amount":
		return minuitarget.Element(insp.amountInput)
	case name == "close":
		return minuitarget.Element(insp.modal.FindChildByID("si_close"))
	case name == "all":
		return minuitarget.Element(insp.modal.FindChildByID("si_all"))
	case strings.HasPrefix(name, "item:"):
		bp := strings.TrimPrefix(name, "item:")
		for i, b := range insp.invBPs {
			if b == bp {
				return minuitarget.ListRow(insp.invList, i)
			}
		}
	}
	return guest.Rect{}, false
}

func vmTutorialTarget(name string) (guest.Rect, bool) {
	b := activeTutorial
	if b == nil || b.panel == nil {
		return guest.Rect{}, false
	}
	p := b.panel
	switch name {
	case "skip":
		if !p.ending && !p.collapsed && !p.covered {
			return minuitarget.Element(p.skipBtn)
		}
	case "manual":
		if step := b.dir.Current(); !p.ending && !p.collapsed && !p.covered && step != nil && step.Topic != "" {
			return minuitarget.Element(p.manualBtn)
		}
	case "close":
		if p.ending && !p.collapsed {
			return minuitarget.Element(p.closeBtn)
		}
	case "collapse":
		if !p.covered {
			return minuitarget.Element(p.collapseBtn)
		}
	}
	return guest.Rect{}, false
}

func vmPopupTarget(wm *WorldManager, name string) (guest.Rect, bool) {
	// The Contact popup (phase D): popup:evade, popup:board, popup:parley.
	if wm != nil && wm.encPopup != nil && wm.Campaign != nil && wm.Campaign.Encounter.Pending() {
		id := map[string]string{"evade": "encounter_evade", "board": "encounter_board", "parley": "encounter_parley", "fight": "encounter_fight"}[name]
		if id == "" {
			return guest.Rect{}, false
		}
		return minuitarget.Element(wm.encPopup.modal.FindChildByID(id))
	}
	// A notice of a ship: popup:go, popup:pause, popup:view.
	if wm != nil && wm.notePopup != nil && len(wm.notices) > 0 {
		id := map[string]string{"go": "notice_go", "pause": "notice_pause", "view": "notice_view"}[name]
		if id == "" {
			return guest.Rect{}, false
		}
		return minuitarget.Element(wm.notePopup.modal.FindChildByID(id))
	}
	if wm == nil || wm.popup == nil || wm.ActiveIncident() == nil {
		return guest.Rect{}, false
	}
	id := map[string]string{"pause": "incident_pause", "travel": "incident_travel", "view": "incident_view", "ignore": "incident_ignore"}[name]
	if id == "" {
		return guest.Rect{}, false
	}
	return minuitarget.Element(wm.popup.modal.FindChildByID(id))
}

// vmModalTarget resolves modal:<modal>:<sub> inside a named HUD modal, with
// minuitarget.Modal's grammar: close, <element id>, row:<list id>:<n>,
// item:<list id>:<text>.
func vmModalTarget(s *MainState, spec string) (guest.Rect, bool) {
	if s.guiManager == nil {
		return guest.Rect{}, false
	}
	modal, rest, _ := strings.Cut(spec, ":")
	return minuitarget.Modal(s.guiManager.ModalElement(modal, ""), rest)
}

// vmNthEntity resolves entity:<blueprint>:<n>, the nth living entity of that
// blueprint on screen at the camera's level, in level order (0-based).
func vmNthEntity(b *tutorialBridge, bp, nth string) (guest.Rect, bool) {
	n, err := strconv.Atoi(nth)
	s := b.liveSite()
	if err != nil || s == nil || s.level == nil {
		return guest.Rect{}, false
	}
	for _, ents := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
		for _, e := range ents {
			if e == nil || e.Blueprint != bp || !e.HasComponent(rlcomponents.Position) || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if pc.GetZ() != s.camera.Z || !s.camera.Contains(pc.GetX(), pc.GetY(), pc.GetZ()) {
				continue
			}
			if n == 0 {
				hl, ok := b.tileHighlight(s, pc.GetX(), pc.GetY(), pc.GetZ(), 0)
				return guest.Rect{X: float64(hl.x), Y: float64(hl.y), W: float64(hl.w), H: float64(hl.h)}, ok
			}
			n--
		}
	}
	return guest.Rect{}, false
}

// vmHolding is the first storage container on the live site, on screen,
// that holds some of bp.
func vmHolding(b *tutorialBridge, bp string) (guest.Rect, bool) {
	s := b.liveSite()
	if s == nil || s.level == nil {
		return guest.Rect{}, false
	}
	for _, ents := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
		for _, e := range ents {
			if e == nil || !e.HasComponent(components.Storage) || !e.HasComponent(rlcomponents.Position) ||
				e.GetComponent(components.Storage).(*components.StorageComponent).CountResource(bp) == 0 {
				continue
			}
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if !s.camera.Contains(pc.GetX(), pc.GetY(), pc.GetZ()) {
				continue
			}
			hl, ok := b.tileHighlight(s, pc.GetX(), pc.GetY(), pc.GetZ(), 0)
			return guest.Rect{X: float64(hl.x), Y: float64(hl.y), W: float64(hl.w), H: float64(hl.h)}, ok
		}
	}
	return guest.Rect{}, false
}

// vmTileTarget resolves tile:x,y,z to that tile's screen square.
func vmTileTarget(s *MainState, rest string) (guest.Rect, bool) {
	parts := strings.Split(rest, ",")
	if len(parts) != 3 {
		return guest.Rect{}, false
	}
	var v [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return guest.Rect{}, false
		}
		v[i] = n
	}
	if !s.camera.Contains(v[0], v[1], v[2]) || v[2] != s.camera.Z {
		return guest.Rect{}, false
	}
	x, y := s.camera.WorldToScreenF(v[0], v[1])
	return guest.Rect{X: float64(x), Y: float64(y), W: float64(s.camera.TileW), H: float64(s.camera.TileH)}, true
}

// vmCandidates are names worth listing when they resolve; the engine keeps
// those vmTarget resolves.
func vmCandidates(cur state.StateInterface) []string {
	names := []string{
		"title:new", "title:load", "title:settings", "title:quit", "title:name", "title:seed",
		"title:tutorial", "title:factions_minus", "title:factions_plus", "title:launch", "title:max_derelicts",
		"title:vessel_prev", "title:vessel_next", "title:mission_prev", "title:mission_next", "title:crew_prev", "title:crew_next", "title:cancel", "title:load_confirm", "title:load_cancel",
		"tab:starmap", "tab:crew", "tab:inventory", "tab:quests", "tab:encyclopedia",
		"dash:returnSiteBtn", "dash:returnShipBtn", "dash:saveBtn", "dash:locList", "dash:locateBtn",
		"dash:travelBtn", "dash:viewBtn", "dash:shipList", "dash:planList", "dash:beamDownBtn", "dash:beamUpBtn", "dash:scanBtn",
		"star:" + tutorial.AtTutorial, "star:" + tutorial.AtNext,
		"gi:beam_down", "gi:beam_up", "ship:hold", "btn:dashboard",
		"inspector:beam", "inspector:list", "inspector:amount", "inspector:all", "inspector:close",
		"menu:save", "menu:load", "menu:newgame", "menu:quit",
		"modal:colonistModal:close", "modal:craftingModal:close", "modal:researchModal:close",
		"inspect:close", "inspect:wake", "inspect:sleep", "inspect:pick", "inspect:crop", "inspect:sow", "inspect:slaughter", "inspect:launch", "yard:gap", "yard:helm", "yard:helm_up", "yard:stairs", "yard:spot", "airlock:0", "airlock:1", "airlock:2", "airlock:3", "airlock:4", "airlock:5", "airlock:in0", "airlock:out0", "airlock:waiting", "dash:podsBtn", "dash:tmFTL", "dash:tmRegular", "dash:tmCancel", "btn:ff", "unittab:who", "unittab:work", "unittab:status", "unittab:gear", "focused",
		"tutorial:skip", "tutorial:manual", "tutorial:close", "tutorial:collapse",
		"popup:pause", "popup:travel", "popup:ignore", "popup:evade", "popup:board", "popup:parley", "popup:go",
		"hud:cat_orders", "hud:cat_walls", "hud:cat_floors", "hud:cat_stairs", "hud:cat_structures", "hud:cat_doors",
		"hud:order_dig", "hud:order_mine", "hud:build_storage_locker", "hud:build_bed",
		"hud:build_basic_workbench", "hud:build_research_lab",
		"region:tut_outcrop", "region:tut_rations", "settle:0,0",
		"entity:colonist", "entity:storage_locker", "entity:basic_workbench", "entity:research_lab",
	}
	switch s := cur.(type) {
	case *DashboardState:
		if p := s.starMapPanel(); p != nil {
			for _, id := range p.locIDs {
				names = append(names, "row:locList:"+id)
			}
			for i := range p.shipList.Items {
				names = append(names, fmt.Sprintf("row:shipList:%d", i))
			}
			for i := range p.planList.Items {
				names = append(names, fmt.Sprintf("row:planList:%d", i))
			}
		}
	case *TitleState:
		for _, n := range s.campaignNames {
			names = append(names, "title:save:"+n)
		}
	}
	if b := vmBridge(cur); b != nil {
		if insp := b.openInspector(); insp != nil {
			for _, bp := range insp.invBPs {
				names = append(names, "inspector:item:"+bp)
			}
		}
	}
	return names
}

// ---- debug commands ----

// vmDebug runs "cheat <console command>" on the live level, or
// "incident <location id|ship>" to raise the away-damage popup for a level.
func vmDebug(cur state.StateInterface, cmd string) (string, error) {
	verb, rest, _ := strings.Cut(strings.TrimSpace(cmd), " ")
	rest = strings.TrimSpace(rest)
	// The location ids "start" and "controls" name the landfall system and
	// the gate's controls world (the galaxy's ids move with the seed).
	if wm := vmWorld(cur); wm != nil && wm.Campaign.Locations["start"] == nil {
		f := strings.Fields(rest)
		for i := range f {
			switch f[i] {
			case "start":
				f[i] = wm.Campaign.StartID
			default:
				f[i] = vmGateAlias(wm.Campaign, f[i])
			}
		}
		rest = strings.Join(f, " ")
	}
	switch verb {
	case "reveal":
		// "reveal all" marks every history event known, as if every datapad
		// had been read: a long chronicle for the Legends tab. "reveal map"
		// draws the whole level on screen, seen or not (a frame of a site
		// beyond the party's sight).
		if strings.TrimSpace(rest) == "map" {
			s, ok := cur.(*MainState)
			if !ok || s.level == nil {
				return "", fmt.Errorf("reveal map needs a level on screen")
			}
			s.level.RevealAll = true
			return "map revealed", nil
		}
		wm := vmWorld(cur)
		if wm == nil || wm.Campaign.History == nil || rest != "all" {
			return "", fmt.Errorf("usage: reveal all (needs a campaign)")
		}
		h := wm.Campaign.History
		for _, e := range h.Events {
			h.MarkKnown(e.ID)
		}
		return fmt.Sprintf("%d events known", len(h.Known)), nil
	case "datapad":
		// Put the first colonist on the nearest lore datapad, as if it had
		// walked there; the next update picks it up.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil {
			return "", fmt.Errorf("datapad needs a site on screen")
		}
		var who *ecs.Entity
		for _, e := range s.level.Entities {
			if components.IsColonyWorker(e, s.colonyName()) {
				who = e
				break
			}
		}
		if who == nil {
			return "", fmt.Errorf("no colonist on the site")
		}
		wpc := who.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		var best *rlcomponents.PositionComponent
		bestD := -1
		for _, e := range s.level.Entities {
			if e == nil || !e.HasComponent(components.Datapad) {
				continue
			}
			if dp := e.GetComponent(components.Datapad).(*components.DatapadComponent); dp.EventID == "" || dp.QuestID != "" {
				continue
			}
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			dx, dy := pc.GetX()-wpc.GetX(), pc.GetY()-wpc.GetY()
			if d := dx*dx + dy*dy; bestD < 0 || d < bestD {
				best, bestD = pc, d
			}
		}
		if best == nil {
			return "", fmt.Errorf("no lore datapad on the site")
		}
		wpc.SetPosition(best.GetX(), best.GetY(), best.GetZ())
		s.camera.CenterOn(best.GetX(), best.GetY(), best.GetZ())
		return fmt.Sprintf("%d,%d,%d", best.GetX(), best.GetY(), best.GetZ()), nil
	case "messages":
		// "messages off" hides the site's message log, "messages on" shows
		// it again (trailer footage: vmtest/trailer/).
		s, ok := cur.(*MainState)
		if !ok || (rest != "on" && rest != "off") {
			return "", fmt.Errorf("usage: messages on|off (on a site)")
		}
		s.guiManager.SetMessagesVisible(rest == "on")
		return rest, nil
	case "wake":
		// "wake <n>" wakes the first n occupied pods aboard, in order; "wake
		// <name>" the one with that sleeper (colonist lives: a human run
		// starts with nobody awake). No pods (another race): nothing.
		wm := vmWorld(cur)
		if wm == nil || rest == "" {
			return "", fmt.Errorf("usage: wake <count|name>")
		}
		n, err := strconv.Atoi(rest)
		woke := 0
		for _, p := range wm.viewedShip().pods() {
			sp := components.StasisPodOf(p)
			if sp.Sleeper == nil || err == nil && sp.Unpowered {
				continue // a dark pod (the damaged opening) cannot be opened
			}
			if err != nil && sp.Sleeper.Name != rest {
				continue
			}
			if err == nil && woke >= n {
				break
			}
			if _, werr := wm.WakeSleeper(p); werr != nil {
				return "", werr
			}
			woke++
			if err != nil {
				break
			}
		}
		return fmt.Sprintf("woke %d", woke), nil
	case "journeys":
		// "journeys played" makes the Star Map's Travel a played journey
		// (modes, transit); "journeys instant" the old instant jump, the
		// guest's default (FTL plan, stage 2).
		switch strings.TrimSpace(rest) {
		case "played":
			instantJourneys = false
		case "instant":
			instantJourneys = true
		default:
			return "", fmt.Errorf("usage: journeys played|instant")
		}
		return "journeys " + rest, nil
	case "opening":
		// "opening damaged" makes the next new human run open damaged (the
		// drive down: expedition plan, stage 0); "opening sound" with a
		// sound ship, the guest's default.
		switch strings.TrimSpace(rest) {
		case "damaged":
			soundOpening = false
		case "sound":
			soundOpening = true
		default:
			return "", fmt.Errorf("usage: opening damaged|sound")
		}
		return "opening " + rest, nil
	case "expedition":
		// "expedition random" makes the next new human run roll the rows
		// left on Random from the seed (expedition plan, stage 1);
		// "expedition colony" makes Random the colony ship with a standard
		// crew, the guest's default.
		switch strings.TrimSpace(rest) {
		case "random":
			randomIsColony = false
		case "colony":
			randomIsColony = true
		default:
			return "", fmt.Errorf("usage: expedition random|colony")
		}
		return "expedition " + rest, nil
	case "mission":
		// "mission <outcome>" makes that outcome what is at the mission's
		// place (expedition plan, stage 3), before anyone has been there.
		wm := vmWorld(cur)
		id := strings.TrimSpace(rest)
		if wm == nil || !campaign.SetMissionOutcome(wm.Campaign, id) {
			return "", fmt.Errorf("usage: mission <outcome> (a mission not yet found)")
		}
		return "mission outcome " + id + " at " + wm.Campaign.Mission.LocationID, nil
	case "hull":
		// "hull" frames the ship's whole starting hull (expedition plan,
		// stage 2): the tile size halved until it fits beside the sidebar
		// with room round it for the minimap and the messages (so every
		// hull fits at 16px, one scale for all), the camera on its middle.
		s, ok := cur.(*MainState)
		if !ok || s.wm == nil || s.level == nil {
			return "", fmt.Errorf("usage: hull (needs the ship on screen)")
		}
		h := s.wm.viewedShip().hull()
		tw := 32
		for tw > view.MinTileSize && (h.W()*tw > s.camera.CanvasW-view.SidebarWidth-16*tw || h.H()*tw > s.camera.CanvasH-12*tw) {
			tw /= 2
		}
		s.camera.TileW, s.camera.TileH = tw, tw
		s.camera.CenterOn(h.OX+h.W()/2, h.OY+h.H()/2, ship.HullDeck)
		return fmt.Sprintf("%s %dx%d tile %d", h.ID, h.W(), h.H(), tw), nil
	case "breach":
		return vmBreachDebug(vmWorld(cur), rest) // hull breach plan, stage 1 (hull_breach.go)
	case "air":
		// "air wear <n>" puts life support's condition at 100 - n (ship
		// stations, stage 2b).
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		if wm == nil || len(f) != 2 || f[0] != "wear" {
			return "", fmt.Errorf("usage: air wear <0-100>, in a campaign")
		}
		n, err := strconv.ParseFloat(f[1], 64)
		if err != nil || n < 0 || n > 100 {
			return "", fmt.Errorf("usage: air wear <0-100>")
		}
		wm.viewedShip().record().AirWear = n
		return fmt.Sprintf("air %.0f", wm.viewedShip().airCondition()), nil
	case "shiphit":
		// "shiphit gun|drive|air|shield": damage one station of the ship in
		// view as a hit in its room does (ship combat, piece 2b), the first
		// of its kind; "shiphit land": a whole hit lands on her now, as one of
		// the other ship's does.
		wm := vmWorld(cur)
		if wm == nil {
			return "", fmt.Errorf("no campaign")
		}
		if strings.TrimSpace(rest) == "land" {
			live, _ := cur.(*MainState)
			wm.strikeOurs(wm.viewedShip(), 8, live)
			return "hit", nil
		}
		return wm.viewedShip().hitStation(strings.TrimSpace(rest))
	case "apart":
		// "apart [ticks]": the hull of the ship in view is gone and she comes
		// apart, as when she is beaten; with ticks, so many are left on her
		// clock (ship combat stage 3, piece 3).
		wm := vmWorld(cur)
		if wm == nil || wm.viewedShip() == nil {
			return "", fmt.Errorf("usage: apart [ticks] (needs a ship)")
		}
		sh := wm.viewedShip()
		if sh.rec.Apart == 0 {
			sh.rec.HullLost = sh.rec.FullHull()
			wm.comeApart(sh)
		}
		if n, err := strconv.Atoi(strings.TrimSpace(rest)); err == nil && n > 0 {
			sh.rec.Apart = n
		}
		return fmt.Sprintf("%s: %d ticks left", sh.title(), sh.rec.Apart), nil
	case "drive":
		// "drive restore" repairs the drive now; "drive part" puts its part
		// in the ship's hold (the damaged opening); "drive wear <n>" puts the
		// drive's condition at 100 - n (ship stations, stage 2a).
		wm := vmWorld(cur)
		if wm == nil {
			return "", fmt.Errorf("no campaign")
		}
		if f := strings.Fields(rest); len(f) == 2 && f[0] == "wear" {
			n, err := strconv.ParseFloat(f[1], 64)
			if err != nil || n < 0 || n > 100 {
				return "", fmt.Errorf("usage: drive wear <0-100>")
			}
			wm.viewedShip().record().DriveWear = n
			return fmt.Sprintf("drive %.0f", wm.viewedShip().driveCondition()), nil
		}
		switch strings.TrimSpace(rest) {
		case "restore":
			if !wm.viewedShip().record().DriveDown() {
				return "", fmt.Errorf("the drive is not down")
			}
			wm.restoreDrive(wm.viewedShip())
			return "drive restored", nil
		case "part":
			if !wm.viewedShip().putPartAboard() {
				return "", fmt.Errorf("the hold refused the part")
			}
			return "part aboard", nil
		}
		return "", fmt.Errorf("usage: drive restore|part")
	case "journey":
		// "journey regular|ftl [location id]": the ship in view sets off
		// as the travel window's button would, for the place given or the
		// nearest the journey takes days to (ship stations, stage 2a).
		return vmJourney(vmWorld(cur), rest)
	case "arrive":
		// "arrive" ends the journey under way now (the ship arrives).
		wm := vmWorld(cur)
		if wm == nil || !wm.viewedShip().record().InTransit() {
			return "", fmt.Errorf("not in transit")
		}
		t := wm.viewedShip().transit()
		for wm.viewedShip().transit() == t { // this journey only: a route goes on to its next leg (stage 6)
			wm.Campaign.TickStarDate()
			wm.stepTransit(wm.viewedShip())
		}
		return "arrived at " + t.To, nil
	case "outcome":
		// "outcome haunt|incursion" plays the ship's outcome now; "outcome
		// corrupt|turned <name>" a robot's (FTL plan, stage 5).
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		if wm == nil || len(f) == 0 {
			return "", fmt.Errorf("usage: outcome haunt|incursion|corrupt <name>|turned <name>")
		}
		rng := rand.New(rand.NewSource(int64(len(rest))))
		switch f[0] {
		case outcomeHaunt:
			wm.haunt(wm.viewedShip(), rng)
		case outcomeIncursion:
			wm.incursion(wm.viewedShip(), rng)
		case outcomeCorrupt, outcomeTurned:
			name := strings.Join(f[1:], " ")
			for _, e := range wm.viewedShip().robotsAboard() {
				if colonistName(e) == name {
					wm.robotOutcome(e, f[0])
					return f[0] + " " + name, nil
				}
			}
			return "", fmt.Errorf("no robot aboard named %q", name)
		default:
			return "", fmt.Errorf("unknown outcome %q", f[0])
		}
		return f[0], nil
	case "shield":
		// "shield <0-100>" puts the ship's transit shield at that condition
		// (FTL plan, stage 4).
		wm := vmWorld(cur)
		n, err := strconv.Atoi(strings.TrimSpace(rest))
		if wm == nil || err != nil || n < 0 || n > 100 {
			return "", fmt.Errorf("usage: shield <0-100>")
		}
		e := wm.viewedShip().shield()
		if e == nil {
			return "", fmt.Errorf("no shield aboard")
		}
		hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
		hc.Health = n * hc.MaxHealth / 100
		setShieldSprite(e)
		return fmt.Sprintf("shield %d (%s)", wm.viewedShip().shieldCondition(), wm.viewedShip().shieldBand()), nil
	case "expose":
		// "expose <name> shaken|marked|<mark id>" gives a person aboard an
		// exposure outcome now (FTL plan, stage 3).
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		if wm == nil || len(f) < 2 {
			return "", fmt.Errorf("usage: expose <name> shaken|marked|<mark id>")
		}
		name, what := strings.Join(f[:len(f)-1], " "), f[len(f)-1]
		for _, e := range wm.viewedShip().people() {
			if colonistName(e) != name {
				continue
			}
			if lives.Get().Trait(what) != nil {
				if !lives.Mark(e, what) {
					return "", fmt.Errorf("%s already has %s", name, what)
				}
				return name + " marked " + what, nil
			}
			wm.exposeOutcome(wm.viewedShip(), e, what, rand.New(rand.NewSource(1)))
			return name + " " + what, nil
		}
		return "", fmt.Errorf("nobody aboard named %q", name)
	case "stasis":
		// "stasis <name|all>" sends a person aboard (or everyone: All to
		// pods) to a free pod, walking; "stasis now <name|all>" puts them
		// in at once (FTL plan, stage 1).
		wm := vmWorld(cur)
		if wm == nil || rest == "" {
			return "", fmt.Errorf("usage: stasis [now] <name|all>")
		}
		now := false
		if r, ok := strings.CutPrefix(rest, "now "); ok {
			now, rest = true, r
		}
		var who []*ecs.Entity
		for _, e := range wm.viewedShip().colonists() {
			if wm.canSleep(e) && (rest == "all" || colonistName(e) == rest) {
				who = append(who, e)
			}
		}
		if wm.viewedShip().state() != nil && rest == "all" {
			for _, e := range wm.viewedShip().level().Entities {
				if wm.canSleep(e) && !e.HasComponent(components.Worker) {
					who = append(who, e)
				}
			}
		}
		if len(who) == 0 {
			return "", fmt.Errorf("nobody aboard named %q", rest)
		}
		n := 0
		for _, e := range who {
			var err error
			if now {
				if pod := wm.podFor(e); pod == nil {
					err = fmt.Errorf("no pod for %s", colonistName(e))
				} else {
					err = wm.PutInPod(e, pod)
				}
			} else {
				err = wm.SendToStasis(e)
			}
			if err != nil && rest != "all" {
				return "", err
			}
			if err == nil {
				n++
			}
		}
		return fmt.Sprintf("stasis %d", n), nil
	case "hour":
		// "hour <h>" moves the campaign clock on to hour h of the day (the
		// next day if h is past): a person's day without waiting for it.
		wm := vmWorld(cur)
		h, err := strconv.Atoi(rest)
		if wm == nil || err != nil || h < 0 || h > 23 {
			return "", fmt.Errorf("usage: hour <0-23> (needs a campaign)")
		}
		c := wm.Campaign
		want := lives.TickOfHour(h) + 1
		if want <= c.StarTick {
			c.StarDate++
		}
		c.StarTick = want
		return fmt.Sprintf("day %d hour %d", c.StarDate, lives.HourOf(c.StarTick)), nil
	case "station":
		// "station <blueprint>" opens the crafting modal of the first such
		// station on the level on screen, as a click on it does, for a
		// station a person may be standing on (a click on the tile opens
		// the person: with a day of 18,000 ticks the crew are up and about
		// through a script's hours).
		s, ok := cur.(*MainState)
		if !ok || s.level == nil {
			return "", fmt.Errorf("usage: station <blueprint> (on a level)")
		}
		for _, list := range [][]*ecs.Entity{s.level.StaticEntities, s.level.Entities} {
			for _, e := range list {
				if e != nil && e.Blueprint == rest && e.HasComponent(components.CraftingStation) {
					if err := s.HandleEvent(gui.StationClickedEvent{Station: e}); err != nil {
						return "", err
					}
					return "opened " + rest, nil
				}
			}
		}
		return "", fmt.Errorf("no %s on this level", rest)
	case "dayend":
		// "dayend" puts the campaign clock at the last tick of today, so the
		// day turns on the next tick: what waits for a new day (a fleet's
		// lift-off, a rival's daily step, a launch) without stepping the
		// 18,000 ticks of it (day_length_plan.md).
		wm := vmWorld(cur)
		if wm == nil {
			return "", fmt.Errorf("dayend needs a campaign")
		}
		wm.Campaign.StarTick = lives.TicksPerDay - 1
		return fmt.Sprintf("day %d ends next tick", wm.Campaign.StarDate), nil
	case "speed":
		// "speed <1-4>" is the speed key: the world's ticks a frame
		// (speed.go), for a script that cannot press a key on the screen
		// it is on.
		wm := vmWorld(cur)
		n, err := strconv.Atoi(rest)
		if wm == nil || err != nil || speedKeyFactor(n) == 0 {
			return "", fmt.Errorf("usage: speed <1-%d> (needs a campaign)", len(speedFactors))
		}
		wm.speed = speedKeyFactor(n)
		return fmt.Sprintf("x%d", wm.speed), nil
	case "tie":
		// "tie <name> <name> <events>" runs that many talks between two
		// people on the level on screen (close friends at about 30).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) != 3 {
			return "", fmt.Errorf("usage: tie <name> <name> <talks>")
		}
		a, b := vmFind(s.level, "name:"+f[0]), vmFind(s.level, "name:"+f[1])
		n, err := strconv.Atoi(f[2])
		if a == nil || b == nil || err != nil || components.LifeOf(a) == nil || components.LifeOf(b) == nil {
			return "", fmt.Errorf("no such pair of people, or a bad count")
		}
		ev := lives.TieTalk
		if n < 0 { // sour talks
			ev, n = lives.TieSourTalk, -n
		}
		for i := 0; i < n; i++ {
			workerai.TieEvent(a, components.LifeOf(a), b, components.LifeOf(b), ev)
		}
		return fmt.Sprintf("%s of %s: %d", f[0], f[1], lives.TieOf(components.LifeOf(a), components.EnsureStableID(b)).Opinion), nil
	case "pair":
		// "pair <name> <name>": two adults become close friends and
		// partners at once (stage 4, without waiting pair_days).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) != 2 || lives.Now == nil {
			return "", fmt.Errorf("usage: pair <name> <name>")
		}
		a, b := vmFind(s.level, "name:"+f[0]), vmFind(s.level, "name:"+f[1])
		if a == nil || b == nil || components.LifeOf(a) == nil || components.LifeOf(b) == nil {
			return "", fmt.Errorf("no such pair of people")
		}
		for i := 0; i < 80; i++ {
			workerai.TieEvent(a, components.LifeOf(a), b, components.LifeOf(b), lives.TieTalk)
		}
		lives.TieOf(components.LifeOf(a), components.EnsureStableID(b)).CloseSince = 1
		lives.TieOf(components.LifeOf(b), components.EnsureStableID(a)).CloseSince = 1
		s.familyDay = 0
		s.pairUp(lives.Now() + lives.Get().Family.PairDays*lives.TicksPerDay)
		return fmt.Sprintf("partners: %v", lives.Partner(components.LifeOf(a)) != ""), nil
	case "birth":
		// "birth <name>": a person and their partner have a child now, by a
		// free crib (the roll and the fed-and-housed test set aside).
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || lives.Now == nil {
			return "", fmt.Errorf("usage: birth <name>")
		}
		a := vmFind(s.level, "name:"+rest)
		if a == nil || components.LifeOf(a) == nil {
			return "", fmt.Errorf("no such person")
		}
		b := s.personByID(lives.Partner(components.LifeOf(a)))
		crib := s.freeCrib()
		if b == nil || crib == nil {
			return "", fmt.Errorf("no partner aboard, or no free crib")
		}
		s.bear(a, components.LifeOf(a), b, components.LifeOf(b), crib, personSettlement(a), lives.Now())
		return "born", nil
	case "age":
		// "age <name> <days>": a child is that many days older now, and grows
		// into their stage.
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) != 2 || lives.Now == nil {
			return "", fmt.Errorf("usage: age <name> <days>")
		}
		e := vmFind(s.level, "name:"+f[0])
		n, err := strconv.Atoi(f[1])
		if e == nil || err != nil || components.LifeOf(e) == nil || components.LifeOf(e).Born == 0 {
			return "", fmt.Errorf("no such child, or a bad count")
		}
		l := components.LifeOf(e)
		l.Born -= n * lives.TicksPerDay
		s.growUp(lives.Now())
		return fmt.Sprintf("%s: %s, %d days", f[0], lives.StageOf(l, lives.Now()), lives.DaysOld(l, lives.Now())), nil
	case "argue":
		// "argue <name> <name>" has two people on the level on screen argue
		// now (a brawl if their ties and moods make it one).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) != 2 || lives.Now == nil {
			return "", fmt.Errorf("usage: argue <name> <name>")
		}
		a, b := vmFind(s.level, "name:"+f[0]), vmFind(s.level, "name:"+f[1])
		if a == nil || b == nil || components.LifeOf(a) == nil || components.LifeOf(b) == nil {
			return "", fmt.Errorf("no such pair of people")
		}
		workerai.Argue(s.level, a, components.LifeOf(a), b, components.LifeOf(b), lives.Now())
		return fmt.Sprintf("%s of %s: %d", f[0], f[1], lives.TieOf(components.LifeOf(a), components.EnsureStableID(b)).Opinion), nil
	case "mood":
		// "mood <name> <value>" gives a person a reason of that value for a
		// day (a low mood to see friction without waiting for one).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) != 2 || lives.Now == nil {
			return "", fmt.Errorf("usage: mood <name> <value>")
		}
		e := vmFind(s.level, "name:"+f[0])
		v, err := strconv.Atoi(f[1])
		if e == nil || err != nil || components.LifeOf(e) == nil {
			return "", fmt.Errorf("no such person, or a bad value")
		}
		l := components.LifeOf(e)
		lives.AddMoodLabelled(l, "debug", "A hard day", v, lives.TicksPerDay, lives.Now())
		return fmt.Sprintf("%s mood %d", f[0], l.Mood), nil
	case "sick":
		// "sick <name> <kind> <severity>" makes a person sick now, with its
		// news; "sick <name> day" brings their wounds and sicknesses to the
		// last turn of their day, so its rolls come next (wounds stage 3).
		// "sick <name> show" has what they have caught show on their next turn;
		// "sick chance <air> <near>" sets the chance a day of catching it from a
		// sick world's air, and from someone near, for the rest of the run.
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if len(f) == 3 && f[0] == "chance" {
			air, err1 := strconv.ParseFloat(f[1], 64)
			near, err2 := strconv.ParseFloat(f[2], 64)
			if err1 != nil || err2 != nil {
				return "", fmt.Errorf("usage: sick chance <air> <near>")
			}
			d := *sickness.Get()
			d.AirChance, d.Near.Chance = min(air, 0.999999), near
			sickness.Set(&d)
			return rest, nil
		}
		if len(f) == 2 && f[0] == "raw" {
			// "sick raw <chance>": every raw food that can sicken does so by
			// this chance, for the rest of the run (piece 5).
			p, err := strconv.ParseFloat(f[1], 64)
			if err != nil {
				return "", fmt.Errorf("usage: sick raw <chance>")
			}
			d := *sickness.Get()
			d.Raw = map[string]sickness.Source{}
			for id, r := range sickness.Get().Raw {
				d.Raw[id] = sickness.Source{Kind: r.Kind, Chance: p}
			}
			sickness.Set(&d)
			return rest, nil
		}
		if !ok || s.level == nil || len(f) != 3 && !(len(f) == 2 && (f[1] == "day" || f[1] == "show")) {
			return "", fmt.Errorf("usage: sick <name> <kind> <minor|serious|grave> | sick <name> day|show | sick chance <air> <near>")
		}
		e := vmFind(s.level, "name:"+f[0])
		if e == nil || !sickness.Catches(e) {
			return "", fmt.Errorf("no such person %q, or one who does not fall sick", f[0])
		}
		if len(f) == 2 && f[1] == "show" {
			sc := components.SicknessOf(e)
			if sc == nil || len(sc.Caught) == 0 {
				return "", fmt.Errorf("%s has caught nothing that does not show", f[0])
			}
			for i := range sc.Caught {
				sc.Caught[i].Left = 1
			}
			return fmt.Sprintf("%s: %+v", f[0], sc.Caught), nil
		}
		if len(f) == 2 {
			last := wounds.Get().TurnsPerDay - 1
			if wc := components.WoundsOf(e); wc != nil {
				for i := range wc.List {
					wc.List[i].Age, wc.List[i].TreatedUntil = last, 0
				}
			}
			if sc := components.SicknessOf(e); sc != nil {
				for i := range sc.List {
					sc.List[i].Age, sc.List[i].TreatedUntil = last, 0
				}
			}
			return f[0] + ": the day's last turn", nil
		}
		if sv, _ := sickness.Get().Severity(f[2]); sv == nil || sickness.Get().Kind(f[1]) == nil {
			return "", fmt.Errorf("unknown kind or severity")
		}
		day := 0
		if lives.Now != nil {
			day = lives.Now() / lives.TicksPerDay
		}
		c, _ := sickness.Give(sickness.Of(e), f[1], f[2], "a debug dose", day)
		if workerai.OnSickness != nil {
			workerai.OnSickness(e, workerai.SicknessNews{Began: []components.Sick{c}})
		}
		return strings.Join(sickLines(e), "; "), nil
	case "infect", "mark":
		// Wounds stage 2. "infect <name>" turns a person's worst serious or
		// grave wound infected now, as an untreated day's roll would (with
		// its news). "mark <name> <limp|weak_arm|scar|weak_lungs>" gives the
		// lasting mark their first wound (else a debug cut) would leave as it
		// heals: the trait, the news, the Past line and the Legends.
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) != 1 && verb == "infect" || len(f) != 2 && verb == "mark" {
			return "", fmt.Errorf("usage: infect <name> | mark <name> <mark> (on a level)")
		}
		e := vmFind(s.level, "name:"+f[0])
		if e == nil {
			return "", fmt.Errorf("no such person %q", f[0])
		}
		wc := components.WoundsOf(e)
		if verb == "infect" {
			best, bestRank := -1, 0
			if wc != nil {
				for i := range wc.List {
					if _, r := wounds.Get().Severity(wc.List[i].Severity); r >= 1 && r > bestRank {
						best, bestRank = i, r
					}
				}
			}
			if best < 0 {
				return "", fmt.Errorf("%s has no serious or grave wound", f[0])
			}
			w := &wc.List[best]
			w.Infected, w.WasInfected, w.Cure = true, true, 0
			if workerai.OnWoundChange != nil {
				workerai.OnWoundChange(e, wounds.StepResult{Infected: []components.Wound{*w}})
			}
			return fmt.Sprintf("%s: %s", f[0], wounds.Line(*w)), nil
		}
		if s.campaign == nil || lives.Get().Trait(f[1]) == nil || lives.Get().Trait(f[1]).Group != lives.GroupWound {
			return "", fmt.Errorf("unknown mark %q (or no campaign)", f[1])
		}
		w := components.Wound{Kind: "cut", Severity: wounds.Minor(), Cause: "a debug blow"}
		if wc != nil && len(wc.List) > 0 {
			w = wc.List[0]
		}
		if !lives.Mark(e, f[1]) {
			return "", fmt.Errorf("%s has that mark already", f[0])
		}
		noteMark(s.campaign, e, wounds.Marked{ID: f[1], Wound: w})
		return fmt.Sprintf("%s marked: %s", f[0], f[1]), nil
	case "wound":
		// "wound <name> <kind> <severity>" gives a person on the level on
		// screen a wound now, as a hit would (wounds stage 1).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) != 3 {
			return "", fmt.Errorf("usage: wound <name> <cut|break|burn> <minor|serious|grave>")
		}
		e := vmFind(s.level, "name:"+f[0])
		if e == nil {
			return "", fmt.Errorf("no such person %q", f[0])
		}
		d := wounds.Get()
		if sv, _ := d.Severity(f[2]); d.Kind(f[1]) == nil || sv == nil {
			return "", fmt.Errorf("unknown kind or severity")
		}
		day := 0
		if lives.Now != nil {
			day = lives.Now() / lives.TicksPerDay
		}
		if wounds.Inflict(e, f[1], f[2], "a debug blow", day) == nil {
			return "", fmt.Errorf("%s takes no wounds", f[0])
		}
		return fmt.Sprintf("%s: %s", f[0], strings.Join(wounds.Lines(components.WoundsOf(e)), "; ")), nil
	case "kill":
		// "kill <spec>" kills the first living entity on the level on
		// screen matching spec (as focus finds it: a blueprint, person,
		// ...): a death without a fight (colonist lives: the grave and the
		// Legends line).
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || rest == "" {
			return "", fmt.Errorf("usage: kill <spec> (needs a level on screen)")
		}
		e := vmFind(s.level, rest)
		pc, found := entityPos(e)
		if !found {
			return "", fmt.Errorf("nothing matches %q", rest)
		}
		if e.HasComponent(rlcomponents.Health) {
			e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health = 0
		}
		e.AddComponent(&rlcomponents.DeadComponent{})
		return fmt.Sprintf("%s %s %d,%d,%d", e.Blueprint, colonistName(e), pc.GetX(), pc.GetY(), pc.GetZ()), nil
	case "look":
		// "look <normal|dark|derelict|corrupt> [blueprint]" gives every ship
		// station on the level on screen (or every one of that blueprint)
		// that look (ship stations stage 1): derelict and corrupt ships do
		// not appear in play yet.
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) < 1 || len(f) > 2 || !slices.Contains(stationLooks, f[0]) {
			return "", fmt.Errorf("usage: look <normal|dark|derelict|corrupt> [blueprint] (on a level)")
		}
		n := 0
		for _, list := range [][]*ecs.Entity{s.level.StaticEntities, s.level.Entities} {
			for _, e := range list {
				if e != nil && (len(f) == 1 || e.Blueprint == f[1]) && setStationLook(e, f[0]) {
					n++
				}
			}
		}
		return fmt.Sprintf("%d stations %s", n, f[0]), nil
	case "derelict":
		// "derelict ship <make> <decay> <corruption> [class] [docked]",
		// "derelict station <shell> <decay> <corruption>" and "derelict
		// growths" build a wreck (crashed_ship), a station module
		// (station_lab, 13x9), the eight growths in a row ("derelict
		// pool": the photosynthesis pool clean, derelict and corrupt) at the camera's
		// centre, on cleared ground, in that look, its growths laid
		// (derelicts_corruption_plan.md, stage 1), and centre on it. A
		// wreck's decay (stage 2) is laid with it; "woken" wakes its
		// defences as on a site that is not quiet. "derelict force
		// <0-3|off>" forces the decay of every place built after it (a
		// station a script then travels to).
		f := strings.Fields(rest)
		if len(f) == 2 && f[0] == "grid" {
			// "derelict grid <on|off|rolled>": a clean station built after it
			// has its grid live, dead, or as rolled.
			switch f[1] {
			case "on", "off":
				on := f[1] == "on"
				derelict.ForceGrid = func(bool) bool { return on }
			default:
				derelict.ForceGrid = nil
			}
			return "grid " + f[1], nil
		}
		if len(f) == 2 && f[0] == "force" {
			if f[1] == "off" {
				derelict.Force = nil
				return "decay as rolled", nil
			}
			d, err := strconv.Atoi(f[1])
			if err != nil || d < derelict.Clean || d > derelict.Derelict {
				return "", fmt.Errorf("usage: derelict force <0-3|off>")
			}
			derelict.Force = func(l derelict.Look) derelict.Look {
				l.Decay = d
				return l
			}
			return fmt.Sprintf("decay forced to %d", d), nil
		}
		woken, doors := false, false
		for n := len(f); n > 0 && (f[n-1] == "woken" || f[n-1] == "doors"); n = len(f) {
			woken = woken || f[n-1] == "woken"
			doors = doors || f[n-1] == "doors"
			f = f[:n-1]
		}
		if doors {
			// This wreck has doors in its keel doorways (as some do).
			r := derelict.Rules()
			saved := r.WreckDoors
			r.WreckDoors = 100
			defer func() { r.WreckDoors = saved }()
		}
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || len(f) < 1 {
			return "", fmt.Errorf("usage: derelict ship|station <make> <decay> <corruption> [class] [docked] | derelict growths (on a level)")
		}
		// Every build goes on the spot the first was built on, so the frames
		// line up (centring the camera moves its centre by a tile).
		if vmDerelictAnchor[2] != s.level {
			x, y := s.camera.X+s.camera.ViewW()/2, s.camera.Y+s.camera.ViewH()/2
			ground := ""
			if t := s.level.GetTilePtr(x, y, s.level.GetSurfaceZ(x, y)); t != nil && !t.Floor.IsEmpty() {
				ground = world.TileIndexToName[t.Floor.Type]
			}
			vmDerelictAnchor = [3]any{x, y, s.level}
			vmDerelictGround = ground
		}
		cx, cy := vmDerelictAnchor[0].(int), vmDerelictAnchor[1].(int)
		// Bare ground under the last build: nothing left of the one before.
		{
			z := s.level.GetSurfaceZ(cx, cy)
			generation.ClearFootprint(s.level, cx-20, cy-12, 41, 25)
			for y := cy - 12; y < cy+13; y++ {
				for x := cx - 20; x < cx+21; x++ {
					if s.level.InBounds(x, y, z) && vmDerelictGround != "" {
						s.level.SetFloor(x, y, z, vmDerelictGround, world.TileVariantAt(vmDerelictGround, x, y, z))
						s.level.ClearMiddle(x, y, z)
					}
				}
			}
		}
		if f[0] == "pool" {
			// Three pads of research station floor, each with a
			// photosynthesis pool, dressed clean, derelict and consuming.
			z := s.level.GetSurfaceZ(cx, cy)
			for i, look := range []derelict.Look{
				{Kind: derelict.Station, Make: "research"},
				{Kind: derelict.Station, Make: "research", Decay: derelict.Derelict},
				{Kind: derelict.Station, Make: "research", Corruption: derelict.Consuming},
			} {
				x0 := cx - 7 + i*5
				for y := cy - 1; y <= cy+1; y++ {
					for x := x0; x < x0+3; x++ {
						s.level.SetFloor(x, y, z, derelict.HullFloor, world.TileVariantAt(derelict.HullFloor, x, y, z))
					}
				}
				if e, err := factory.Create("photosynthesis_pool", x0+1, cy, z); err == nil {
					s.level.AddEntity(e)
				}
				derelict.Dress(s.level, look, x0, cy-1, 3, 3, []int{z}, int64(i))
			}
			s.level.Pending = nil // the pool's frame, not the growths'
			s.camera.CenterOn(cx, cy, z)
			vmDerelictLast = "pool"
			return "pools clean, derelict, corrupt", nil
		}
		if f[0] == "growths" {
			gs := derelict.Get().Growths()
			x0, z := cx-len(gs), s.level.GetSurfaceZ(cx, cy)
			for i, g := range gs {
				if e, err := factory.Create(g, x0+2*i, cy, z); err == nil {
					s.level.AddEntity(e)
				}
			}
			s.camera.CenterOn(cx, cy, z)
			vmDerelictLast = "growths"
			return fmt.Sprintf("%d growths", len(gs)), nil
		}
		if len(f) < 4 {
			return "", fmt.Errorf("usage: derelict ship|station <make> <decay> <corruption> [class] [docked]")
		}
		decay, err1 := strconv.Atoi(f[2])
		corr, err2 := strconv.Atoi(f[3])
		if err1 != nil || err2 != nil {
			return "", fmt.Errorf("decay and corruption are numbers")
		}
		params := map[string]any{"make": f[1], "decay": float64(decay), "corruption": float64(corr), "crew": "dead", "occupants": "none", "damage": 0.0}
		script, w, h := "crashed_ship", 29, 15
		if f[0] == "station" {
			script, w, h = "station_lab", 13, 9
		} else {
			params["class"] = "freighter"
			if len(f) > 4 {
				params["class"] = f[4]
			}
			if params["class"] == "warship" {
				w, h = 35, 19
			}
			if len(f) > 5 && f[5] == "docked" {
				params["frame"] = "station" // a docked hull: no furrow, its hangar's doors
			}
		}
		x, y := cx-w/2, cy-h/2
		z := s.level.GetSurfaceZ(cx, cy)
		params["z"] = float64(z)
		generation.ClearFootprint(s.level, x, y, w, h)
		if err := sitescript.RunStructure(s.level, script, x, y, w, h, params, 1); err != nil {
			return "", err
		}
		look := derelict.Override(derelict.Look{Kind: derelict.Ship}, params)
		if f[0] == "station" {
			look = derelict.Override(derelict.Look{Kind: derelict.Station}, params)
			derelict.Dress(s.level, look, x, y, w, h, []int{z}, 1)
		}
		if woken {
			for i := range s.level.PendingPlaces {
				s.level.PendingPlaces[i].Quiet = false
			}
			tier, had := s.level.Flags["tier"]
			s.level.Flags["tier"] = "threat"
			defer func() {
				if had {
					s.level.Flags["tier"] = tier
				} else {
					delete(s.level.Flags, "tier")
				}
			}()
		}
		n := derelict.LayPending(s.level)
		s.camera.CenterOn(cx, cy, z)
		vmDerelictLast = look.String()
		return fmt.Sprintf("%s at %d,%d,%d, %d growths", look, x, y, z, n), nil
	case "focus":
		// "focus <spec>" centres the camera on the first living entity on
		// the level matching spec (a blueprint, kin:<unit type>, datapad,
		// storage or structure), for a click on target "focused".
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || rest == "" {
			return "", fmt.Errorf("usage: focus <blueprint|kin:<type>|datapad|storage|structure|breach|suit> (needs a level on screen)")
		}
		if rest == "hit" {
			// "focus hit": where the last hit landed on the ship in view (ship
			// combat, stage 1).
			at := s.wm.viewedShip().record().HitAt
			if len(at) == 0 {
				return "", fmt.Errorf("no hit on the ship in view")
			}
			vmFocused = nil
			h := at[len(at)-1]
			s.camera.CenterOn(h[0], h[1], h[2])
			return fmt.Sprintf("hit %d,%d,%d", h[0], h[1], h[2]), nil
		}
		if rest == "breach" {
			// "focus breach": the first hull breach on the camera's deck
			// (ship combat, stage 1: a hole the guns made).
			for y := 0; y < s.level.GetHeight(); y++ {
				for x := 0; x < s.level.GetWidth(); x++ {
					if workerai.IsBreach(s.level, x, y, s.camera.Z) {
						vmFocused = nil
						s.camera.CenterOn(x, y, s.camera.Z)
						return fmt.Sprintf("breach %d,%d,%d", x, y, s.camera.Z), nil
					}
				}
			}
			return "", fmt.Errorf("no breach on this deck")
		}
		var e *ecs.Entity
		if rest == "suit" {
			// "focus suit": somebody in a space suit (a holed warship's crew;
			// ship combat, stage 1, piece 3b).
			for _, o := range s.level.Entities {
				if components.WornSuit(o) != nil && !o.HasComponent(rlcomponents.Dead) {
					e = o
					break
				}
			}
		} else if bp, ok := strings.CutPrefix(rest, "near:"); ok {
			// "focus near:<blueprint>": the one nearest the view's centre
			// (a wreck's locker, not a ruin's; take apart stage 2).
			cx, cy := s.camera.X+s.camera.ViewW()/2, s.camera.Y+s.camera.ViewH()/2
			best := -1
			for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
				for _, o := range list {
					if o == nil || o.Blueprint != bp {
						continue
					}
					if x, y, z, ok := entityXYZ(o); ok && z == s.camera.Z {
						if d := abs(x-cx) + abs(y-cy); best < 0 || d < best {
							e, best = o, d
						}
					}
				}
			}
		} else {
			e = vmFind(s.level, rest)
		}
		pc, found := entityPos(e)
		if !found {
			return "", fmt.Errorf("nothing matches %q", rest)
		}
		vmFocused = e
		s.camera.CenterOn(pc.GetX(), pc.GetY(), pc.GetZ())
		return fmt.Sprintf("%s %d,%d,%d", e.Blueprint, pc.GetX(), pc.GetY(), pc.GetZ()), nil
	case "days":
		// "days <n>" moves the star date on n days and steps the factions
		// through them, as a jump would: a hive grows before the player
		// arrives.
		wm := vmWorld(cur)
		n, err := strconv.Atoi(rest)
		if wm == nil || err != nil || n < 0 {
			return "", fmt.Errorf("usage: days <n> (needs a campaign)")
		}
		wm.Campaign.AdvanceDays(n)
		wm.Campaign.StepFactions(wm.IsLoaded)
		return fmt.Sprintf("day %d", wm.Campaign.Day()), nil
	case "bounce":
		// "bounce": flips every body's animation frame on the site on screen
		// (a script showing the second frame of every sprite at once).
		s, ok := cur.(*MainState)
		if !ok || s.level == nil {
			return "", fmt.Errorf("usage: bounce (needs a site)")
		}
		n := 0
		for _, e := range s.level.Entities {
			if e != nil && e.HasComponent(components.Appearance) {
				if ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent); ac.Bounces {
					ac.Bounce = !ac.Bounce
					n++
				}
			}
		}
		return fmt.Sprintf("%d flipped", n), nil
	case "unit":
		// "unit <type> <material> <dx> <dy> [tech]": print a unit of the
		// player's doctrine at the free tile nearest the settlement's centre
		// plus (dx, dy), of that material, the settlement first learning
		// tech when given (autonz_materials_plan.md: a script
		// lining the variants up).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || s.MainSettlement == nil || len(f) < 4 || len(f) > 5 {
			return "", fmt.Errorf("usage: unit <type> <material> <dx> <dy> [tech] (needs a race run's site)")
		}
		dx, e1 := strconv.Atoi(f[2])
		dy, e2 := strconv.Atoi(f[3])
		wm := vmWorld(cur)
		if wm == nil {
			return "", fmt.Errorf("unit: needs a campaign")
		}
		d := campaign.PlayerDoctrine(wm.Campaign)
		pr := s.playerPresenceHere()
		if e1 != nil || e2 != nil || d == nil || d.Types[f[0]] == nil || pr == nil {
			return "", fmt.Errorf("unit: unknown type, bad offset, or no presence here")
		}
		st := s.MainSettlement
		if len(f) == 5 {
			st.UnlockTech(f[4])
		}
		x, y, z := freeLandingTile(s.level, st.CenterX+dx, st.CenterY+dy, st.CenterZ)
		bp := d.Types[f[0]].Blueprint
		if m := d.Morphs[d.Types[f[0]].Morph]; bp == "" && m != nil && m.Blueprint != "" {
			bp = m.Blueprint + "_crew" // a hive type: its morph's crew body
		}
		e, err := spawnFactionWorker(s.level, bp, st.Name, campaign.PlayerFaction, x, y, z)
		if err != nil {
			return "", err
		}
		factory.ApplyType(e, f[0], pr.ID)
		factory.ApplyMaterial(e, f[1])
		k := components.KinOf(e)
		return fmt.Sprintf("%s %s %s at %d,%d", f[0], k.Material, k.Tier, x, y), nil
	case "pen":
		// "pen <w> <h> <dx> <dy>": a pen beside the player settlement's
		// first person on the level (as placeby): a ring of pen fence round
		// w x h ground whose corner is (dx, dy) from them, a pen gate in the
		// ring's top, a trough in the middle, focused. "pen fill": every
		// trough filled to its fill days; "pen breed": every pen's pairs a
		// tick from a young one; "pen grow": every young one grown up;
		// "pen straw": every pen's ground laid with the straw floor
		// (farming stage 3).
		s, ok := cur.(*MainState)
		if !ok || s.level == nil {
			return "", fmt.Errorf("usage: pen <w> <h> <dx> <dy> | pen fill|breed|grow|straw (needs a level)")
		}
		return vmPenCmd(s, rest)
	case "biome":
		// "biome <id> <r>": the columns within r of the player
		// settlement's first person on the level become biome id (their
		// climate and wild spawns; the ground is not repainted): a script
		// showing a second world's crops and animals on one site (farming
		// stage 4).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || s.MainSettlement == nil || len(f) != 2 {
			return "", fmt.Errorf("usage: biome <id> <r> (needs a level with a settlement)")
		}
		r, err := strconv.Atoi(f[1])
		if err != nil || r < 0 {
			return "", fmt.Errorf("usage: biome <id> <r>")
		}
		var at *rlcomponents.PositionComponent
		for _, e := range s.level.Entities {
			if components.IsColonyWorker(e, s.MainSettlement.Name) && components.LifeOf(e) != nil {
				at = e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
				break
			}
		}
		if at == nil {
			return "", fmt.Errorf("biome: nobody of the settlement here")
		}
		if s.level.BiomeMap == nil {
			s.level.AllocTerrain()
		}
		for y := at.GetY() - r; y <= at.GetY()+r; y++ {
			for x := at.GetX() - r; x <= at.GetX()+r; x++ {
				s.level.SetBiome(x, y, f[0])
			}
		}
		forgetPens(s.level)
		return fmt.Sprintf("%s within %d of %d,%d", f[0], r, at.GetX(), at.GetY()), nil
	case "vat":
		// "vat ripe|empty|tend|untend": every vat on the level on screen
		// ripens, is emptied, is tended for a day, or loses its tending
		// (farming, stage 1).
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || lives.Now == nil {
			return "", fmt.Errorf("usage: vat ripe|empty|tend|untend (needs a level and a campaign)")
		}
		now := lives.Now()
		vats := workerai.Vats(s.level)
		for _, e := range vats {
			v := components.VatOf(e)
			lives.VatGrow(v, now)
			switch rest {
			case "ripe":
				v.Grown = lives.GrowTicksOf(v) // a plot not sown stays as it is
			case "empty":
				v.Grown = 0
			case "tend":
				lives.TendVat(v, now)
			case "untend":
				v.TendedUntil = now
			default:
				return "", fmt.Errorf("usage: vat ripe|empty|tend|untend")
			}
			setVatLook(e)
		}
		return fmt.Sprintf("%d vats %s", len(vats), rest), nil
	case "setjob":
		// "setjob <name> <job>": the player's choice of job for a person on
		// the level on screen ("auto" gives it back).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) != 2 {
			return "", fmt.Errorf("usage: setjob <name> <job|auto>")
		}
		job := f[1]
		if job == "auto" {
			job = ""
		}
		n := 0
		for _, e := range s.level.Entities {
			l := components.LifeOf(e)
			if l == nil {
				continue
			}
			// "@<job>": everyone holding that job; "@all": everyone.
			if colonistName(e) == f[0] || f[0] == "@all" || strings.HasPrefix(f[0], "@") && l.Job == f[0][1:] {
				workerai.SetJob(e, job)
				n++
			}
		}
		if n == 0 {
			return "", fmt.Errorf("no person %q here", f[0])
		}
		return fmt.Sprintf("%d set to %s", n, f[1]), nil
	case "radiation":
		return vmRadiationDebug(cur, rest)
	case "strip":
		// "strip <blueprint> [bags]": every unit of it gone from the stores
		// on the level on screen (the farming script's cook, with no fruit
		// aboard, stocks algae mash); with bags, from everyone's bag too (the
		// materials script: a harvester's algae, eaten before fruit).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || len(f) == 0 || len(f) > 2 || (len(f) == 2 && f[1] != "bags") {
			return "", fmt.Errorf("usage: strip <blueprint> [bags] (needs a level on screen)")
		}
		rest = f[0]
		n := 0
		for _, e := range s.level.Entities {
			if e.HasComponent(components.Storage) {
				sc := e.GetComponent(components.Storage).(*components.StorageComponent)
				c := sc.OwnCount(rest)
				sc.OwnDeduct(rest, c)
				n += c
			} else if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok && len(f) == 2 {
				for inv.RemoveItemByName(rest) {
					n++
				}
			}
		}
		return fmt.Sprintf("%d %s gone", n, rest), nil
	case "stock":
		// "stock <blueprint> <n>": n of it put into the player settlement's
		// stores on the level on screen, the first that takes it
		// (materials stage 2: fibre, resin and hide for the loom, press and
		// tannery without waiting on a forage or a hunt).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || s.MainSettlement == nil || len(f) != 2 {
			return "", fmt.Errorf("usage: stock <blueprint> <n> (needs a level with a settlement)")
		}
		n, err := strconv.Atoi(f[1])
		if err != nil || n <= 0 || !factory.BlueprintExists(f[0]) {
			return "", fmt.Errorf("usage: stock <blueprint> <n>")
		}
		got := 0
		for _, e := range s.level.Entities {
			if got >= n || e == nil || !e.HasComponent(components.Storage) {
				continue
			}
			if sc := e.GetComponent(components.Storage).(*components.StorageComponent); sc.OwnedBy == s.MainSettlement.Name {
				got += addToStorage(sc, f[0], n-got)
			}
		}
		return fmt.Sprintf("%d %s stocked", got, f[0]), nil
	case "hungry":
		// "hungry": every food item on the level on screen gone (stores and
		// bags) and every person nearly starving, so they eat raw food
		// (materials stage 1: fruit before algae).
		// "hungry soft" leaves the food and makes everyone only hungry, just
		// over their threshold, so they fetch a meal and carry it to a table
		// (ship stations stage 1: a meal in the mess).
		s, ok := cur.(*MainState)
		if !ok || s.level == nil {
			return "", fmt.Errorf("usage: hungry [soft] (needs a level on screen)")
		}
		if rest == "soft" {
			n := 0
			for _, e := range s.level.Entities {
				if components.LifeOf(e) != nil && e.HasComponent(components.Needs) {
					nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
					nc.Hunger = nc.HungerThreshold + 5
					n++
				}
			}
			return fmt.Sprintf("%d hungry", n), nil
		}
		strip := func(items []*ecs.Entity) []*ecs.Entity {
			var keep []*ecs.Entity
			for _, it := range items {
				if !it.HasComponent(rlcomponents.Food) {
					keep = append(keep, it)
				}
			}
			return keep
		}
		n := 0
		for _, e := range s.level.Entities {
			if e.HasComponent(components.Storage) {
				sc := e.GetComponent(components.Storage).(*components.StorageComponent)
				sc.Items = strip(sc.Items)
			}
			if e.HasComponent(rlcomponents.Inventory) {
				inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
				inv.Bag = strip(inv.Bag)
			}
			if components.LifeOf(e) != nil && e.HasComponent(components.Needs) {
				nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
				nc.Hunger = nc.MaxHunger - 5
				n++
			}
		}
		return fmt.Sprintf("%d hungry", n), nil
	case "hunger":
		// "hunger <name> <n>": a person's hunger set to n and the food in
		// their bag gone (wounds stage 3: someone down with an empty bag).
		// "hunger <name> <n> <unfed>" sets their count of hungry turns too
		// (Underfed, piece 5).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if ok && s.level != nil && len(f) == 3 {
			e, unfed := vmFind(s.level, "name:"+f[0]), 0
			if _, err := fmt.Sscan(f[2], &unfed); err != nil || e == nil || !e.HasComponent(components.Needs) {
				return "", fmt.Errorf("usage: hunger <name> <n> <unfed>")
			}
			e.GetComponent(components.Needs).(*components.NeedsComponent).Unfed = unfed
			f = f[:2]
		}
		if !ok || s.level == nil || len(f) != 2 {
			return "", fmt.Errorf("usage: hunger <name> <n> [unfed]")
		}
		n, err := strconv.Atoi(f[1])
		e := vmFind(s.level, "name:"+f[0])
		if err != nil || e == nil || !e.HasComponents(components.Needs, rlcomponents.Inventory) {
			return "", fmt.Errorf("no such person %q, or no number", f[0])
		}
		e.GetComponent(components.Needs).(*components.NeedsComponent).Hunger = n
		inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		inv.Bag = slices.DeleteFunc(inv.Bag, func(it *ecs.Entity) bool { return it.HasComponent(rlcomponents.Food) })
		return fmt.Sprintf("%s: hunger %d, no food in the bag", f[0], n), nil
	case "place":
		// "place <blueprint> <dx> <dy>": put a structure at the player
		// settlement's centre plus (dx, dy), as built (a script showing a
		// race's structure panel without waiting days for it).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || s.MainSettlement == nil || len(f) != 3 {
			return "", fmt.Errorf("usage: place <blueprint> <dx> <dy> (needs a site with a settlement)")
		}
		dx, e1 := strconv.Atoi(f[1])
		dy, e2 := strconv.Atoi(f[2])
		if e1 != nil || e2 != nil {
			return "", fmt.Errorf("usage: place <blueprint> <dx> <dy>")
		}
		st := s.MainSettlement
		e, err := factory.Create(f[0], st.CenterX+dx, st.CenterY+dy, st.CenterZ)
		if err != nil {
			return "", err
		}
		if e.HasComponent(components.Storage) {
			e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = st.Name // as a build gives it
		}
		if v := components.VatOf(e); v != nil {
			v.Owner = st.Name // as a build gives it
		}
		if p := components.PhotoPoolOf(e); p != nil {
			p.Owner = st.Name // as a build gives it
		}
		if construction.GetBuildable(f[0]).IsEntity {
			components.MarkBuilt(e, st.Name) // as a build gives it (take apart: the player's own)
		}
		s.level.AddEntity(e)
		return fmt.Sprintf("%s at %d,%d,%d", f[0], st.CenterX+dx, st.CenterY+dy, st.CenterZ), nil
	case "placeby":
		// "placeby <blueprint> <dx> <dy>": as place, beside the player
		// settlement's first person on the level instead of its centre,
		// and focused, as focus would (focus finds the first match, and a
		// world has its own wild crops: farming stage 2's script).
		s, ok := cur.(*MainState)
		f := strings.Fields(rest)
		if !ok || s.level == nil || s.MainSettlement == nil || len(f) != 3 {
			return "", fmt.Errorf("usage: placeby <blueprint> <dx> <dy> (needs a level with a settlement and a store)")
		}
		dx, e1 := strconv.Atoi(f[1])
		dy, e2 := strconv.Atoi(f[2])
		if e1 != nil || e2 != nil {
			return "", fmt.Errorf("usage: placeby <blueprint> <dx> <dy>")
		}
		var at *rlcomponents.PositionComponent
		for _, e := range s.level.Entities {
			if components.IsColonyWorker(e, s.MainSettlement.Name) && components.LifeOf(e) != nil {
				at = e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
				break
			}
		}
		if at == nil {
			return "", fmt.Errorf("placeby: nobody of the settlement here")
		}
		x, y, z := at.GetX()+dx, at.GetY()+dy, at.GetZ()
		e, err := factory.Create(f[0], x, y, z)
		if err != nil {
			return "", err
		}
		if construction.GetBuildable(f[0]).IsEntity {
			components.MarkBuilt(e, s.MainSettlement.Name) // as a build gives it (take apart: the player's own)
		}
		s.level.AddEntity(e)
		vmFocused = e // focused: a click on "focused" is a click on it
		s.camera.CenterOn(x, y, z)
		return fmt.Sprintf("%s at %d,%d,%d", f[0], x, y, z), nil
	case "presence":
		// "presence <location id> <doctrine> <pop>": put a planet-carried
		// presence of doctrine on a frozen location (a script meeting a
		// rival on a race run's world; phase F). Built when the level is.
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		if wm == nil || len(f) != 3 {
			return "", fmt.Errorf("usage: presence <location id> <doctrine> <pop> (needs a campaign)")
		}
		loc := wm.Campaign.Locations[f[0]]
		pop, err := strconv.Atoi(f[2])
		if loc == nil || err != nil || campaign.LoadFactionData().Doctrine(f[1]) == nil || wm.IsLoaded(f[0]) {
			return "", fmt.Errorf("presence: unknown or loaded location, unknown doctrine, or bad count")
		}
		fd := campaign.LoadFactionData()
		dk := fd.Resolve(f[1])      // "mirror" is the colony's rival view
		key := fd.FactionKeyFor(dk) // and its faction key stays "mirror"
		wm.Campaign.AddFactionRowFor(key, dk)
		setFactionDoctrines(wm.Campaign)
		wm.Campaign.FactionSeq++
		loc.Factions = append(loc.Factions, campaign.FactionPresence{ID: fmt.Sprintf("fp%d", wm.Campaign.FactionSeq),
			Faction: key, Doctrine: dk, Population: pop, Stockpile: map[string]int{"metal": 30, "crystal": 15},
			Seed: wm.Campaign.Seed + int64(wm.Campaign.FactionSeq), LastShotDay: campaign.NeverFired, Known: true})
		return fmt.Sprintf("%s presence of %d on %s", f[1], pop, f[0]), nil
	case "aim":
		// "aim <location id>": aim the player's launcher or signal there at
		// the nearest world in its reach (a race run; phase F: the player's
		// spread fires only where the player aims it).
		wm := vmWorld(cur)
		if wm == nil || rest == "" {
			return "", fmt.Errorf("usage: aim <location id> (needs a campaign)")
		}
		loc := wm.Campaign.Locations[rest]
		if loc == nil || loc.Presence(campaign.PlayerFaction) == nil {
			return "", fmt.Errorf("nothing of the player's on %s", rest)
		}
		if t := aimNearest(wm.Campaign, loc, wm.IsLoaded); t != "" {
			return "aimed at " + t, nil
		}
		return "", fmt.Errorf("no world in reach of %s", rest)
	case "freeze":
		// "freeze <location id>": freeze a loaded planet the viewer is not
		// on, so Tier 1 (debug days) steps it (a race run's world stays
		// loaded while its brood lives there).
		wm := vmWorld(cur)
		if wm == nil || rest == "" {
			return "", fmt.Errorf("usage: freeze <location id> (needs a campaign)")
		}
		ms, loc := wm.loaded[rest], wm.Campaign.Locations[rest]
		if ms == nil || loc == nil || rest == wm.view.world {
			return "", fmt.Errorf("%s is not loaded, or is on screen", rest)
		}
		ms.teardown()
		if err := wm.Freeze(loc, ms); err != nil {
			return "", err
		}
		return "frozen " + rest, nil
	case "hive":
		return vmHive(cur, rest)
	case "stance":
		// "stance <faction> <neutral|hostile>" sets a faction's stance toward
		// the player (a script watching a hive build without its guards on
		// the landing party).
		wm := vmWorld(cur)
		f, st, ok := strings.Cut(rest, " ")
		if wm == nil || !ok || (st != campaign.StanceNeutral && st != campaign.StanceHostile) {
			return "", fmt.Errorf("usage: stance <faction> <neutral|hostile> (needs a campaign)")
		}
		wm.Campaign.SetStance(f, st, wm.Campaign.Locations[wm.viewedShip().orbit()])
		components.SetFactionHostile(f, st == campaign.StanceHostile)
		return f + " " + st, nil
	case "faction":
		// "faction [walk]" frames the camera on the first faction presence
		// of the site on screen (its centre: the nest, the launcher); "walk"
		// also puts the first colonist beside it, so its field of view
		// reveals it.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || s.location() == nil || len(s.location().Factions) == 0 {
			return "", fmt.Errorf("faction needs a site with a presence on screen")
		}
		p := s.location().Factions[0]
		x, y, z, ok := generation.Origin(s.level, factionOriginKey(p.ID))
		if !ok {
			return "", fmt.Errorf("presence %s is not built on this level", p.ID)
		}
		s.camera.CenterOn(x, y, z)
		if rest == "walk" {
			for _, e := range s.level.Entities {
				if !components.IsColonyWorker(e, s.colonyName()) {
					continue
				}
				wx, wy, wz := freeLandingTile(s.level, x, y+8, z)
				if pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent); ok {
					pc.SetPosition(wx, wy, wz)
				}
				break
			}
		}
		return fmt.Sprintf("%s %d,%d,%d", p.ID, x, y, z), nil
	case "tech":
		// "tech <location id> <faction> <tech>": the faction's presence there
		// (or its ship's landed there) knows the tech in its record (phase
		// E3: its next spawns are at that tier; the cheat console's "faction
		// tech" does the same on a live site).
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		if wm == nil || len(f) != 3 {
			return "", fmt.Errorf("usage: tech <location id> <faction> <tech> (needs a campaign)")
		}
		loc := wm.Campaign.Locations[f[0]]
		var p *campaign.FactionPresence
		if loc != nil {
			p = loc.Presence(f[1])
			for _, fl := range wm.Campaign.LandedFleets(loc.ID) { // a ship's (an observer run's expedition: farming stage 4)
				if p == nil && fl.Presence.Faction == f[1] {
					p = &fl.Presence
				}
			}
		}
		if p == nil {
			return "", fmt.Errorf("no %s presence on %s", f[1], f[0])
		}
		if !containsStr(p.KnownTechs, f[2]) {
			p.KnownTechs = append(p.KnownTechs, f[2])
		}
		notePresenceTechs(p.ID, p.KnownTechs)
		return fmt.Sprintf("%s on %s knows %s", f[1], f[0], f[2]), nil
	case "ship":
		// "ship <fleet id> tier <n> | pop <n> | hold <n> | tech <tech> | leave": a
		// faction ship's hull tier, crew, a tech, or its stay ended so it
		// lifts off at the next day (phase E4: a warship to look at without
		// waiting on the hoard). Set before landing to see it materialise.
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		if wm == nil || len(f) < 2 {
			return "", fmt.Errorf("usage: ship <fleet id> tier <n>|pop <n>|hold <n>|tech <tech>|arrive <location>|leave (needs a campaign)")
		}
		fl := wm.Campaign.FleetByID(f[0])
		if fl == nil || fl.Kind != campaign.FleetShip {
			return "", fmt.Errorf("no ship %s", f[0])
		}
		p := &fl.Presence
		switch {
		case f[1] == "leave":
			if d := campaign.LoadFactionData().Doctrine(p.Doctrine); d != nil {
				fl.LandedDay = wm.Campaign.FactionDay - history.StarDate(d.Mobility.StayDays)
			}
			return fmt.Sprintf("%s stay over", fl.ID), nil
		case len(f) == 3 && f[1] == "tier":
			n, err := strconv.Atoi(f[2])
			if err != nil {
				return "", err
			}
			fl.ShipTier = n
			wm.Campaign.RefreshShipMake(fl)
		case len(f) == 3 && f[1] == "pop":
			n, err := strconv.Atoi(f[2])
			if err != nil {
				return "", err
			}
			p.Population, p.Units = n, nil
			if d := campaign.LoadFactionData().Doctrine(p.Doctrine); d != nil && d.HasTypes() {
				d.AddUnits(p, wm.Campaign.Locations[fl.LandedID], n)
			}
		case len(f) == 3 && f[1] == "hold":
			// The hold emptied to n metal (so a trip's digging does not
			// fill it and send the ship home).
			n, err := strconv.Atoi(f[2])
			if err != nil {
				return "", err
			}
			p.Stockpile, p.YieldFrac = nil, nil
			if n > 0 {
				p.Stockpile = map[string]int{"metal": n}
			}
		case len(f) == 3 && f[1] == "arrive":
			// It flies to arrive at a location today: on a loaded level
			// it lands live at the next work step (day length plan: a
			// ship's stays are short now its hold fills in pace, so a
			// script sets the meeting rather than chasing an itinerary).
			loc := wm.Campaign.Locations[f[2]]
			if loc == nil {
				return "", fmt.Errorf("no location %s", f[2])
			}
			fl.LandedID, fl.Returning = "", false
			fl.ToID, fl.ToX, fl.ToY = loc.ID, loc.X, loc.Y
			fl.ArriveDay = wm.Campaign.FactionDay
			p.Stockpile, p.YieldFrac = nil, nil // an empty hold: it stays
			return fmt.Sprintf("%s arrives at %s", fl.ID, loc.ID), nil
		case len(f) == 3 && f[1] == "tech":
			if !containsStr(p.KnownTechs, f[2]) {
				p.KnownTechs = append(p.KnownTechs, f[2])
			}
			notePresenceTechs(p.ID, p.KnownTechs)
		default:
			return "", fmt.Errorf("usage: ship <fleet id> tier <n>|pop <n>|hold <n>|tech <tech>|arrive <location>|leave")
		}
		return fmt.Sprintf("%s tier %d crew %d techs %v", fl.ID, fl.ShipTier, p.Population, p.KnownTechs), nil
	case "autonz":
		// "autonz [dx dy]" frames the camera on the autonz settlement of the
		// site on screen (phase E3), offset by dx, dy tiles.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || s.location() == nil {
			return "", fmt.Errorf("autonz needs a site on screen")
		}
		p := s.location().Presence("autonz")
		if p == nil {
			return "", fmt.Errorf("no autonz presence on this site")
		}
		x, y, z, ok := originOf(s.level, p.ID)
		if !ok {
			return "", fmt.Errorf("presence %s is not built on this level", p.ID)
		}
		var dx, dy int
		fmt.Sscanf(rest, "%d %d", &dx, &dy)
		s.camera.CenterOn(x+dx, y+dy, z)
		return fmt.Sprintf("%s %d,%d,%d", p.ID, x, y, z), nil
	case "rival":
		// "rival [walk]" frames the camera on the first faction settlement
		// on the site on screen (its camp); "walk" also puts the first
		// colonist south of it, so its field of view reveals the camp.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || s.location() == nil {
			return "", fmt.Errorf("rival needs a site on screen")
		}
		ps := rivalPresences(s.campaign, s.location())
		if len(ps) == 0 {
			return "", fmt.Errorf("no faction settlement on this site")
		}
		st := settlement.Settlements[factionSettlementName(ps[0], s.location().ID)]
		if st == nil {
			return "", fmt.Errorf("faction settlement not built on this level")
		}
		x, y, z := st.CenterX, st.CenterY, st.CenterZ
		s.camera.CenterOn(x, y, z)
		if rest == "walk" {
			for _, e := range s.level.Entities {
				if !components.IsColonyWorker(e, s.colonyName()) {
					continue
				}
				wx, wy, wz := freeLandingTile(s.level, x, y+8, z)
				if pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent); ok {
					pc.SetPosition(wx, wy, wz)
				}
				break
			}
		}
		return fmt.Sprintf("%s %d,%d,%d", st.Name, x, y, z), nil
	case "boarding":
		// "boarding [walk]" frames the camera on a boarded ship's hull (the
		// deck level's boarding_ship region); "walk" also puts the first
		// colonist beside it, so its field of view shows the hull and the
		// crew (phase D). "boarding kill" kills the crew aboard and checks
		// the deck at once: the ship is taken (multiple_ships_plan.md,
		// decision 16). "boarding aboard" and "boarding draft" are below.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || s.location() == nil || s.location().Boarding == nil {
			return "", fmt.Errorf("boarding needs a boarded ship's deck on screen")
		}
		if rest == "draft" {
			// "boarding draft" drafts the whole party, as their Work tab
			// does: off shift they would answer no order.
			n := 0
			for _, e := range colonyWorkersOn(s.level, s.colonyName()) {
				setDrafted(e, true)
				n++
			}
			return fmt.Sprintf("boarding: %d drafted", n), nil
		}
		if rest == "aboard" {
			// "boarding aboard" puts the whole party inside the hull, past
			// its airlock (a script about something else).
			at, n := s.level.Regions["boarding_ship"], 0
			if len(at) == 0 {
				return "", fmt.Errorf("no boarding_ship region")
			}
			for _, e := range colonyWorkersOn(s.level, s.colonyName()) {
				x, y, z := freeLandingTile(s.level, at[0][0]-4, at[0][1], at[0][2])
				s.level.PlaceEntity(x, y, z, e)
				n++
			}
			return fmt.Sprintf("boarding: %d aboard", n), nil
		}
		if rest == "kill" {
			wm := vmWorld(cur)
			if wm == nil {
				return "", fmt.Errorf("boarding kill needs a campaign")
			}
			loc := s.location()
			id := loc.Boarding.FleetID
			if f := wm.Campaign.FleetByID(id); f != nil {
				id = f.Presence.ID
			}
			n := 0
			for _, e := range presenceBodies(s.level, id) {
				e.AddComponent(&rlcomponents.DeadComponent{})
				n++
			}
			wm.stepBoardings()
			return fmt.Sprintf("boarding: %d crew killed, taken %v", n, loc.Boarding.Taken), nil
		}
		pts := s.level.Regions["boarding_ship"]
		if len(pts) == 0 {
			return "", fmt.Errorf("no boarding_ship region")
		}
		x, y, z := pts[0][0], pts[0][1], pts[0][2]
		s.camera.CenterOn(x-2, y, z)
		if rest == "walk" {
			for _, e := range s.level.Entities {
				if !components.IsColonyWorker(e, s.colonyName()) {
					continue
				}
				wx, wy, wz := freeLandingTile(s.level, x-6, y, z)
				if pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent); ok {
					pc.SetPosition(wx, wy, wz)
				}
				break
			}
		}
		return fmt.Sprintf("boarding %d,%d,%d", x, y, z), nil
	case "rival_expedition":
		// "rival_expedition <faction> <vessel> <mission> | <faction> reached":
		// the human rival faction
		// (a row of the colony's rival view, made when missing) flies that
		// vessel on that mission, its target where seeding put it (none
		// for a row made here), its ships' make refreshed
		// (expedition_setup_plan.md, stage 4).
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		d := expedition.Get()
		if wm != nil && len(f) == 2 && f[1] == "reached" {
			// "rival_expedition <faction> reached": its rolled mission is
			// done today, so it flies by the table as before missions (a
			// script about its camp, not its journey).
			r := wm.Campaign.RivalExpeditionOf(f[0])
			if r == nil {
				return "", fmt.Errorf("%s has no vessel or mission", f[0])
			}
			r.ReachedDay = int(wm.Campaign.StarDate) + 1
			return fmt.Sprintf("%s: mission reached", f[0]), nil
		}
		if wm == nil || len(f) != 3 || d.Vessel(f[1]) == nil || d.Mission(f[2]) == nil {
			return "", fmt.Errorf("usage: rival_expedition <faction> <vessel> <mission> | <faction> reached (needs a campaign)")
		}
		c := wm.Campaign
		c.AddFactionRowFor(f[0], campaign.RivalColonyDoctrine)
		r := c.FactionOf(f[0]).Expedition
		if r == nil {
			r = &campaign.RivalExpedition{}
			c.FactionOf(f[0]).Expedition = r
		}
		r.Vessel, r.Mission = f[1], f[2]
		for _, fl := range c.FactionShips() {
			if fl.Presence.Faction == f[0] {
				c.RefreshShipMake(fl)
			}
		}
		if e := c.Encounter; e.Pending() && e.Faction == f[0] {
			if fl := c.FleetByID(e.FleetID); fl != nil {
				e.Tier = c.EncounterTier(fl)
			}
		}
		return fmt.Sprintf("%s: %s, %s", f[0], f[1], f[2]), nil
	case "prisoners":
		// Surrender and the brig (getting a ship, stage 2):
		//   "prisoners ship <crew>": a rival colony's ship with crew people
		//   aboard meets the ship in view at its place, the encounter
		//   waiting for an answer (Board); "prisoners ship <crew> grey", a grey
		//   scout instead (a ship finished, ship combat stage 3);
		//   "prisoners surrender|refuse|breakout yes|no|roll" sets that roll;
		//   "prisoners down <n>" puts n of the crew able to fight on the
		//   level on screen down with a grave wound;
		//   "prisoners calm" makes the crew on screen passive (a script's
		//   claim without a fight);
		//   "prisoners leave" sends the player's people aboard the ship on
		//   screen across to another ship of theirs at the place.
		wm := vmWorld(cur)
		s, _ := cur.(*MainState)
		f := strings.Fields(rest)
		if wm == nil || len(f) == 0 {
			return "", fmt.Errorf("usage: prisoners ship <crew> [grey] | surrender|refuse|breakout yes|no|roll | down <n> | calm | leave")
		}
		switch f[0] {
		case "ship":
			n := 2
			if len(f) > 1 {
				n, _ = strconv.Atoi(f[1])
			}
			fl, err := wm.meetColonyShip(max(n, 1), len(f) > 2 && f[2] == "grey")
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%s (%d crew) met at %s", fl.ID, n, wm.Campaign.Encounter.LocationID), nil
		case "surrender", "refuse", "breakout":
			v := ""
			if len(f) > 1 && f[1] != "roll" {
				v = f[1]
			}
			switch f[0] {
			case "surrender":
				wm.forceSurrender = v
			case "refuse":
				wm.forceRefuse = v
			default:
				wm.forceBreakOut = v
			}
			return fmt.Sprintf("%s: %q", f[0], v), nil
		case "down", "calm":
			// down: on the level on screen; calm: every boarded deck and
			// ship of the player's (before anyone beams aboard).
			var levels []*world.Level
			if f[0] == "calm" {
				for _, pl := range wm.prisonLevelsNow() {
					levels = append(levels, pl.level)
				}
			} else if s != nil && s.level != nil {
				levels = append(levels, s.level)
			}
			n := 1 << 30
			if len(f) > 1 {
				n, _ = strconv.Atoi(f[1])
			}
			done := 0
			for _, lvl := range levels {
				for _, e := range lvl.Entities {
					if done >= n || !crewAboard(e) || !ableToFight(e) {
						continue
					}
					if f[0] == "down" {
						wounds.Inflict(e, "cut", wounds.Grave(), "a debug blow", 0)
					} else if sc, ok := e.GetComponent(components.ScriptedAI).(*components.ScriptedAIComponent); ok {
						sc.Vars["hostility"] = float64(1)
					}
					done++
				}
			}
			return fmt.Sprintf("%s: %d", f[0], done), nil
		case "leave":
			if s == nil {
				return "", fmt.Errorf("prisoners leave needs a ship on screen")
			}
			sh := wm.shipOfState(s)
			others := wm.shipsWith(sh)
			if sh == nil || len(others) == 0 {
				return "", fmt.Errorf("prisoners leave needs a ship on screen and another at its place")
			}
			n := 0
			for _, e := range sh.colonists() {
				if err := wm.TransferPerson(e, others[0].rec.ID); err == nil {
					n++
				}
			}
			return fmt.Sprintf("%d across to %s", n, others[0].title()), nil
		}
		return "", fmt.Errorf("usage: prisoners ship <crew> [grey] | surrender|refuse|breakout yes|no|roll | down <n> | calm | leave")
	case "brig":
		// "brig [n]": a brig field and n cell cots (1 by default) on free
		// floor by the middle of the ship on screen, as built: a real brig
		// (getting a ship, stage 2).
		s, ok := cur.(*MainState)
		wm := vmWorld(cur)
		if !ok || wm == nil || wm.shipOfState(s) == nil {
			return "", fmt.Errorf("brig needs a ship of the player's on screen")
		}
		sh := wm.shipOfState(s)
		n := 1
		if rest != "" {
			n, _ = strconv.Atoi(rest)
		}
		cx, cy, cz := sh.hullOn(s.level).Center()
		place := func(bp string, x, y, z int) (*ecs.Entity, error) {
			e, err := factory.Create(bp, x, y, z)
			if err != nil {
				return nil, err
			}
			components.MarkBuilt(e, sh.name())
			s.level.AddEntity(e)
			return e, nil
		}
		fx, fy, fz := freeLandingTile(s.level, cx, cy, cz)
		if _, err := place("brig_field", fx, fy, fz); err != nil {
			return "", err
		}
		for i := 0; i < n; i++ {
			x, y, z := freeLandingTile(s.level, fx, fy+1, fz)
			if _, err := place(prisoners.Get().Cell.Cot, x, y, z); err != nil {
				return "", err
			}
		}
		return fmt.Sprintf("brig at %d,%d,%d: %d cells", fx, fy, fz, len(wm.cells(s.level))), nil
	case "origin":
		// Frame the camera on the site chapter's resolved origin; "origin
		// walk" also moves the first colonist there to see it; "origin walk
		// <event type>" uses that event's origin instead.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil {
			return "", fmt.Errorf("origin needs a site on screen")
		}
		pts := s.level.Regions[LoreOriginRegion]
		mode, evType, _ := strings.Cut(rest, " ")
		rest = mode
		// "origin walk <event type> <n>": the nth such event's origin
		// (1-based), for the two sides of a per-side event.
		nth := 1
		if t, n, ok := strings.Cut(evType, " "); ok {
			evType = t
			if v, err := strconv.Atoi(n); err == nil && v > 0 {
				nth = v
			}
		}
		var cam *[3]int
		if evType == wildPatchOriginKey {
			// "origin walk wild_patch": a hive scenario's wild Mother
			// Plant; the colonist stands 10 tiles west of it.
			pts = nil
			if x, y, z, ok := generation.Origin(s.level, wildPatchOriginKey); ok {
				pts = [][3]int{{x - 10, y, z}}
				cam = &[3]int{x, y, z}
			}
			evType = ""
		}
		if evType != "" {
			// "origin walk <event type>": that event's origin on this site
			// (a quiet site has no chapter origin).
			pts = nil
			if site := s.campaign.SiteHistory(s.location()); site != nil {
				for _, id := range site.Events {
					if ev := s.campaign.History.Event(id); ev != nil && ev.Type == evType {
						if x, y, z, ok := generation.Origin(s.level, id); ok {
							pts = append(pts, [3]int{x, y, z})
						}
					}
				}
			}
		}
		if len(pts) < nth {
			return "", fmt.Errorf("this site has no such history origin")
		}
		p := pts[nth-1]
		if cam != nil {
			s.camera.CenterOn(cam[0], cam[1], cam[2])
		} else {
			s.camera.CenterOn(p[0], p[1], p[2])
		}
		if rest == "walk" {
			// Put the first colonist on the nearest free tile there, so the
			// game's own field of view reveals the origin.
			for _, e := range s.level.Entities {
				if !components.IsColonyWorker(e, s.colonyName()) {
					continue
				}
				x, y, z := freeLandingTile(s.level, p[0], p[1], p[2])
				if pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent); ok {
					pc.SetPosition(x, y, z)
				}
				break
			}
		}
		return fmt.Sprintf("%d,%d,%d", p[0], p[1], p[2]), nil
	case "wild":
		// "wild": the site's wild patch (a hive scenario's wild Mother
		// Plant): plants alive, its line's living kin, the cap.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil || s.scenario == nil || s.scenario.WildPatch == nil {
			return "", fmt.Errorf("wild needs a hive scenario's site on screen")
		}
		wp := s.scenario.WildPatch
		cap, every, _, _ := wildPatchDefaults(wp)
		return fmt.Sprintf("mothers %d kin %d cap %d every %d", len(wildMothers(s.level, wp.Mother)), wildKinCount(s.level, wp.Mother), cap, every), nil
	case "module", "deck":
		// "module [walk] <id>" frames a station module (and walks the first
		// colonist into it); "deck <z>" frames deck z on the main stair column.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil {
			return "", fmt.Errorf("%s needs a site on screen", verb)
		}
		var p [3]int
		walk := false
		if verb == "deck" {
			pts := s.level.Regions["station_deck:"+strings.TrimSpace(rest)]
			if len(pts) == 0 {
				return "", fmt.Errorf("this site has no deck %q", rest)
			}
			p = pts[0]
		} else {
			id := strings.TrimSpace(rest)
			if after, ok := strings.CutPrefix(id, "walk "); ok {
				walk, id = true, strings.TrimSpace(after)
			}
			m := s.level.ModuleByID(id)
			if m == nil {
				return "", fmt.Errorf("this site has no module %q", id)
			}
			p[0], p[1], p[2] = m.Center()
		}
		s.camera.CenterOn(p[0], p[1], p[2])
		if walk {
			for _, e := range s.level.Entities {
				if !components.IsColonyWorker(e, s.colonyName()) {
					continue
				}
				x, y, z := freeLandingTile(s.level, p[0], p[1], p[2])
				if pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent); ok {
					pc.SetPosition(x, y, z)
				}
				break
			}
		}
		return fmt.Sprintf("%d,%d,%d", p[0], p[1], p[2]), nil
	case "fuel":
		// "fuel <n>": n more fuel in the ship's hold (a script travelling
		// without refining it first).
		wm := vmWorld(cur)
		n, err := strconv.Atoi(rest)
		if wm == nil || err != nil || n <= 0 {
			return "", fmt.Errorf("usage: fuel <n> (needs a campaign)")
		}
		wm.viewedShip().addToHold("fuel", n)
		return fmt.Sprintf("fuel +%d", n), nil
	case "hold":
		// "hold <blueprint> <n>": n of that item into the ship's hold (the
		// day length scripts: rations for an awake journey, whose hunger
		// runs in ticks while the journey keeps its days).
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		if wm == nil || len(f) != 2 || !factory.BlueprintExists(f[0]) {
			return "", fmt.Errorf("usage: hold <blueprint> <n> (needs a campaign)")
		}
		n, err := strconv.Atoi(f[1])
		if err != nil || n <= 0 {
			return "", fmt.Errorf("usage: hold <blueprint> <n>")
		}
		got := wm.viewedShip().addToHold(f[0], n)
		if got == 0 {
			return "", fmt.Errorf("the hold took no %s", f[0])
		}
		return fmt.Sprintf("%s +%d in the hold", f[0], got), nil
	case "light_gate":
		// "light_gate <n>": light gate n (1-based, as listed in
		// campaign.gates) by the player, as its controls' repair would.
		wm := vmWorld(cur)
		n, err := strconv.Atoi(rest)
		if wm == nil || err != nil || n < 1 || n > len(wm.Campaign.Gates()) {
			return "", fmt.Errorf("usage: light_gate <n> (1..gate count; needs a campaign)")
		}
		g := wm.Campaign.Gates()[n-1]
		revealed, ok := wm.Campaign.SwitchGateOn(g, campaign.GateByPlayer)
		if d, isDash := cur.(*DashboardState); isDash {
			if p := d.starMapPanel(); p != nil {
				p.refreshLocations()
			}
		}
		return fmt.Sprintf("gate %s lit %v, %d revealed", g.ID, ok, revealed), nil
	case "gate":
		// "gate": on a controls world's level, frame the gate's controls
		// (dark or lit), down in their vault.
		s, ok := cur.(*MainState)
		if !ok || s.level == nil {
			return "", fmt.Errorf("gate needs a site on screen")
		}
		var e *ecs.Entity
		for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
			for _, x := range list {
				if x != nil && (x.Blueprint == campaign.GateControlsDormant || x.Blueprint == "gate_controls") {
					e = x
				}
			}
		}
		if e == nil {
			return "", fmt.Errorf("no gate controls on this level")
		}
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
		s.camera.CenterOn(x, y, z)
		return fmt.Sprintf("%s %d,%d,%d", e.Blueprint, x, y, z), nil
	case "travel":
		// "travel <location id>": jump there for no fuel, as Travel Here
		// does otherwise (the galaxy's sites a script needs lie beyond the
		// starting fuel; pregenerated_galaxy_plan.md).
		wm := vmWorld(cur)
		id := strings.TrimSpace(rest)
		if wm == nil || wm.Campaign.Locations[id] == nil {
			return "", fmt.Errorf("usage: travel <location id> (needs a campaign)")
		}
		if err := wm.Travel(id); err != nil {
			return "", err
		}
		if d, ok := cur.(*DashboardState); ok {
			if p := d.starMapPanel(); p != nil {
				p.refreshLocations()
				p.refreshCrew()
				p.selectByID(id)
			}
		}
		return "in orbit over " + wm.Campaign.Locations[id].Name, nil
	case "sickworld":
		// "sickworld <kind>": the system nearest the ship whose air carries
		// that sickness is seen, identified and selected on the Star Map.
		wm := vmWorld(cur)
		if wm == nil || sickness.Get().Kind(rest) == nil {
			return "", fmt.Errorf("usage: sickworld <kind> (needs a campaign)")
		}
		c := wm.Campaign
		here := c.ShipLocation(wm.viewedShip().record())
		var best *campaign.Location
		for _, l := range c.Systems() {
			if c.AirSickness(l) == rest && here != nil &&
				(best == nil || math.Hypot(l.X-here.X, l.Y-here.Y) < math.Hypot(best.X-here.X, best.Y-here.Y)) {
				best = l
			}
		}
		if best == nil {
			return "", fmt.Errorf("sickworld: none with %s", rest)
		}
		c.See(best)
		c.Identify(best)
		if d, ok := cur.(*DashboardState); ok {
			if p := d.starMapPanel(); p != nil {
				p.refreshLocations()
				p.selectByID(best.ID)
				p.centerOn(best)
			}
		}
		return best.ID + " " + best.Name, nil
	case "chart":
		// "chart <map id>": the system of that map type nearest the ship is
		// seen, identified and selected on the Star Map (a script showing the
		// resource hint of a given kind of world).
		wm := vmWorld(cur)
		mapID := strings.TrimSpace(rest)
		if wm == nil || mapID == "" {
			return "", fmt.Errorf("usage: chart <map id> (needs a campaign)")
		}
		c := wm.Campaign
		var sx, sy float64
		if here := c.ShipLocation(wm.viewedShip().record()); here != nil {
			sx, sy = here.X, here.Y
		}
		var best *campaign.Location
		bestD := math.MaxFloat64
		for _, l := range c.Locations {
			if l.MapID != mapID || l.Tutorial || l.Mission || l.Kind == campaign.EncounterKind {
				continue
			}
			if d := (l.X-sx)*(l.X-sx) + (l.Y-sy)*(l.Y-sy); d < bestD || (d == bestD && best != nil && l.ID < best.ID) {
				best, bestD = l, d
			}
		}
		if best == nil {
			return "", fmt.Errorf("chart: no system with map %q", mapID)
		}
		c.See(best)
		c.Identify(best)
		if d, ok := cur.(*DashboardState); ok {
			if p := d.starMapPanel(); p != nil {
				p.refreshLocations()
				p.selectByID(best.ID)
				p.centerOn(best)
			}
		}
		return "charted " + best.ID + " " + best.Name, nil
	case "see":
		// "see <id>": put a system on the Star Map (a script that clicks a
		// named system's row beyond the ship's sight).
		wm := vmWorld(cur)
		if wm == nil || rest == "" {
			return "", fmt.Errorf("usage: see <location id> (needs a campaign)")
		}
		id := strings.TrimSpace(rest)
		loc := wm.Campaign.Locations[id]
		if loc == nil {
			return "", fmt.Errorf("see: no location %q", id)
		}
		wm.Campaign.See(loc)
		if d, ok := cur.(*DashboardState); ok {
			if p := d.starMapPanel(); p != nil {
				p.refreshLocations()
			}
		}
		return "seen " + id, nil
	case "yard":
		s, ok := cur.(*MainState)
		if !ok {
			return "", fmt.Errorf("usage: yard <small|medium|large> <dx> <dy> | hull <id> (needs a site with a settlement)")
		}
		return vmYard(s, strings.Fields(rest))
	case "adrift":
		// "adrift list": every derelict adrift (getting_a_ship_plan.md,
		// stage 3), found or not, with its place and the fuel to it (for
		// writing a script); "adrift count": how many there are, found or
		// not, in the state as adrift_count from then on; "adrift find
		// <id>": found, as a scan would find it.
		wm := vmWorld(cur)
		f := strings.Fields(rest)
		if wm == nil || len(f) == 0 {
			return "", fmt.Errorf("usage: adrift list | find <id> (needs a campaign)")
		}
		c := wm.Campaign
		switch f[0] {
		case "count":
			n := len(c.Derelicts())
			vmAdriftCount = &n
			return fmt.Sprintf("%d derelicts adrift", n), nil
		case "list":
			var lines []string
			for _, s := range c.Derelicts() {
				place := c.Locations[s.LocationID]
				lines = append(lines, fmt.Sprintf("%s %s %s decay %d found %v at %.0f,%.0f fuel %d", s.ID, s.LocationID, s.Make, s.Derelict.Decay,
					c.DerelictFound(s), place.X, place.Y, c.FuelCost(wm.viewedShip().record(), place.ID)))
			}
			return strings.Join(lines, "; "), nil
		case "find":
			if len(f) != 2 || c.ShipByID(f[1]) == nil || c.ShipByID(f[1]).Derelict == nil {
				return "", fmt.Errorf("adrift find: no derelict adrift %q", strings.Join(f[1:], " "))
			}
			c.FindDerelict(c.ShipByID(f[1]))
			if d, ok := cur.(*DashboardState); ok {
				if p := d.starMapPanel(); p != nil {
					p.refreshLocations()
				}
			}
			return "found " + f[1], nil
		}
		return "", fmt.Errorf("usage: adrift count | list | find <id>")
	case "unlock":
		// "unlock <tech>": the player knows the tech (a script scanning
		// without waiting on the research).
		wm := vmWorld(cur)
		if wm == nil || rest == "" {
			return "", fmt.Errorf("usage: unlock <tech> (needs a campaign)")
		}
		wm.Campaign.UnlockTech(strings.TrimSpace(rest))
		if d, ok := cur.(*DashboardState); ok {
			if p := d.starMapPanel(); p != nil {
				p.refreshLocations()
			}
		}
		return "unlocked " + rest, nil
	case "cheat":
		s, ok := cur.(*MainState)
		if !ok || s.cheatModal == nil {
			return "", fmt.Errorf("cheat needs a site or the ship on screen")
		}
		before := len(message.MessageLog)
		s.cheatModal.runCommand(rest)
		return strings.Join(message.MessageLog[before:], "\n"), nil
	case "incident":
		wm := vmWorld(cur)
		if wm == nil {
			return "", fmt.Errorf("no campaign")
		}
		var ms *MainState
		id := rest
		if rest == "ship" || rest == "" {
			ms, id = wm.viewedShip().state(), ""
		} else {
			ms = wm.loaded[rest]
		}
		if ms == nil || ms.level == nil {
			return "", fmt.Errorf("level %q is not loaded", rest)
		}
		colony := ms.colonyName()
		if ms == wm.viewedShip().state() {
			colony = wm.viewedShip().name()
		}
		var victim *ecs.Entity
		for _, e := range ms.level.Entities {
			if components.IsColonyWorker(e, colony) {
				victim = e
				break
			}
		}
		if victim == nil {
			return "", fmt.Errorf("no colonist on %q", rest)
		}
		name := entityDisplayName(victim)
		where := wm.locationLabel(id)
		wm.incidents = append(wm.incidents, Incident{LocationID: id, Where: where, Victim: name})
		wm.notify(ms, fmt.Sprintf("%s came under attack", name))
		return fmt.Sprintf("incident: %s on %s", name, where), nil
	}
	return "", fmt.Errorf("unknown debug command %q (cheat, incident)", verb)
}

// vmHistorySummary reports whether a location's Star Map summary is its
// history's summary line (not the archetype sentence).
func vmHistorySummary(c *campaign.Campaign, loc *campaign.Location) bool {
	site := c.SiteHistory(loc)
	if site == nil {
		return false
	}
	lib, err := history.DefaultLibrary()
	if err != nil {
		return false
	}
	return loc.Summary != "" && loc.Summary == c.History.Summary(lib, site)
}

// vmFaction describes the first faction presence of the site on screen as
// built on its level: bodies by morph and life stage, its tier, whether its
// launcher stands. nil without one.
func vmFaction(s *MainState) map[string]any {
	loc := s.location()
	if loc == nil || len(loc.Factions) == 0 {
		return nil
	}
	p := loc.Factions[0]
	out := map[string]any{"id": p.ID, "stage": p.Stage, "population": p.Population,
		"launcher": presenceLauncher(s.level, p.ID) != nil}
	bodies := presenceBodies(s.level, p.ID)
	out["bodies"] = len(bodies)
	morphs, types := map[string]any{}, map[string]any{}
	for _, e := range bodies {
		k := components.KinOf(e)
		n, _ := morphs[k.Morph].(int)
		morphs[k.Morph] = n + 1
		if k.Type != "" {
			n, _ := types[k.Type].(int)
			types[k.Type] = n + 1
		}
	}
	out["morphs"] = morphs
	out["types"] = types
	// A typed settlement (the hive, phase E2): its bodies by type (eggs and
	// young as their type), larvae, resin share, pools' biomass, structures
	// and director orders.
	if d := campaign.LoadFactionData().Doctrine(p.Doctrine); d != nil && isHiveDoctrine(d) {
		name := factionSettlementName(&p, loc.ID)
		units, eggs := map[string]any{}, map[string]any{}
		for _, e := range hiveBodies(s.level, p.ID, name) {
			t := bodyType(d, e)
			n, _ := units[t].(int)
			units[t] = n + 1
			if hasSuffix(e.Blueprint, "_egg") {
				n, _ := eggs[t].(int)
				eggs[t] = n + 1
			}
		}
		out["units"], out["eggs"] = units, eggs
		out["bodies"] = len(hiveBodies(s.level, p.ID, name))
		out["launcher"] = hiveLauncher(s.level, d, &p) != nil
		out["larvae"] = len(hiveLarvae(s.level, name))
		out["pods"] = len(hivePods(s.level, name))
		if st := settlement.Settlements[name]; st != nil {
			out["nodes"] = hiveNodes(s.level, d, st)
			out["cap"] = hiveSpawnCap(s.level, d, st, crewCap(s.campaign, loc, d, &p))
		}
		q := p
		reconcileConversion(s.level, d, &q)
		out["resin"] = q.Conversion
		out["biomass"] = storage.Summarize(storage.LevelProvider{Level: s.level}, []string{name})["biomass"]
		if cx, cy, cz, ok := generation.Origin(s.level, factionOriginKey(p.ID)); ok {
			built := map[string]any{}
			for _, bp := range []string{"hive_node", "biomass_pool", "evolution_chamber", "egg_launcher", "plant_wall", "resin_bloom"} {
				built[bp] = len(hiveStructures(s.level, bp, cx, cy, cz, hiveRadius(d)+2))
			}
			out["built"] = built
		}
		if dir := s.factionDirectors[name]; dir != nil {
			out["ordered"] = dir.Ordered
		}
	}
	return out
}

// vmAutonz is the autonz settlement on the site on screen (phase E3): its
// stage, units by type and by tier ("enforcer bronze"), the structures
// standing, its converted share, techs and the director's orders. nil
// without one built.
func vmAutonz(s *MainState) map[string]any {
	loc := s.location()
	if loc == nil || s.level == nil {
		return nil
	}
	p := loc.Presence("autonz")
	if p == nil || !p.Materialized || p.Dormant {
		return nil
	}
	d := campaign.LoadFactionData().Doctrine(p.Doctrine)
	if d == nil || !isAutonzDoctrine(d) {
		return nil
	}
	name := factionSettlementName(p, loc.ID)
	units, tiers, materials := map[string]any{}, map[string]any{}, map[string]any{}
	for _, e := range settlementWorkers(s.level, name) {
		k := components.KinOf(e)
		if k == nil {
			continue
		}
		n, _ := units[k.Type].(int)
		units[k.Type] = n + 1
		key := k.Type + " " + k.Tier
		m, _ := tiers[key].(int)
		tiers[key] = m + 1
		key = k.Type + " " + bodyMaterial(d, e)
		m, _ = materials[key].(int)
		materials[key] = m + 1
	}
	out := map[string]any{"id": p.ID, "stage": p.Stage, "units": units, "tiers": tiers, "materials": materials, "techs": p.KnownTechs}
	if st := settlement.Settlements[name]; st != nil {
		out["techs"] = st.KnownTechs
	}
	if cx, cy, cz, ok := originOf(s.level, p.ID); ok {
		built := map[string]any{}
		for k, v := range autonzBuilt(s.level, d, cx, cy, cz) {
			built[k] = v
		}
		out["built"] = built
		out["centre"] = fmt.Sprintf("%d,%d,%d", cx, cy, cz)
	}
	q := *p
	reconcileConversion(s.level, d, &q)
	out["conversion"] = q.Conversion
	if dir := s.factionDirectors[name]; dir != nil {
		out["ordered"] = dir.Ordered
	}
	return out
}

// vmRival is the first faction settlement on the site: its name, stance,
// workers, the director's orders and what stands within 12 of its centre.
func vmRival(s *MainState) map[string]any {
	loc := s.location()
	if loc == nil || s.level == nil {
		return nil
	}
	ps := rivalPresences(s.campaign, loc)
	if len(ps) == 0 {
		return nil
	}
	p := ps[0]
	name := factionSettlementName(p, loc.ID)
	out := map[string]any{"name": name, "faction": p.Faction, "stance": s.campaign.Stance(p.Faction),
		"workers": len(settlementWorkers(s.level, name)), "stage": p.Stage, "level_stage": p.LevelStage}
	// The converted share of its patch (phase E, the autonz), read live.
	if d := campaign.LoadFactionData().Doctrine(p.Doctrine); d != nil && d.Conversion.Tile != "" {
		if x, y, z, ok := generation.Origin(s.level, factionOriginKey(p.ID)); ok {
			out["conversion"] = generation.ConversionShare(s.level, x, y, z, d.Conversion.Radius, d.Conversion.Tile)
		}
	}
	st := settlement.Settlements[name]
	if st == nil {
		return out
	}
	built := map[string]any{}
	for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
		for _, e := range list {
			if pc, ok := entityPos(e); ok && e.Blueprint != "" && !e.HasComponent(rlcomponents.Item) && !e.HasComponent(components.Worker) &&
				absI(pc.GetX()-st.CenterX) <= 12 && absI(pc.GetY()-st.CenterY) <= 12 && pc.GetZ() == st.CenterZ {
				n, _ := built[e.Blueprint].(int)
				built[e.Blueprint] = n + 1
			}
		}
	}
	out["built"] = built
	ordered := map[string]any{}
	if d := s.factionDirectors[name]; d != nil {
		for k, v := range d.Ordered {
			ordered[k] = v
		}
	}
	out["ordered"] = ordered
	// Its farming (farming stage 4): its vats and plots, tended and sown,
	// and the animals it keeps.
	if lives.Now != nil {
		vats, tended, plots, sown, kept := 0, 0, 0, 0, 0
		for _, vat := range workerai.Vats(s.level) {
			v := components.VatOf(vat)
			if v.Owner != name {
				continue
			}
			if v.Plot {
				plots++
				if v.Sown {
					sown++
				}
				continue
			}
			vats++
			if lives.VatTended(v, lives.Now()) {
				tended++
			}
		}
		for _, e := range keptAnimals(s.level) {
			if components.KeptOf(e).Owner == name {
				kept++
			}
		}
		out["farm"] = map[string]any{"vats": vats, "vats_tended": tended, "plots": plots, "plots_sown": sown, "kept": kept}
	}
	return out
}

// vmShips maps each faction ship's ID to the site it is landed on ("" in
// flight).
func vmShips(c *campaign.Campaign) map[string]any {
	out := map[string]any{}
	for _, f := range c.FactionShips() {
		out[f.ID] = f.LandedID
	}
	return out
}

// vmAdriftCount is the derelicts adrift counted by the last "adrift count"
// (nil until a script asks).
var vmAdriftCount *int

// vmDerelicts is every derelict adrift the player has found
// (getting_a_ship_plan.md, stage 3): its place, class, make, decay, and
// whether its deck is built and listed.
func vmDerelicts(c *campaign.Campaign) map[string]any {
	out := map[string]any{}
	for _, s := range c.Derelicts() {
		if !c.DerelictFound(s) {
			continue
		}
		d := s.Derelict
		m := map[string]any{"place": s.LocationID, "class": d.Class, "make": d.Make, "decay": d.Decay,
			"helm": d.HasHelm(), "civ": d.Civ, "faction": d.Faction}
		if deck := c.Locations[s.ID]; deck != nil && deck.Boarding != nil {
			m["built"], m["listed"] = deck.Boarding.Built, c.DeckShown(deck)
		}
		out[s.ID] = m
	}
	return out
}

// vmFleets is every ship (phase D): kind, doctrine, tier, where it is
// landed or bound, whether it is a mothership, returning, boarded or known.
func vmFleets(c *campaign.Campaign) map[string]any {
	out := map[string]any{}
	for _, f := range c.FactionShips() {
		out[f.ID] = map[string]any{"doctrine": f.Presence.Doctrine, "tier": f.ShipTier, "landed": f.LandedID,
			"to": f.ToID, "mothership": f.Mothership, "returning": f.Returning, "boarded": f.BoardedAt,
			"known": f.Known, "crew": f.Presence.Population}
	}
	return out
}

// vmDiplomacy is each settlement faction's stance toward the player.
func vmDiplomacy(c *campaign.Campaign) map[string]any {
	out := map[string]any{}
	fd := campaign.LoadFactionData()
	for key, d := range fd.Doctrines {
		if d.Settlement != nil && key != campaign.DefaultPlayerDoctrine {
			fk := fd.FactionKeyFor(key) // the rival colony's faction is "mirror"
			out[fk] = c.Stance(fk)
		}
	}
	for _, f := range c.Factions() { // and every faction instance (rival_selection_plan.md)
		if (c.Player == nil || f.Key != c.Player.Faction) && f.Key != campaign.ExpeditionFaction {
			if d := fd.Doctrine(f.Doctrine); d != nil && d.Settlement != nil {
				out[f.Key] = c.Stance(f.Key)
			}
		}
	}
	return out
}

// vmPresences counts presences per location ID (known or not).
func vmPresences(c *campaign.Campaign) map[string]any {
	out := map[string]any{}
	for id, loc := range c.Locations {
		if len(loc.Factions) > 0 {
			pop := 0
			for _, p := range loc.Factions {
				pop += p.Population
			}
			out[id] = pop
		}
	}
	return out
}

// vmStats is SettlementStats as the sidecar's JSON-shaped map.
func vmStats(st SettlementStats) map[string]any {
	built := map[string]any{}
	for k, v := range st.Built {
		built[k] = v
	}
	ordered := map[string]any{}
	for k, v := range st.Ordered {
		ordered[k] = v
	}
	return map[string]any{
		"alive": st.Alive, "dead": st.Dead, "beds": st.Beds, "lockers": st.Lockers,
		"food": st.Food, "build_queue": st.BuildQueue, "tasks": st.Tasks,
		"research": st.Research, "techs": st.Techs, "day": st.Day, "tick": st.Tick,
		"built": built, "ordered": ordered, "cancelled": st.Cancelled,
	}
}

// vmEncounter is the pending or last encounter (phase D), nil for none.
func vmEncounter(c *campaign.Campaign) any {
	e := c.Encounter
	if e == nil {
		return nil
	}
	return map[string]any{"fleet": e.FleetID, "doctrine": e.Doctrine, "at": e.At, "pending": e.Pending(),
		"answer": e.Answer, "outcome": e.Outcome, "fuel_cost": e.FuelCost, "boarding": e.BoardingID}
}

// rowRect is the screen rectangle of the first visible row selecting id,
// for vmtest targets.
func (p *factionsPanel) rowRect(id string) (guest.Rect, bool) {
	end := min(len(p.rows), p.scroll+p.visibleRows())
	for i := p.scroll; i < end; i++ {
		if p.rows[i].locID == id {
			y := factionsTop + (i-p.scroll)*factionsRowH
			return guest.Rect{X: 40, Y: float64(y), W: 400, H: factionsRowH}, true
		}
	}
	return guest.Rect{}, false
}

// vmFocused is the entity the last "focus" debug command found.
var vmFocused *ecs.Entity

// vmDerelictLast is the look the debug command derelict last built;
// vmDerelictAnchor the spot (x, y, level) it builds on.
var (
	vmDerelictLast   string
	vmDerelictAnchor [3]any
	vmDerelictGround string
)

// vmFind is the first living entity on level matching spec: a blueprint,
// kin:<unit type>, datapad, storage, or structure (a static entity with
// health or storage). Live entities first, then static ones.
func vmFind(level *world.Level, spec string) *ecs.Entity {
	match := func(e *ecs.Entity, static bool) bool {
		switch {
		case strings.HasPrefix(spec, "kin:"):
			k := components.KinOf(e)
			return k != nil && k.Type == strings.TrimPrefix(spec, "kin:")
		case spec == "datapad":
			return e.HasComponent(components.Datapad)
		case spec == "dead_door": // a door decay left dead, to force (derelicts stage 2)
			return derelict.IsDeadDoor(e)
		case spec == "airlock_inner" || spec == "airlock_outer": // a door of an airlock's chamber
			return components.AirlockDoorOf(e) != nil && ontoSpace(level, e) == (spec == "airlock_outer")
		case spec == "storage":
			return e.HasComponent(components.Storage)
		case spec == "structure":
			return static && (e.HasComponent(rlcomponents.Health) || e.HasComponent(components.Storage))
		case spec == "sleeper": // an occupied stasis pod
			sp := components.StasisPodOf(e)
			return sp != nil && sp.Sleeper != nil
		case spec == "empty_pod":
			sp := components.StasisPodOf(e)
			return sp != nil && sp.Sleeper == nil
		case spec == "person": // a human with a life
			return components.LifeOf(e) != nil
		case spec == "grave":
			return components.GraveOf(e) != nil
		case spec == "kept": // a kept animal, grown, alone on its tile (a click reaches it: farming stage 3)
			k := components.KeptOf(e)
			if k == nil || k.Young {
				return false
			}
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			var buf []*ecs.Entity
			level.GetEntitiesAt(pc.GetX(), pc.GetY(), pc.GetZ(), &buf)
			return len(buf) == 1
		case spec == "young": // a kept animal's young
			k := components.KeptOf(e)
			return k != nil && k.Young
		case spec == "found": // a thing an FTL hop left aboard (stage 5)
			return e.HasComponent(components.FoundThing)
		case spec == "transit": // a hostile that came through a hop (stage 5)
			return strings.HasPrefix(e.Blueprint, "transit_")
		case spec == "prisoner": // one the player holds (getting a ship, stage 2)
			return components.PrisonerOf(e) != nil
		case spec == "crew": // a boarded ship's crew member still its own, able to fight
			return crewAboard(e) && ableToFight(e)
		case strings.HasPrefix(spec, "task:"): // whoever is at a task (wounds stage 3: the one bringing food)
			wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
			return ok && wc.CurrentTask != nil && !wc.CurrentTask.Completed && string(wc.CurrentTask.Action) == strings.TrimPrefix(spec, "task:")
		case strings.HasPrefix(spec, "name:"): // a person or creature by its own name
			return e.HasComponent(rlcomponents.Description) &&
				e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name == strings.TrimPrefix(spec, "name:")
		}
		return e.Blueprint == spec
	}
	for i, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || e.HasComponent(rlcomponents.Dead) || !e.HasComponent(rlcomponents.Position) {
				continue
			}
			if match(e, i == 1) {
				return e
			}
		}
	}
	return nil
}

// rivalPresences are loc's settlement presences other than a race run's own
// (the player's brood is no rival).
func rivalPresences(c *campaign.Campaign, loc *campaign.Location) []*campaign.FactionPresence {
	ps, _ := settlementPresences(c, loc)
	var out []*campaign.FactionPresence
	for _, p := range ps {
		if p.Faction != campaign.PlayerFaction {
			out = append(out, p)
		}
	}
	return out
}

// vmFactionTable is the campaign's faction instances by key: doctrine,
// group, slot (rival_selection_plan.md).
func vmFactionTable(c *campaign.Campaign) map[string]any {
	out := map[string]any{}
	for _, f := range c.Factions() {
		row := map[string]any{"doctrine": f.Doctrine, "group": f.Group, "slot": f.Slot, "name": f.Name}
		if r := f.Expedition; r != nil {
			// A human rival's vessel and mission (expedition_setup_plan.md, stage 4).
			row["expedition"] = map[string]any{"vessel": r.Vessel, "mission": r.Mission, "target": r.TargetID,
				"reached_day": r.ReachedDay, "gave_up_day": r.GaveUpDay, "known": r.Known, "line": rivalMissionLine(c, f.Key)}
		}
		out[f.Key] = row
	}
	return out
}

// vmPrints is the player's typed bodies on the site by "type material tier"
// (autonz_materials_plan.md), nil without any.
func vmPrints(s *MainState) map[string]any {
	if s.level == nil {
		return nil
	}
	out := map[string]any{}
	for _, e := range settlementWorkers(s.level, s.colonyName()) {
		k := components.KinOf(e)
		if k == nil || k.Material == "" {
			continue
		}
		key := strings.TrimSpace(k.Type + " " + k.Material + " " + k.Tier)
		n, _ := out[key].(int)
		out[key] = n + 1
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// vmGateAlias maps a script's gate names to the galaxy's ids: "controls" is
// the first gate's controls world, "controls<n>" gate n's, and "gate<n>"
// gate n itself (1-based, as listed in campaign.gates). Anything else is
// returned as it is.
func vmGateAlias(c *campaign.Campaign, key string) string {
	gs := c.Gates()
	if key == "controls" && len(gs) > 0 {
		return gs[0].ControlsID
	}
	for _, pre := range []string{"controls", "gate"} {
		if n, err := strconv.Atoi(strings.TrimPrefix(key, pre)); err == nil && strings.HasPrefix(key, pre) && n >= 1 && n <= len(gs) {
			if pre == "gate" {
				return gs[n-1].ID
			}
			return gs[n-1].ControlsID
		}
	}
	return key
}

// vmVaultGuards counts the living guards of the gate vault on s's level
// (the keeper and the gate's guardian set, anywhere on the controls'
// floor: zombies wander the vault's rooms); ok is false on a level with no
// gate controls.
func vmVaultGuards(s *MainState) (int, bool) {
	if s.wm == nil || s.wm.Campaign == nil || s.level == nil {
		return 0, false
	}
	g := s.wm.Campaign.GateByControls(s.locationID)
	if g == nil {
		return 0, false
	}
	var ctl *ecs.Entity
	for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
		for _, e := range list {
			if e != nil && (e.Blueprint == campaign.GateControlsDormant || e.Blueprint == "gate_controls") {
				ctl = e
			}
		}
	}
	if ctl == nil {
		return 0, false
	}
	cp, ok := entityPos(ctl)
	if !ok {
		return 0, false
	}
	want := map[string]bool{campaign.GateCfg().Keeper: true}
	if set := campaign.GuardianSetByID(g.Guardians); set != nil {
		want[set.Heavy], want[set.Guard] = true, true
	}
	n := 0
	for _, e := range s.level.Entities {
		pc, ok := entityPos(e)
		if !ok || !want[e.Blueprint] || e.HasComponent(rlcomponents.Dead) || !e.HasComponent(rlcomponents.Health) {
			continue
		}
		if pc.GetZ() == cp.GetZ() {
			n++
		}
	}
	return n, true
}

// vmMaterialHeld is what the materials state counts in the stores (<id>)
// and in the stores and workers' bags (<id>_held).
var vmMaterialHeld = map[string]bool{"wood": true, "fruit": true, "biomass": true, "fibre": true, "resin": true,
	"hide": true, "cloth": true, "plastic": true, "leather": true, "sleeping_bag": true, "medkit": true,
	"metal": true, "metal_ore": true, "stone": true, "ferrite": true, "fuel": true, "radioactive_material": true,
	"machine_parts": true, "circuits": true, "seals": true, "crystal": true}

// vmBenches are the benches the materials state counts (stage 4: those
// that cost machine parts, and the workbench that makes them).
var vmBenches = map[string]bool{"basic_workbench": true, "gun_bench": true, "basic_armor_bench": true,
	"advanced_armor_bench": true, "robot_workbench": true}

// vmMaterialsState is materials stages 1 to 3 on the ship and the site on
// screen: each of vmMaterialHeld in the stores and held (stores and bags),
// open forage orders, the plants still standing to forage, the beds and
// tables built, the Refiner's machines standing (digester, loom, press,
// tannery, smelter, reactor), reactors showing their running look,
// storage lockers standing, the benches standing (materials stage 4: the
// workbench, gun bench, armour benches and robot workbench), the people
// holding each job, the people with the raw algae mood, and the gathered plants
// standing (stumps, picked fruit trees).
func vmMaterialsState(wm *WorldManager) map[string]any {
	out := map[string]any{}
	for key, ms := range map[string]*MainState{"ship": wm.viewedShip().state(), "site": wm.Current()} {
		if ms == nil || ms.level == nil || key == "site" && ms == wm.viewedShip().state() {
			continue
		}
		stock := map[string]int{}
		forage := 0
		if ms.MainSettlement != nil {
			stock = storage.Summarize(storage.LevelProvider{Level: ms.level}, []string{ms.MainSettlement.Name})
			for _, t := range ms.MainSettlement.Tasks.GetTasks() {
				if !t.Completed && t.Action == task_requests.ForageAction {
					forage++
				}
			}
		}
		plants, beds, tables, rawAlgae, gathered, lockers, running := 0, 0, 0, 0, 0, 0, 0
		machines, jobs, benches := map[string]int{}, map[string]int{}, map[string]int{}
		for bp := range vmBenches {
			benches[bp] = 0 // every bench listed, standing or not
		}
		carried := map[string]int{}
		for _, list := range [][]*ecs.Entity{ms.level.StaticEntities, ms.level.Entities} {
			for _, e := range list {
				if l := components.LifeOf(e); l != nil && lives.HasMood(l, "ate_raw_algae") {
					rawAlgae++
				}
				if l := components.LifeOf(e); l != nil && l.Job != "" && !e.HasComponent(rlcomponents.Dead) {
					jobs[l.Job]++
				}
				if e != nil && e.HasComponent(rlcomponents.Inventory) && e.HasComponent(components.Worker) {
					for _, it := range e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
						if it != nil && vmMaterialHeld[it.Blueprint] {
							n := 1
							if it.HasComponent(components.Material) {
								n = max(it.GetComponent(components.Material).(*components.MaterialComponent).Quantity, 1)
							}
							carried[it.Blueprint] += n
						}
					}
				}
				switch {
				case e == nil || e.HasComponent(rlcomponents.Dead):
				case components.IsForageable(e):
					plants++
				case components.GatheredOf(e) != nil:
					gathered++
				case e.Blueprint == "bed":
					beds++
				case e.Blueprint == "dining_table":
					tables++
				case e.Blueprint == "digester" || e.Blueprint == "loom" || e.Blueprint == "resin_press" || e.Blueprint == "tannery" || e.Blueprint == smelterBlueprint:
					machines[e.Blueprint]++
				case e.Blueprint == reactorBlueprint:
					machines[e.Blueprint]++
					if ac, ok := e.GetComponent(components.Appearance).(*components.AppearanceComponent); ok && ac.SpriteX == reactorRunSpriteX {
						running++
					}
				case e.Blueprint == "storage_locker":
					lockers++
				case vmBenches[e.Blueprint]:
					benches[e.Blueprint]++
				}
			}
		}
		m := map[string]any{"forage_tasks": forage, "plants": plants, "beds": beds, "tables": tables, "raw_algae": rawAlgae,
			"gathered": gathered, "machines": machines, "jobs": jobs, "lockers": lockers, "reactors_running": running, "benches": benches}
		for bp := range vmMaterialHeld {
			m[bp] = stock[bp]
			m[bp+"_held"] = stock[bp] + carried[bp]
		}
		out[key] = m
	}
	return out
}

// carryUnitsOf is a carried item's units.
func carryUnitsOf(it *ecs.Entity) int {
	if it.HasComponent(components.Material) {
		return it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
	}
	return 1
}

// vmCountTasks is the open tasks of action in the level's settlement.
func vmCountTasks(ms *MainState, action string) int {
	n := 0
	if ms.MainSettlement != nil {
		for _, t := range ms.MainSettlement.Tasks.GetTasks() {
			if !t.Completed && string(t.Action) == action {
				n++
			}
		}
	}
	return n
}

// vmFarmState is the ship's and the site on screen's vats, Farmers and food
// lines (farming, stage 1).
func vmFarmState(wm *WorldManager) map[string]any {
	out := map[string]any{"line": wm.dashFoodLine()}
	for key, ms := range map[string]*MainState{"ship": wm.viewedShip().state(), "site": wm.Current()} {
		if ms == nil || ms.level == nil || key == "site" && ms == wm.viewedShip().state() {
			continue
		}
		vats := []any{}
		now := 0
		if lives.Now != nil {
			now = lives.Now()
		}
		plots := []any{}
		for _, e := range workerai.Vats(ms.level) {
			v := components.VatOf(e)
			row := map[string]any{"grown": lives.VatPercent(v), "look": lives.VatLook(v),
				"tended": lives.VatTended(v, now), "ripe": lives.VatRipe(v)}
			if !v.Plot {
				vats = append(vats, row)
				continue
			}
			// A farm plot or grow tray (stage 2): its crop, whether sown,
			// its kind and whether that crop grows there.
			x, y, _ := growerPos(e)
			row["kind"], row["crop"], row["sown"] = growerKind(v), v.Crop, v.Sown
			row["climate"] = climateText(climateOf(ms.level, v, x, y))
			if c := lives.CropOf(v); c != nil {
				row["grows"] = c.GrowsIn(climateOf(ms.level, v, x, y))
			}
			plots = append(plots, row)
		}
		tasks := 0
		if ms.MainSettlement != nil {
			for _, t := range ms.MainSettlement.Tasks.GetTasks() {
				if !t.Completed && task_requests.IsFarmAction(t.Action) {
					tasks++
				}
			}
		}
		algae := 0
		if ms.MainSettlement != nil {
			algae = storage.Summarize(storage.LevelProvider{Level: ms.level}, []string{ms.MainSettlement.Name})[lives.Get().Farm.Crop]
		}
		seed, crops := map[string]any{}, map[string]any{}
		if ms.MainSettlement != nil {
			have := storage.Summarize(storage.LevelProvider{Level: ms.level}, []string{ms.MainSettlement.Name})
			for _, c := range lives.Get().Farm.Crops {
				seed[c.ID] = have[c.Seed]
				crops[c.ID] = have[c.Item]
			}
		}
		// What people carry too (a harvest on its way to the stores).
		held, seedHeldAll := map[string]any{}, map[string]any{}
		for _, c := range lives.Get().Farm.Crops {
			ns := 0
			for _, e := range ms.level.Entities {
				if !e.HasComponent(rlcomponents.Inventory) || components.LifeOf(e) == nil {
					continue
				}
				for _, it := range e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
					if it != nil && it.Blueprint == c.Seed {
						ns += carryUnitsOf(it)
					}
				}
			}
			if v, ok := seed[c.ID].(int); ok {
				ns += v
			}
			seedHeldAll[c.ID] = ns
			n := 0
			for _, e := range ms.level.Entities {
				if !e.HasComponent(rlcomponents.Inventory) || components.LifeOf(e) == nil {
					continue
				}
				for _, it := range e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
					if it != nil && it.Blueprint == c.Item {
						n += carryUnitsOf(it)
					}
				}
			}
			if v, ok := crops[c.ID].(int); ok {
				n += v
			}
			held[c.ID] = n
		}
		meals, mash := 0, 0
		if ms.MainSettlement != nil {
			sum := storage.Summarize(storage.LevelProvider{Level: ms.level}, []string{ms.MainSettlement.Name})
			meals, mash = sum["meal"], sum["algae_mash"]
		}
		out[key] = map[string]any{"vats": vats, "plots": plots, "farmers": farmersOn(ms.level), "farm_tasks": tasks,
			"algae": algae, "line": foodLine(key, ms.level), "seed": seed, "crops": crops, "crops_held": held, "seed_held": seedHeldAll, "meals": meals, "algae_mash": mash,
			"sow_tasks": vmCountTasks(ms, string(task_requests.SowAction)),
			// Stage 3: the pens, the kept animals, the pen work queued, the
			// animal food in the stores.
			"pens": vmPens(ms.level), "kept": len(keptAnimals(ms.level)), "kept_alone": vmKeptAlone(ms.level),
			"catch_tasks": vmCountTasks(ms, string(task_requests.CatchAction)), "feed_tasks": vmCountTasks(ms, string(task_requests.FeedAction)),
			"slaughter_tasks": vmCountTasks(ms, string(task_requests.SlaughterAction)), "animal_food": vmAnimalFood(ms)}
	}
	return out
}

// vmOpeningState is the damaged opening's state: the drive, where its part
// lies and whether it is aboard, the dead, the dark pods and sealed doors,
// the ship's light, the repair order. nil on a run that opened sound.
func vmOpeningState(wm *WorldManager) map[string]any {
	rec := wm.viewedShip().record()
	if rec == nil || rec.Opening == nil {
		return nil
	}
	op := rec.Opening
	out := map[string]any{"drive_down": op.DriveDown, "part_at": op.PartAt, "dead": vmList(op.Dead),
		"part_aboard": wm.viewedShip().partAboard(), "restored_day": op.RestoredDay, "part_carried": false}
	for _, e := range append(wm.viewedShip().colonists(), wm.PlanetColonists()...) {
		if carries(e, campaign.DrivePartItem) {
			out["part_carried"] = true
		}
	}
	dark, doors, failed, graves, debris, breaches := 0, 0, 0, 0, 0, 0
	if wm.viewedShip().state() != nil && wm.viewedShip().level() != nil {
		lvl := wm.viewedShip().level()
		for _, p := range wm.viewedShip().pods() {
			if components.StasisPodOf(p).Unpowered {
				dark++
			}
		}
		for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
			for _, e := range list {
				switch {
				case e == nil:
				case e.Blueprint == sealedDoorBlueprint:
					doors++
				case e.Blueprint == failedPodBlueprint:
					failed++
				case e.Blueprint == graveMarkerBlueprint:
					graves++
				case e.Blueprint == debrisBlueprint:
					debris++
				}
			}
		}
		for y := 0; y < lvl.GetHeight(); y++ {
			for x := 0; x < lvl.GetWidth(); x++ {
				if t := lvl.GetTilePtr(x, y, 0); t != nil && !t.Middle.IsEmpty() && world.TileDefinitions[t.Middle.Type].Name == breachTile {
					breaches++
				}
			}
		}
		out["ambient"] = lvl.FixedAmbient
		if d := wm.viewedShip().drive(); d != nil {
			out["drive"] = d.Blueprint
			out["part_fitted"] = d.Blueprint == driveDownBlueprint && wm.viewedShip().partFitted(d)
			repair := false
			if pc, ok := entityPos(d); ok && wm.viewedShip().state().MainSettlement != nil {
				for _, t := range wm.viewedShip().state().MainSettlement.Tasks.GetTasks() {
					if t.Action == task_requests.BuildAction && t.X == pc.GetX() && t.Y == pc.GetY() && !t.Completed {
						repair = true
					}
				}
			}
			out["repair_ordered"] = repair
		}
	}
	out["dark_pods"], out["sealed_doors"], out["failed_pods"], out["graves"], out["debris"], out["breaches"] = dark, doors, failed, graves, debris, breaches
	return out
}

// vmFoundPods is how many found sleepers' pods (the mission's derelict)
// still hold someone on the level in orbit.
func vmFoundPods(wm *WorldManager) int {
	n := 0
	if wm.Current() != nil && wm.Current().level != nil {
		lvl := wm.Current().level
		for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
			for _, e := range list {
				if sp := components.StasisPodOf(e); sp != nil && sp.Found && sp.Sleeper != nil {
					n++
				}
			}
		}
	}
	return n
}

// vmPens is a level's pens for the farm state (farming stage 3): whether
// each is one and why not, its room and the room used, its animals and
// young, its feed, whether it is unfed, the produce waiting.
func vmPens(level *world.Level) []any {
	out := []any{}
	for _, p := range levelPens(level) {
		tr := components.TroughOf(p.trough)
		row := map[string]any{"why": p.why, "room": p.room(), "feed": tr.Feed, "unfed": tr.UnfedSince > 0, "look": "empty"}
		if tr.Feed > 0 {
			row["look"] = "full"
		}
		animals := penned(level, p)
		young := 0
		for _, e := range animals {
			if components.KeptOf(e).Young {
				young++
			}
		}
		row["animals"], row["young"], row["used"] = len(animals), young, lives.PenRoomUsed(penAnimals(animals))
		prod := map[string]any{}
		for item, q := range tr.Produce {
			prod[item] = q
		}
		row["produce"] = prod
		out = append(out, row)
	}
	return out
}

// vmAnimalFood is the meat, eggs, milk and hide in a level's stores and
// people's bags.
func vmAnimalFood(ms *MainState) map[string]any {
	out := map[string]any{}
	have := map[string]int{}
	if ms.MainSettlement != nil {
		have = storage.Summarize(storage.LevelProvider{Level: ms.level}, []string{ms.MainSettlement.Name})
	}
	for _, item := range []string{"meat", "egg", "milk", "hide"} {
		n := have[item]
		for _, e := range ms.level.Entities {
			if !e.HasComponent(rlcomponents.Inventory) || components.LifeOf(e) == nil {
				continue
			}
			for _, it := range e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
				if it != nil && it.Blueprint == item {
					n += carryUnitsOf(it)
				}
			}
		}
		out[item] = n
	}
	return out
}

// vmPenCmd is the "pen" debug command.
func vmPenCmd(s *MainState, rest string) (string, error) {
	now := 0
	if lives.Now != nil {
		now = lives.Now()
	}
	switch rest {
	case "fill":
		for _, p := range levelPens(s.level) {
			tr := components.TroughOf(p.trough)
			tr.Feed += float64(lives.FillWanted(tr, penAnimals(penned(s.level, p))))
			setTroughLook(p.trough)
		}
		return "troughs filled", nil
	case "breed":
		for _, p := range levelPens(s.level) {
			tr := components.TroughOf(p.trough)
			if tr.Breed == nil {
				tr.Breed = map[string]int{}
			}
			for _, sp := range lives.Get().Farm.Animals {
				tr.Breed[sp.ID] = sp.BreedTicks() - 1
			}
		}
		return "pens about to breed", nil
	case "straw":
		// Every pen's ground laid with the straw floor, as built (its two
		// variants by place, as a built floor's are).
		n := 0
		for _, p := range levelPens(s.level) {
			for _, c := range p.ground {
				s.level.SetFloor(c[0], c[1], p.z, "straw_floor", (c[0]+c[1])%2)
				n++
			}
		}
		forgetPens(s.level)
		return fmt.Sprintf("%d tiles of straw", n), nil
	case "grow":
		n := 0
		for _, e := range keptAnimals(s.level) {
			if k := components.KeptOf(e); k.Young {
				k.GrowsAt = now
				n++
			}
		}
		return fmt.Sprintf("%d young to grow", n), nil
	}
	f := strings.Fields(rest)
	if len(f) != 4 || s.MainSettlement == nil {
		return "", fmt.Errorf("usage: pen <w> <h> <dx> <dy> | pen fill|breed|grow (a new pen needs a settlement)")
	}
	var v [4]int
	for i := range f {
		n, err := strconv.Atoi(f[i])
		if err != nil {
			return "", fmt.Errorf("usage: pen <w> <h> <dx> <dy>")
		}
		v[i] = n
	}
	w, h := v[0], v[1]
	var at *rlcomponents.PositionComponent
	for _, e := range s.level.Entities {
		if components.IsColonyWorker(e, s.MainSettlement.Name) && components.LifeOf(e) != nil {
			at = e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			break
		}
	}
	if at == nil || w < 2 || h < 2 {
		return "", fmt.Errorf("pen: nobody of the settlement here, or too small")
	}
	x0, y0, z := at.GetX()+v[2], at.GetY()+v[3], at.GetZ()
	fence := lives.Get().Farm.Pens.Fence
	for x := x0 - 1; x <= x0+w; x++ {
		for y := y0 - 1; y <= y0+h; y++ {
			if x == x0-1 || x == x0+w || y == y0-1 || y == y0+h {
				s.level.ClearMiddle(x, y, z)
				s.level.SetMiddle(x, y, z, fence, 0)
			} else {
				s.level.ClearMiddle(x, y, z) // the ground inside cleared, as a player would
			}
		}
	}
	gx := x0 + w/2
	s.level.ClearMiddle(gx, y0-1, z)
	gate, err := factory.Create(lives.Get().Farm.Pens.Gate, gx, y0-1, z)
	if err != nil {
		return "", err
	}
	gate.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).OwnedBy = "colony" // as a build gives it
	s.level.AddEntity(gate)
	trough, err := factory.Create(lives.Get().Farm.Pens.Trough, x0+w/2, y0+h/2, z)
	if err != nil {
		return "", err
	}
	components.TroughOf(trough).Owner = s.MainSettlement.Name
	s.level.AddEntity(trough)
	forgetPens(s.level)
	vmFocused = trough
	s.camera.CenterOn(x0+w/2, y0+h/2, z)
	return fmt.Sprintf("pen %dx%d at %d,%d,%d", w, h, x0, y0, z), nil
}

// vmKeptAlone counts the grown kept animals alone on their tile (a click
// reaches them: "focus kept").
func vmKeptAlone(level *world.Level) int {
	n := 0
	for _, e := range keptAnimals(level) {
		if vmFind(level, "kept") == nil {
			return 0
		}
		if k := components.KeptOf(e); !k.Young {
			x, y, z, _ := entityXYZ(e)
			var buf []*ecs.Entity
			level.GetEntitiesAt(x, y, z, &buf)
			if len(buf) == 1 {
				n++
			}
		}
	}
	return n
}

// vmPosts is the ship in view's posts (ship stations, stage 2a): who holds
// each post job, how staffed each is now, the drive's condition, the
// awake limit and the journey's gained and lost ticks. nil while nobody
// holds a post job and the drive and life support are unworn (a point), so a script that never meets
// them reads as before.
func vmPosts(wm *WorldManager) map[string]any {
	sh := wm.viewedShip()
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	holders := map[string]any{}
	for _, j := range []string{jobPilot, jobNavigator, jobSensors, jobEngineer, jobLifeSupport, jobGunner} {
		if n := workerai.JobHolders(lvl, sh.name(), j, nil); n > 0 {
			holders[j] = n
		}
	}
	if len(holders) == 0 && sh.rec.DriveWear == 0 && sh.airHeader() == "" {
		return nil
	}
	staff := map[string]any{}
	for j, v := range workerai.PostStaff(lvl, sh.name(), stationsCfg().CoverShare) { // a look that keeps nothing: the state changes no step
		if v > 0 {
			staff[j] = v
		}
	}
	out := map[string]any{"holders": holders, "staff": staff, "drive": math.Round(sh.driveCondition()*10) / 10,
		"air": math.Round(sh.airCondition()*10) / 10, "stale": sh.airStale(),
		"awake_limit": sh.awakeLimit()}
	if t := sh.transit(); t != nil {
		out["gained"], out["lost"], out["elapsed"], out["nav"] = t.Gained, t.Lost, t.Elapsed, t.Nav
	}
	return out
}

// vmLost is the ship in view coming apart, the wrecks that were the
// player's, and the notice up; nil with none of these.
func vmLost(wm *WorldManager) map[string]any {
	if wm == nil || wm.Campaign == nil {
		return nil
	}
	out := map[string]any{}
	if r := wm.viewedShip().record(); r != nil && r.Apart > 0 {
		out["apart"], out["podless"] = r.Apart, len(wm.viewedShip().podless)
	}
	if lost := wm.Campaign.LostShips(); len(lost) > 0 {
		var w []any
		for _, s := range lost {
			w = append(w, map[string]any{"id": s.ID, "title": s.Title, "asleep": s.Asleep, "location_id": s.LocationID})
		}
		out["wrecks"] = w
	}
	if len(wm.notices) > 0 {
		out["notice"] = wm.notices[0].title
		out["lines"] = strings.Join(wm.notices[0].lines, " ")
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// vmGuns is the guns of the ship in view, the ship alongside and what the
// guns have done to it; nil with no gun aboard.
func vmGuns(wm *WorldManager) map[string]any {
	sh := wm.viewedShip()
	if len(sh.guns()) == 0 {
		return nil
	}
	states := []any{}
	for _, g := range wm.gunStates(sh) {
		states = append(states, g.State)
	}
	out := map[string]any{"guns": states, "firing": sh.firing(), "munitions": sh.munitions(), "alongside": nil}
	if rec, _, _ := wm.alongside(sh); rec != nil {
		out["alongside"], out["hull"], out["hits"], out["holes"] = rec.ID, rec.HullLeft(), rec.Hits, rec.Holes
		if rec.HullPast > 0 || rec.Wreck {
			out["past"], out["wreck"] = rec.HullPast, rec.Wreck // being finished (ship_finish.go)
		}
	}
	if _, _, _, why := wm.gunTarget(sh); why != "" {
		out["why"] = why
	}
	if f := wm.Campaign.Fight; f != nil && f.ShipID == sh.rec.ID {
		suited := 0
		for _, e := range sh.colonists() {
			if workerai.WornEnviro(e) == 4 {
				suited++
			}
		}
		out["fight"] = map[string]any{"on": f.On(), "ended": f.Ended, "ticks": f.Ticks, "shots": f.Shots, "class": f.Class,
			"aim": f.Aim, "gunners": workerai.WorkingAs(sh.level(), sh.name(), jobGunner), "bridge_called": len(sh.bridgeCalled),
			"breaking": f.Breaking > 0, "clearing": f.Clearing, "suited": suited, "own_hull": sh.rec.HullLeft(), "own_holes": len(sh.breaches())}
	}
	if e := wm.Campaign.Fight; e != nil && e.ShipID == sh.rec.ID && wm.Campaign.ShipByID(e.EnemyID) != nil {
		ft := out["fight"].(map[string]any)
		her := wm.Campaign.ShipByID(e.EnemyID)
		ft["her_guns"], ft["her_engines"] = her.HerGunsLeft(len(e.Load)), her.HerEngines()
	}
	if sh.damaged() {
		n, _ := sh.gunsOut()
		out["damage"] = map[string]any{"drive": sh.rec.DriveHurt, "air": sh.rec.AirHurt, "shield": sh.rec.ShieldHurt,
			"guns": len(sh.rec.GunHurt), "guns_out": n, "mending": sh.mendCalled != nil || sh.staffOf(jobEngineer) > 0}
	}
	return out
}

// vmJourney is the "journey" debug command.
func vmJourney(wm *WorldManager, rest string) (string, error) {
	f := strings.Fields(rest)
	if wm == nil || len(f) == 0 || f[0] != campaign.ModeRegular && f[0] != campaign.ModeFTL {
		return "", fmt.Errorf("usage: journey regular|ftl [location id]")
	}
	c, sh := wm.Campaign, wm.viewedShip()
	to := ""
	if len(f) > 1 {
		to = f[1]
	} else {
		best := 1 << 30
		ids := make([]string, 0, len(c.Locations))
		for id := range c.Locations {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			loc := c.Locations[id]
			if id == sh.rec.LocationID || loc.Kind == campaign.GateKind || loc.Kind == campaign.AdriftKind || loc.Kind == campaign.DriftKind || loc.Kind == campaign.EncounterKind {
				continue
			}
			p := c.Plan(sh.rec, id, f[0])
			if p.Mode == f[0] && p.Days > 0 && p.Fuel < best {
				to, best = id, p.Fuel
			}
		}
	}
	if to == "" {
		return "", fmt.Errorf("no place to go")
	}
	if err := wm.BeginJourney(to, f[0]); err != nil {
		return "", err
	}
	return fmt.Sprintf("under way to %s (%s)", to, f[0]), nil
}
