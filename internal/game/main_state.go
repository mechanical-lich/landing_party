package game

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mechanical-lich/landing_party/internal/director"
	"github.com/mechanical-lich/landing_party/internal/sitescript"

	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/audio"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/effect"
	"github.com/mechanical-lich/landing_party/internal/eventsystem"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/game/listeners"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/objective"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/systems"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/view"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlentity"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlsystems"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlworld"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/event"
	"github.com/mechanical-lich/mlge/input"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/resource"
	"github.com/mechanical-lich/mlge/state"
	"github.com/mechanical-lich/mlge/task"
	"github.com/mechanical-lich/mlge/ui/minui"
)

type SettlementConfig struct {
	Name            string
	ScenarioID      string
	MapID           string // "" = random map
	Seed            int64  // 0 = pick a random seed at generation time
	LightingMode    string // "" = use scenario default
	LightingAmbient int    // only used when LightingMode == "fixed"

	// Campaign integration: when PartyEntities is non-empty, newGame beams
	// those colonists in at the plaza instead of spawning the default squad.
	PartyEntities []*world.SaveEntity
	ColonyName    string // settlement name to reuse across the campaign
	// CampaignMode suppresses the legacy 5-colonist auto-spawn; colonists
	// arrive only via the landing-party beam-down.
	CampaignMode bool

	// SiteFeatures are the site history's evidence, appended after the map's
	// and the scenario's features; SiteOrigins are its rolled origin tiles by
	// event ID, resolved once during the build; SiteChapter is the chapter
	// event, whose origin is the "origin" anchor. Filled by buildParked.
	SiteFeatures []mapdef.FeatureBlock
	SiteOrigins  map[string][2]int
	SiteChapter  string
	// SiteKeepOut is each origin's keep-out from the landing reserve by event
	// ID (see generation.ResolveOriginsKeepOut).
	SiteKeepOut map[string]int
	// SiteFlags are the history's lore flags (origin_event, origin_civ,
	// has_wreck, has_reactor, population), set on the level before setup
	// scripts run, alongside the resolved origin_x/y/z.
	SiteFlags map[string]any
	// SiteStation is a station site's plan (history.SiteEvidence.Station)
	// for the station primer, and SiteOriginModules each origin's module.
	SiteStation       *generation.StationPlan
	SiteOriginModules map[string]string
}

type MainState struct {
	// matureUnit and matureInto are the unit and type a Mature choice in the
	// unit modal armed the pod placement for (CursorModeMature).
	matureUnit *ecs.Entity
	matureInto string

	level *world.Level
	// shipGone: the ship whose deck this is is no longer the player's
	// (ship_removed.go): on screen, it goes to the dashboard.
	shipGone bool
	// deckAir is the air kept of a deck the player boarded (air.go).
	deckAir deckAir
	// lore records live history for this level (see loreRecorder).
	lore *loreRecorder
	// camera is the single source of truth for the on-screen world view: the
	// visible tile rect, displayed z, and (zoomable) tile/sprite pixel sizes.
	// All world→screen / screen→world math and framing goes through it.
	camera view.Camera
	// viewport is the camera's view rect, snapshotted each Draw and consumed next
	// frame by FOV clearing and positional audio.
	viewport view.Viewport
	// wheelActive is true while a scroll gesture is in progress. The wheel fires an
	// event every frame its delta changes, so one gesture is a burst with a
	// decaying momentum tail (and often an inertial rebound the opposite way). We
	// zoom once on the leading edge and ignore the rest until the wheel rests.
	wheelActive   bool
	CursorMode    gui.CursorModeType
	guiManager    *gui.GUIManager
	systemManager *ecs.SystemManager
	// bgSystemManager mirrors systemManager minus the render-only systems, used
	// to tick this level in the background (e.g. The Ship while you're planetside).
	bgSystemManager *ecs.SystemManager
	// fovSystem is held so the current viewport can be handed to it each frame for
	// bounding the Visible clear (it no longer reads a copy off Level).
	fovSystem *systems.FOVSystem
	gm        *GameMaster
	// locationID is the campaign location this level belongs to, "" for The Ship.
	locationID string
	// director runs this settlement in observer mode (director_orders.go).
	director *director.Director
	// factionDirectors run this level's faction settlements, by settlement
	// name (faction_settlement.go).
	factionDirectors map[string]*director.Director
	// colonistsDied counts this level's colonists who died on it (stats).
	colonistsDied int
	// builtHere counts structures the colony finished on this level (stats).
	builtHere map[string]int
	// pauseReason says who set Paused when it wasn't Space; see pauseIndicatorText.
	pauseReason string
	// scenario is this level's own scenario, set at generation or load; nil for
	// levels without one (The Ship). Not scenario.Active, which follows the orbit.
	scenario         *scenario.Scenario
	selectedEntity   *ecs.Entity
	Paused           bool
	MainSettlement   *settlement.Settlement
	op               *ebiten.DrawImageOptions
	initiativeSystem *rlsystems.InitiativeSystem
	cleanUpSystem    *rlsystems.CleanUpSystem
	worldImage       *ebiten.Image
	buildMode        string
	tick             int
	day              int
	lastDay          int
	// speed is the world's ticks a frame without a campaign (the sandbox);
	// a campaign keeps it on its WorldManager (speed.go).
	speed int
	// frames counts Update calls: the HUD's periodic refresh runs by frames,
	// not ticks, since a frame may run several ticks (speed.go).
	frames int
	// clockTick is the tick advanceClock last ran on: a fast-forwarded
	// frame may call it more than once a tick (journey.go).
	clockTick int
	// familyDay is the star date + 1 the families on this level were last
	// stepped (colonist lives, stage 4).
	familyDay     int
	mouseDragging bool
	lastDragTileX int
	lastDragTileY int
	// marquee is the KeeperRL-style rectangle drag-select for Dig/Mine: press to
	// anchor a corner, drag to the opposite corner, release to queue a task on
	// every eligible tile in the box. A plain click is just a 1x1 marquee.
	marqueeActive  bool
	marqueeStartX  int
	marqueeStartY  int
	marqueeEndX    int
	marqueeEndY    int
	hoverTileX     int
	hoverTileY     int
	hoverActive    bool
	hoverHasEntity bool // an entity (not just a tile) is under the cursor
	settlementCfg  SettlementConfig

	// spawnHour is the campaign hour of the last spawnables check and
	// spawnCols each biome's columns (spawnables.go).
	spawnHour        int
	penMoodHour      int // the clock hour the kept mood was last given (pens.go)
	spawnCols        map[string][][2]int
	done             bool
	next             state.StateInterface
	mapModal         *MapModal
	cheatModal       *CheatModal
	storageInspector *StorageInspectorModal
	// inspector is the read-only entity inspector (entity_inspector.go),
	// made on first use.
	inspector *entityInspector
	// contextTitle and contextBody are the HUD context hint last set
	// (SetContext), for the vmtest state.
	contextTitle, contextBody string
	// hoverNote is what the hovered tile adds to an order's hint while the
	// hover is worked out (radiationHoverNote), "" otherwise.
	hoverNote string
	// cursorTools dispatches the modal cursor modes (Relocate/Store/Drop/Pickup);
	// each tool owns its pending selection state. The named fields expose the
	// public entry points (Begin/Request) the storage inspector and colonist
	// modal call into.
	cursorTools       map[gui.CursorModeType]cursorTool
	relocateTool      *relocateTool
	storeTool         *storeTool
	dropTool          *dropTool
	pickupTool        *pickupTool
	catchTool         *catchTool
	smallMap          *SmallMapWidget
	followEntity      *ecs.Entity
	rogueEntity       *ecs.Entity
	rogueMoveTargetX  int
	rogueMoveTargetY  int
	rogueMoveTargetZ  int
	rogueMoveActive   bool
	rogueAutoMoveTick int
	roguePath         [][2]int
	campaign          *campaign.Campaign
	wm                *WorldManager
	// observerReveal: RevealAll was set for observer mode (view.go).
	observerReveal bool
	// panelStructure is the structure whose panel is open (structure_panel.go);
	// panelWorld, that the open panel is the world's (interface.world_panel).
	panelStructure *ecs.Entity
	// panelGuns: the open panel is the guns' (gun_panel.go), gunPanelShown
	// what it says.
	panelGuns     bool
	gunPanelShown gui.PanelView
	// takenApartSeen is workerai.TakenApart when last looked (noticeTakenApart).
	takenApartSeen int
	panelWorld     bool
	dashboardBtn   *minui.Button
	// ffBtn is a journey's fast forward (FTL plan, stage 2), left of the
	// dashboard button while the ship is in transit.
	ffBtn *minui.Button
	// forceQuestEval requests an immediate quest re-check next Update (set when
	// a quest target dies) so completion isn't delayed by the periodic tick —
	// important in Rogue mode where ticks only advance per player action.
	forceQuestEval bool

	// saveNamesLoaded/saveNamesDirty gate the HUD save-list refresh so it reads
	// the saves dir once and then only after a save, not every refreshHUD.
	saveNamesLoaded bool
	saveNamesDirty  bool
}

const (
	dashboardBtnW = 120
	dashboardBtnH = 26
)

// sharedListenersOnce guards process-wide singleton listeners against being
// re-registered on every campaign level swap.
var sharedListenersOnce sync.Once

// teardown unregisters this MainState's per-instance listeners so a swapped-out
// or parked level's state no longer receives input/gui events.
func (s *MainState) teardown() {
	event.GetQueuedInstance().UnregisterListenerFromAll(s)
}

// reattach re-registers listeners for a parked MainState being resumed.
func (s *MainState) reattach() {
	s.registerListeners()
}

// registerListeners wires this MainState to the input/gui event types it
// handles. Split out so a parked location can be re-attached on Resume.
func (s *MainState) registerListeners() {
	eq := event.GetQueuedInstance()
	eq.RegisterListener(s, input.MouseClickEventType)
	eq.RegisterListener(s, input.MouseReleasedEventType)
	eq.RegisterListener(s, input.KeyPressEventType)
	eq.RegisterListener(s, input.MouseWheelEventType)
	eq.RegisterListener(s, gui.BuildOptionChangedEventType)
	eq.RegisterListener(s, gui.CursorModeChangedEventType)
	eq.RegisterListener(s, gui.MainMenuEventType)
	eq.RegisterListener(s, gui.SaveGameEventType)
	eq.RegisterListener(s, gui.LoadGameEventType)
	eq.RegisterListener(s, gui.CraftRequestedEventType)
	eq.RegisterListener(s, gui.StationClickedEventType)
	eq.RegisterListener(s, gui.ResearchStationClickedEventType)
	eq.RegisterListener(s, gui.ResearchRequestedEventType)
	eq.RegisterListener(s, gui.ColonistSelectedEventType)
	eq.RegisterListener(s, gui.EquipItemRequestedEventType)
	eq.RegisterListener(s, gui.UnequipItemRequestedEventType)
	eq.RegisterListener(s, gui.OutfitRequestedEventType)
	eq.RegisterListener(s, gui.SetTaskFilterEventType)
	eq.RegisterListener(s, gui.DropOffRequestedEventType)
	eq.RegisterListener(s, gui.PickupRequestedEventType)
	eq.RegisterListener(s, gui.SetSelfDefendEventType)
	eq.RegisterListener(s, gui.EnterRogueModeEventType)
	eq.RegisterListener(s, gui.UnitActionEventType)
	eq.RegisterListener(s, gui.ExitRogueModeEventType)
	eq.RegisterListener(s, gui.StructurePanelActionEventType)
	eq.RegisterListener(s, gui.StructurePanelToggleEventType)
}

// registerLevelListeners wires the simulation listeners onto THIS level's own
// event bus (not the global one), so each planet handles its own kills,
// structures, and research independently — the basis for background simulation.
// Called once when the level is associated with the MainState; the level bus is
// never torn down on park, so a parked planet keeps handling its own events.
// Must run after s.level is set. (MessageListener stays global; the listener-less
// EntityDied/ItemStored are omitted.)
func (s *MainState) registerLevelListeners() {
	if s.level == nil || s.level.Events == nil {
		return
	}
	ev := s.level.Events
	ev.RegisterListener(s, eventsystem.ResearchDone)   // state: unlock tech
	ev.RegisterListener(s, eventsystem.StructureBuilt) // stats: builtHere
	ev.RegisterListener(&listeners.KillListener{Post: s.present}, eventsystem.EntityKilled)
	ev.RegisterListener(&listeners.StructureListener{Post: s.present}, eventsystem.StructureBuilt)
	ev.RegisterListener(&listeners.ResearchListener{Post: s.present}, eventsystem.ResearchDone)
	ev.RegisterListener(s, eventsystem.EntityDamaged) // away-planet alerts
	s.lore = newLoreRecorder(s)
	ev.RegisterListener(s.lore, eventsystem.EntityDamaged) // death causes
}

// present shows a line from this level's simulation: in the message log if the level
// is in view, as a notification if it's ticking in the background.
func (s *MainState) present(line string) {
	if s.wm != nil && s.level.Background {
		s.wm.notify(s, line)
		return
	}
	message.AddMessage(line)
}

func newMainStateBase(cfg SettlementConfig) (*MainState, error) {
	gcfg := config.Global()
	s := &MainState{
		CursorMode:      gui.CursorModeDefault,
		systemManager:   &ecs.SystemManager{},
		bgSystemManager: &ecs.SystemManager{},
		op:              &ebiten.DrawImageOptions{},
		// Camera X/Y/Z start at 0; newGame / newMainStateFromLevel frame it on the
		// spawn once the level exists. Tile/sprite/canvas sizes come from config.
		camera: view.Camera{
			TileW: gcfg.TileSizeW, TileH: gcfg.TileSizeH,
			SpriteW: gcfg.SpriteSizeW, SpriteH: gcfg.SpriteSizeH,
			CanvasW: gcfg.WorldWidth, CanvasH: gcfg.WorldHeight,
		},
		settlementCfg: cfg,
		buildMode:     "hull_wall",
	}
	s.initCursorTools()

	// addLogic registers a system on both the live and background managers;
	// addRender only on the live one (render-only systems are skipped when
	// ticking a level in the background). Shared instances so stateful systems
	// keep one state.
	addLogic := func(sys ecs.SystemInterface) {
		s.systemManager.AddSystem(sys)
		s.bgSystemManager.AddSystem(sys)
	}
	addRender := func(sys ecs.SystemInterface) { s.systemManager.AddSystem(sys) }

	s.initiativeSystem = &rlsystems.InitiativeSystem{
		Speed: 1,
		OnEntityTurn: func(entity *ecs.Entity) {
			if entity.HasComponent(components.Appearance) {
				ac := entity.GetComponent(components.Appearance).(*components.AppearanceComponent)
				ac.Bounce = !ac.Bounce
			}
		},
	}
	addLogic(tileInitiative{s.initiativeSystem})

	s.cleanUpSystem = &rlsystems.CleanUpSystem{
		OnEntityDead: func(levelInterface rlworld.LevelInterface, entity *ecs.Entity) {
			level := levelInterface.(*world.Level)
			// Death cry: entity's own "death" sound (or the generic scream clip),
			// played positionally at the corpse.
			if entity.HasComponent(rlcomponents.Position) {
				dpc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
				deathClip := components.ResolveSound(entity, components.SoundDeath)
				level.EmitSoundClip(dpc.GetX(), dpc.GetY(), dpc.GetZ(), 8, world.SoundTagScream, deathClip, entity)
			}
			if s.lore != nil {
				s.lore.recordDeath(entity)
			}
			if entity.HasComponents(components.Worker, components.Settlement) &&
				entity.GetComponent(components.Settlement).(*components.SettlementComponent).Name == s.colonyName() {
				s.colonistsDied++
			}
			if s.campaign != nil && entity.HasComponent(components.QuestTarget) {
				qt := entity.GetComponent(components.QuestTarget).(*components.QuestTargetComponent)
				s.campaign.MarkTargetKilled(qt.QuestID)
				s.forceQuestEval = true
			}
			if entity.HasComponent(components.Worker) {
				wc := entity.GetComponent(components.Worker).(*components.WorkerComponent)
				if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
					workerai.StopTask(wc.CurrentTask) // a death: back to the queue
					wc.CurrentTask = nil
				}
			}
			if !entity.HasComponent(components.Choppable) {
				grantKillDrops(level, entity) // the hive's corpses as biomass
			}
			plantWallFell(level, entity) // a hive's plant wall leaves its stump
			leaveGathered(level, entity) // a foraged plant leaves its stump or picked look
			turretFell(level, entity)    // a derelict's turret leaves Fallen Plating (cursor_tool_take_apart.go)
			if entity.HasComponent(components.Storage) {
				pocketDoorLost(level, entity) // a grey locker: its slice to the others, or the spill
			}
			if entity.HasComponent(rlcomponents.Inventory) && entity.HasComponent(rlcomponents.Position) {
				// Rare intact gear (greyish_plan.md, GearDrop): only items
				// carrying a chance roll; everything else is lost as before.
				gp := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
				if s.ownBody(entity) {
					// One of the player's: everything they carried stays
					// where they fell, to be gathered (gear_drop.go).
					dropCarried(level, entity)
				} else if hasGearDrop(entity) {
					dropSurvivingGear(level, entity, findAdjacentWorker(level, s.colonyName(), gp.GetX(), gp.GetY(), gp.GetZ()))
				}
			}
			if entity.HasComponent(components.Drops) {
				dropsC := entity.GetComponent(components.Drops).(*components.DropsComponent)
				pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
				killer := findAdjacentWorker(level, s.colonyName(), pc.GetX(), pc.GetY(), pc.GetZ())
				isChoppable := entity.HasComponent(components.Choppable)
				for _, drop := range dropsC.Items {
					dropEntity, err := factory.Create(drop, pc.GetX(), pc.GetY(), pc.GetZ())
					if err != nil {
						continue
					}
					if entity.Blueprint == campaign.DriveWreckBlueprint && killer != nil && killer.HasComponent(rlcomponents.Inventory) {
						killer.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).AddItem(dropEntity)
						// The drive's part (the damaged opening) goes to the
						// one who freed it: a landing with no container still
						// carries it home.
						message.PostMessage("Orders", colonistName(killer)+" frees the drive part from the wreckage.") // DRAFT
						continue
					}
					if isChoppable {
						// Harvested resources drop to ground and get a Retrieve task
						// so dedicated haulers can collect them.
						level.AddEntity(dropEntity)
						if killer != nil && killer.HasComponent(components.Settlement) {
							sc := killer.GetComponent(components.Settlement).(*components.SettlementComponent)
							if ms, ok := settlement.Settlements[sc.Name]; ok {
								ms.Tasks.AddTask(&task.Task{
									X: pc.GetX(), Y: pc.GetY(), Z: pc.GetZ(),
									Action:  task_requests.RetrieveAction,
									Data:    task_requests.RetrieveRequest{Item: dropEntity},
									Created: task.Now(),
								})
							}
						}
					} else {
						// Combat drops go straight to the adjacent killer's bag
						// so they can auto-equip useful gear immediately.
						if killer != nil && killer.HasComponent(rlcomponents.Inventory) {
							inv := killer.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
							inv.AddItem(dropEntity)
						} else {
							level.AddEntity(dropEntity)
						}
					}
				}
				if !isChoppable && killer != nil && killer.HasComponent(rlcomponents.Inventory) {
					inv := killer.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
					inv.EquipAllBest()
				}
			}
		},
	}

	aiSystem := rlsystems.NewAISystem()
	aiSystem.GetPath = func(levelInterface rlworld.LevelInterface, from, to rlworld.TileInterface, reuse []int) []int {
		return fspath.GetPossiblePath(levelInterface.(*world.Level), from.(*world.Tile), to.(*world.Tile), reuse)
	}
	addLogic(aiSystem)
	addLogic(&systems.HearingSystem{})
	addLogic(&systems.VisionSystem{})
	addLogic(&systems.SmellSystem{})
	addLogic(systems.NewFactionAISystem())
	addLogic(&systems.ScriptedAISystem{})
	// ScentSystem runs after the AI systems so passive emission happens
	// at the entity's new tile (post-move). UpdateSystem (decay+diffuse)
	// still runs at the start of stepWorld regardless of registration order.
	addLogic(&systems.ScentSystem{})
	addRender(&systems.EmoteSystem{})
	addLogic(&systems.NeedsSystem{})
	addLogic(&systems.WorkerSystem{})
	addLogic(&systems.PrisonerSystem{})
	addLogic(&systems.RadiationSystem{})
	addLogic(&systems.AirSystem{}) // the harm of a room without air aboard (ship stations stage 2b)
	addRender(&systems.LightingSystem{})
	// FOVSystem is a light AI dependency, not purely render: findBed picks the
	// nearest *visible* bed, so background colonists need FOV to discover beds.
	s.fovSystem = &systems.FOVSystem{}
	addLogic(s.fovSystem)
	addLogic(&rlsystems.DoorSystem{AppearanceType: components.Appearance})
	addLogic(&systems.FactionDoorSystem{})
	addLogic(&systems.StationPowerSystem{})
	addLogic(&systems.KeyDoorSystem{}) // the player's people's faction
	addLogic(&systems.ScriptSystem{})
	addLogic(&rlsystems.StatusConditionSystem{})

	// MessageListener feeds the global player log (driven by message.PostMessage,
	// a separate global system), so it's registered once for the process. The
	// simulation listeners (kills, structures, research) moved to each level's
	// own event bus — see registerLevelListeners and
	// docs/developer/background_simulation.md.
	sharedListenersOnce.Do(func() {
		event.GetQueuedInstance().RegisterListener(&listeners.MessageListener{}, message.MessageEventType)
	})

	s.registerListeners()

	// Sit just left of the minimap's "Follow" button, top-aligned with it.
	s.dashboardBtn = minui.NewButton("dashboard_btn", "Dashboard")
	followBtnX := (config.Global().ScreenWidth - smallMapSize - smallMapMargin) - followBtnW - 2
	s.dashboardBtn.SetPosition(followBtnX-dashboardBtnW-6, smallMapMargin)
	s.dashboardBtn.SetSize(dashboardBtnW, dashboardBtnH)
	s.dashboardBtn.OnClick = func() { s.openDashboard() }
	s.ffBtn = minui.NewButton("ff_btn", "Fast forward") // DRAFT
	s.ffBtn.SetPosition(followBtnX-2*dashboardBtnW-12, smallMapMargin)
	s.ffBtn.SetSize(dashboardBtnW, dashboardBtnH)
	s.ffBtn.OnClick = func() {
		if s.wm != nil {
			s.wm.SetFastForward(!s.wm.fastForward)
		}
	}

	return s, nil
}

func newMainStateFromLevel(level *world.Level, cfg SettlementConfig) (*MainState, error) {
	s, err := newMainStateBase(cfg)
	if err != nil {
		return nil, err
	}
	s.level = level
	s.registerLevelListeners()
	s.guiManager = gui.NewGUIManager()
	s.applyDoctrine()
	s.mapModal = newMapModal(level, s.colonyName)
	s.refreshResourceScanner()
	s.cheatModal = newCheatModal(s)
	s.smallMap = newSmallMapWidget(level, s.mapModal.mm)
	s.smallMap.OnClick = func() { s.mapModal.Open(s.camera.Z, s.camera.X, s.camera.Y) }
	s.smallMap.OnFollowClick = func() { s.toggleFollowMode() }
	s.mapModal.OnTileDoubleClick = func(x, y, z int) {
		s.camera.CenterOn(x, y, z)
	}
	s.guiManager.SetDetailsTopOffset(smallMapSize + smallMapMargin*2)
	s.gm = &GameMaster{}
	s.gm.Init(level)
	s.gm.player = s.colonyName

	s.camera.Z = level.SurfaceZ
	x, y := s.gm.GetFreeSpaceAtZ(s.camera.Z)
	if x != -1 {
		s.camera.CenterOn(x, y, s.camera.Z)
	}
	if cfg.Name != "" {
		if ms, ok := settlement.Settlements[cfg.Name]; ok {
			s.MainSettlement = ms
		}
	}
	if len(scenario.AllEnabled()) > 0 {
		if cfg.ScenarioID != "" {
			s.scenario = scenario.ByID(cfg.ScenarioID)
		}
		s.applyScenarioLighting(level)
	}
	return s, nil
}

func NewMainState(cfg SettlementConfig) (*MainState, error) {
	s, err := newMainStateBase(cfg)
	if err != nil {
		return nil, err
	}
	s.newGame()
	return s, nil
}

// colonyName is the settlement this level's own workers belong to: the location's
// colony, or the ship's settlement on The Ship.
func (s *MainState) colonyName() string {
	if s.MainSettlement != nil {
		return s.MainSettlement.Name
	}
	if s.settlementCfg.ColonyName != "" {
		return s.settlementCfg.ColonyName
	}
	return s.settlementCfg.Name
}

// campaignTechs reports whether the player's techs live on the campaign (a
// ship campaign: the colony's, on every planet). A spreading race's run keeps
// each presence's on its own settlement, as a rival's are (phase F step 1),
// and a skirmish its settlement's.
func (s *MainState) campaignTechs() bool {
	return s.campaign != nil && !s.campaign.SpreadRun()
}

// knownTechs returns the campaign's tech list if in campaign mode, else the settlement's.
func (s *MainState) knownTechs() []string {
	if s.campaignTechs() {
		return s.campaign.KnownTechs()
	}
	if s.MainSettlement != nil {
		return s.MainSettlement.KnownTechs
	}
	return nil
}

// hasTech reports whether the given tech key has been researched.
func (s *MainState) hasTech(key string) bool {
	if s.campaignTechs() {
		return s.campaign.HasTech(key)
	}
	if s.MainSettlement != nil {
		return s.MainSettlement.HasTech(key)
	}
	return false
}

// refreshResourceScanner syncs the minimap's resource reveal to the current
// research state. Safe to call at any time (no-op if the map isn't built yet);
// the campaign field is assigned after construction, so this must run again once
// the campaign is wired and whenever research completes.
func (s *MainState) refreshResourceScanner() {
	if s.mapModal != nil {
		s.mapModal.mm.SetRevealResources(s.hasTech(techResourceScanner))
	}
}

// unlockTech records a tech as researched in the appropriate store.
func (s *MainState) unlockTech(key string) {
	if s.campaignTechs() {
		s.campaign.UnlockTech(key)
		return
	}
	if s.MainSettlement != nil {
		s.MainSettlement.UnlockTech(key)
	}
}

// findAdjacentWorker returns the first colony worker within one tile of (x,y,z),
// else (phase D) the first worker of any other settlement there: a rival
// colonist who chops a tree or kills a critter collects what drops, as the
// player's do, for its own settlement.
func findAdjacentWorker(level *world.Level, colony string, x, y, z int) *ecs.Entity {
	var other *ecs.Entity
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			for _, e := range level.Entities {
				if e == nil || !e.HasComponents(components.Worker, components.Settlement) || e.HasComponent(rlcomponents.Dead) {
					continue
				}
				pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
				if pc.GetX() != x+dx || pc.GetY() != y+dy || pc.GetZ() != z {
					continue
				}
				if components.IsColonyWorker(e, colony) {
					return e
				}
				if other == nil {
					other = e
				}
			}
		}
	}
	return other
}

func (s *MainState) newGame() {
	// Resolve the seed; persist it so saves/regeneration reproduce the map.
	seed := s.settlementCfg.Seed
	if seed == 0 {
		seed = time.Now().UnixNano()
		s.settlementCfg.Seed = seed
	}

	// Resolve the map definition (the terrain recipe). The map — not the
	// scenario — drives terrain generation.
	var md *mapdef.MapDef
	if s.settlementCfg.MapID != "" {
		md = mapdef.ByID(s.settlementCfg.MapID)
	}
	if md == nil {
		md = mapdef.Random()
	}
	mapID := ""
	if md != nil {
		mapID = md.ID
		s.settlementCfg.MapID = mapID
	}

	// Dimensions come from the map definition's Size block, rolled with the
	// location's seed so re-generation reproduces the same size. The loader
	// rejects any map JSON missing a valid size, so md is always non-nil here
	// with a positive range.
	mapW, mapH, mapZ := md.Size.Roll(seed)

	// Select a scenario compatible with the chosen map.
	compatible := scenario.ForMap(mapID)
	var activeScenario *scenario.Scenario
	if s.settlementCfg.ScenarioID != "" {
		for i := range compatible {
			if compatible[i].ID == s.settlementCfg.ScenarioID {
				activeScenario = scenario.ByID(s.settlementCfg.ScenarioID)
				break
			}
		}
		if activeScenario == nil {
			log.Printf("scenario %q not compatible with map %q, picking a compatible one",
				s.settlementCfg.ScenarioID, mapID)
		}
	}
	if activeScenario == nil && len(compatible) > 0 {
		activeScenario = scenario.ByID(compatible[rand.Intn(len(compatible))].ID)
	}
	if activeScenario != nil {
		s.settlementCfg.ScenarioID = activeScenario.ID
	}
	s.generate(md, activeScenario, mapW, mapH, mapZ, seed)
}

// generate builds this state's level from a resolved map definition and scenario
// (nil for none) at the given size, then sets up the settlement, setup scripts,
// and starting colonists. md must be non-nil. BuildWorld is the single terrain
// path; it returns a usable (if degraded) level even on partial failure.
func (s *MainState) generate(md *mapdef.MapDef, activeScenario *scenario.Scenario, mapW, mapH, mapZ int, seed int64) {
	s.scenario = activeScenario
	mapID := md.ID

	opts := generation.BuildWorldOptions{
		Width:               mapW,
		Height:              mapH,
		Depth:               mapZ,
		Seed:                seed,
		Terrain:             md.Terrain,
		TerrainParams:       md.TerrainParams,
		BiomeMapType:        md.BiomeMap.Type,
		BiomeMapScale:       md.BiomeMap.Scale,
		BiomeLatitudeWeight: md.BiomeMap.LatitudeWeight,
		BiomeIDs:            md.BiomeMap.Biomes,
		BiomeSingle:         md.BiomeMap.Single,
		ReferenceArea:       md.Size.MidArea(),
		SkipBiomeFeatures:   md.SkipBiomeFeatures,
	}
	// Three lists, in order: the map's, the scenario's, then the site
	// history's evidence. Generation knows nothing about history beyond the
	// origins it resolves for "at".
	blocks := append([]mapdef.FeatureBlock(nil), md.Features...)
	if activeScenario != nil {
		blocks = append(blocks, activeScenario.Features...)
	}
	blocks = append(blocks, s.settlementCfg.SiteFeatures...)
	for _, fb := range blocks {
		opts.Features = append(opts.Features, generation.FeatureSpec{
			Kind: fb.Kind, Count: fb.Count, CountMax: fb.CountMax, Biome: fb.Biome,
			InRegion: fb.InRegion, Jitter: fb.Jitter,
			MinZ: fb.MinZ, MaxZ: fb.MaxZ, Params: fb.Params, At: fb.At,
		})
	}
	if s.settlementCfg.SiteStation != nil {
		// The station primer lays the site's own plan.
		tp := make(map[string]any, len(md.TerrainParams)+1)
		for k, v := range md.TerrainParams {
			tp[k] = v
		}
		tp[generation.StationPlanParam] = s.settlementCfg.SiteStation.ToParam()
		opts.TerrainParams = tp
	}
	opts.OriginModules = s.settlementCfg.SiteOriginModules
	opts.Origins = s.settlementCfg.SiteOrigins
	opts.OriginKeepOut = s.settlementCfg.SiteKeepOut
	opts.ChapterEvent = s.settlementCfg.SiteChapter
	opts.Flags = s.settlementCfg.SiteFlags
	level, err := generation.BuildWorld(opts)
	if err != nil {
		log.Printf("BuildWorld %s: %v (using degraded level)", mapID, err)
	}
	if level == nil {
		// Only reachable if the rolled dimensions were invalid, which the map
		// loader's SizeBlock validation prevents. Guard anyway so a bad map
		// degrades to an empty world instead of nil-panicking below.
		level = world.NewLevel(mapW, mapH, mapZ)
	}
	s.level = level
	s.setLoreFlags()
	s.registerLevelListeners()
	s.guiManager = gui.NewGUIManager()
	s.applyDoctrine()
	s.mapModal = newMapModal(s.level, s.colonyName)
	s.refreshResourceScanner()
	s.cheatModal = newCheatModal(s)
	s.smallMap = newSmallMapWidget(s.level, s.mapModal.mm)
	s.smallMap.OnClick = func() { s.mapModal.Open(s.camera.Z, s.camera.X, s.camera.Y) }
	s.smallMap.OnFollowClick = func() { s.toggleFollowMode() }
	s.mapModal.OnTileDoubleClick = func(x, y, z int) {
		s.camera.CenterOn(x, y, z)
	}
	s.guiManager.SetDetailsTopOffset(smallMapSize + smallMapMargin*2)
	s.gm = &GameMaster{}
	s.gm.Init(s.level)
	s.gm.player = s.colonyName

	// Use the level's own surface Z (set by the primer — station maps put 0
	// there for the top floor, planet maps put it at the regolith surface).
	// Initial plaza search — used for camera positioning and as the script
	// anchor. On asteroid maps the tiles are solid rock here; the setup script
	// will carve the room, so we re-search after the script for colonist spawn.
	x, y, startingZ := findStartingPlaza(s.level, s.level.SurfaceZ, 5)

	name := s.settlementCfg.ColonyName
	if name == "" {
		name = s.settlementCfg.Name
	}
	if name == "" {
		name = "Colony Alpha"
	}

	if x != -1 {
		// Position camera centred on the starting area.
		s.camera.CenterOn(x, y, startingZ)
		s.foundSettlement(name, x, y, startingZ)
	}

	if activeScenario != nil {
		s.applyScenarioLighting(s.level)
		if sc := activeScenario; len(sc.SetupScripts) > 0 {
			s.level.Flags["start_x"] = float64(x)
			s.level.Flags["start_y"] = float64(y)
			s.level.Flags["start_z"] = float64(startingZ)
			if s.MainSettlement != nil {
				s.level.Flags["settlement_name"] = name
			}
			s.level.Flags["colonist_faction"] = playerPeopleFaction(s.campaign)
			sitescript.RunSetup(sc.SetupScripts, s.level, seed)
		}
		if x != -1 {
			placeWildPatch(s.level, activeScenario, x, y, startingZ, seed)
		}
	}

	// Spawn colonists after the setup script so any carved rooms are in place.
	// Prefer the original plaza (where the camera and buildings are). Only
	// re-search if the original location is still not standable — this handles
	// asteroid scenarios where the script carves the room after the first search.
	spawnX, spawnY, spawnZ := x, y, startingZ
	if spawnX == -1 || !isStandable(s.level, spawnX, spawnY, spawnZ) {
		spawnX, spawnY, spawnZ = findStartingPlaza(s.level, startingZ, 5)
	}
	if spawnX != -1 && s.MainSettlement != nil {
		s.camera.CenterOn(spawnX, spawnY, spawnZ)
		if len(s.settlementCfg.PartyEntities) > 0 {
			beamPartyOntoLevel(s.level, s.settlementCfg.PartyEntities, name, spawnX, spawnY, spawnZ)
		} else if s.settlementCfg.CampaignMode {
			// Campaign: no auto-spawn — colonists beam down from the ship.
		} else {
			for i, bp := range crewBlueprints(s.campaign, 5) {
				if _, err := spawnCrewMember(s.level, bp, name, spawnX+i-2, spawnY, spawnZ); err != nil {
					log.Printf("spawn colonist: %v", err)
				}
			}
		}
	}
	// The abandoned station's shell and condition, as looks, once everything
	// the site sets up stands (derelicts_corruption_plan.md, stage 1).
	if md.Terrain == "station" {
		generation.DressStation(s.level, opts.TerrainParams, seed)
	}
	// A derelict's growths go down last, once nothing else of the site is
	// to be placed: in a campaign, buildParked lays them after the fixtures
	// and the factions.
	if !s.settlementCfg.CampaignMode {
		derelict.LayPending(s.level)
	}
	s.day = 0
	s.lastDay = 0
}

// spawnColonist creates a colony worker belonging to the named settlement.
func spawnColonist(level *world.Level, colony string, x, y, z int) (*ecs.Entity, error) {
	return spawnCrewMember(level, "colonist", colony, x, y, z)
}

// spawnCrewMember creates a worker of blueprint belonging to the named
// settlement.
func spawnCrewMember(level *world.Level, blueprint, colony string, x, y, z int) (*ecs.Entity, error) {
	colonist, err := factory.Create(blueprint, x, y, z)
	if err != nil {
		return nil, err
	}
	colonist.AddComponent(&components.SettlementComponent{Name: colony})
	colonist.AddComponent(&components.WorkerComponent{SelfDefend: true})
	level.AddEntity(colonist)
	return colonist, nil
}

func (s *MainState) applyScenarioLighting(level *world.Level) {
	// Player/config override wins. Otherwise fall back to this level's scenario,
	// if it has one. The Ship has none and supplies its own LightingMode.
	if s.settlementCfg.LightingMode != "" {
		level.LightMode = s.settlementCfg.LightingMode
		level.FixedAmbient = s.settlementCfg.LightingAmbient
	} else if s.scenario != nil {
		level.LightMode = s.scenario.Lighting.Mode
		level.FixedAmbient = s.scenario.Lighting.AmbientLevel
	}
	if level.LightMode == "" {
		level.LightMode = world.LightModedayNight
	}
	if level.LightMode == world.LightModedayNight {
		level.Hour = 8 // start at morning
	}
}

func (s *MainState) Update() state.StateInterface {
	fspath.ResetFrameCounter()
	if s.shipGone {
		s.leaveGoneShip()
		return s.next
	}
	tutorialFrameSite(s)
	audio.SetMusicState("field") // base state in-game; combat overrides it
	if s.wm != nil {
		s.adoptWorldPause()
		s.wm.host = s
		if t := s.wm.updatePopup(); t != nil {
			if s.rogueEntity != nil {
				s.exitRogueMode()
			}
			s.teardown()
			s.next = t
			s.done = true
			return s.next
		}
	}
	if !s.incidentUp() {
		s.handleInput()
	}
	s.guiManager.SetKnownTechs(s.knownTechs())
	// Blocking skips the HUD's whole GUI update, so only overlays the HUD does
	// not own block it. Its own modals (colonist, crafting, research, Esc menu)
	// already take the HUD's input exclusively, and must keep updating to be
	// used and closed.
	s.guiManager.SetInputBlocked(s.mapModal.Visible || s.cheatModal.Visible ||
		(s.storageInspector != nil && s.storageInspector.Visible) || s.inspectorUp() || s.incidentUp())
	s.guiManager.SetPauseIndicator(s.pauseIndicatorText())
	if !s.clockStopped() {
		s.guiManager.SetPauseIndicator(speedText(s.speedFactor())) // speed.go
	}
	s.guiManager.SetObserverIndicator(observerMode())
	s.syncObserverReveal()
	view := s.wm.viewLabel(s)
	if t := s.wm.apartLine(s.wm.shipOfState(s)); t != "" {
		if view != "" {
			view += "  ·  "
		}
		view += t // a ship of the player's coming apart (ship_lost.go)
	}
	if t := s.wm.transitLine(); t != "" {
		// A journey under way shows wherever the player is (journey.go).
		if view != "" {
			view += "  ·  "
		}
		view += t
	}
	s.guiManager.SetViewIndicator(view)
	// The way out of a viewed planet is back to the Star Map.
	switch {
	case shiplessRun():
		s.dashboardBtn.Text = "Star Map"
	case view != "" && observerMode():
		s.dashboardBtn.Text = "To Ship"
	default:
		s.dashboardBtn.Text = "Dashboard"
	}
	s.guiManager.Update()
	// In Rogue mode the controlled colonist died or was lost — exit cleanly.
	if s.rogueEntity != nil &&
		(!s.rogueEntity.HasComponent(rlcomponents.Position) || s.rogueEntity.HasComponent(rlcomponents.Dead)) {
		s.exitRogueMode()
	}
	// If following an entity (manual follow or Rogue mode), center camera on it.
	if s.followEntity != nil && (s.CursorMode == gui.CursorModeFollow || s.rogueEntity != nil) {
		if s.followEntity.HasComponent(rlcomponents.Position) && !s.followEntity.HasComponent(rlcomponents.Dead) {
			pc := s.followEntity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			s.camera.CenterOn(pc.GetX(), pc.GetY(), pc.GetZ())
		} else if s.rogueEntity == nil {
			s.cancelFollowMode()
		}
	}
	s.mapModal.SetCamera(s.camera)
	s.smallMap.SetCamera(s.camera)
	if !s.mapModal.Visible {
		s.smallMap.Update()
	}
	if s.wm != nil && !s.mapModal.Visible && !s.guiManager.GetInputFocused() {
		s.dashboardBtn.Update()
		if s.ffShown() {
			s.syncFFBtn()
			s.ffBtn.Update()
		}
	}
	s.mapModal.Update()
	s.cheatModal.Update()
	if s.storageInspector != nil {
		s.storageInspector.Update()
	}
	if s.inspector != nil {
		s.inspector.Update()
		if s.tick%30 == 0 {
			s.inspector.Refresh(s.campaign, s.level)
		}
	}
	s.noticeTakenApart() // panels holding a fixture taken apart (cursor_tool_take_apart.go)
	s.updateHovered()

	fps := ebiten.ActualFPS()
	tps := ebiten.ActualTPS()
	ebiten.SetWindowTitle(fmt.Sprintf("%s — %s Z:%d FPS:%.0f TPS:%.0f", config.Global().Title, s.titleClock(), s.camera.Z, fps, tps))

	// Hand the last-drawn viewport to FOV so it bounds this tick's Visible clear
	// (it no longer reads a copy off Level).
	s.fovSystem.Viewport = s.viewport

	// In Rogue mode the world is turn-based: it only advances when the player
	// commits an action (see advancePlayerTurn). Otherwise it runs in real time.
	if !s.clockStopped() && s.rogueEntity == nil && !s.shipGone {
		s.stepFrame()
	}
	if s.shipGone {
		s.leaveGoneShip()
		return s.next
	}
	if e := s.wm.takeEnd(); e != nil {
		s.teardown()
		s.next = e
		s.done = true
		return s.next
	}

	// Play positional audio for any in-world sounds the live level just emitted
	// (gated to the camera view). Reads only s.level, so background planets stay
	// silent.
	audio.PlayWorldSounds(s.level, s.viewport)

	if s.frames%10 == 0 {
		s.refreshGunPanel()
	}
	if s.frames++; s.frames%30 == 0 {
		s.purgeCompletedTasks()
		s.loreUpkeep()
		s.refreshHUD()
	}

	return s.next
}

// stepFrame runs one frame of the real-time world: at speed N, N ticks
// (speed.go) of this level, the campaign clock and the background worlds,
// stopping early when the clock stops (an incident) or the run ends; then a
// fast-forwarded journey's extra ticks. It returns the ticks of the speed
// it ran.
func (s *MainState) stepFrame() int {
	ran := 0
	for n := s.speedFactor(); ran < n && !s.clockStopped() && !s.wm.endPending() && !s.shipGone; ran++ {
		if ran > 0 {
			fspath.ResetFrameCounter() // each tick its own pathfinding budget
		}
		s.stepWorld()
		// Advance The Ship (and other background levels) alongside the live one.
		if s.wm != nil {
			s.wm.TickBackground(s)
		}
		s.tickChores()
	}
	// A fast-forwarded journey runs more of its days this frame.
	if s.wm != nil && ran > 0 {
		s.wm.fastForwardFrame(s, ran)
	}
	return ran
}

// tickChores are the live level's chores after each tick of a frame: the
// level's light clock, and every 30 ticks the quests' periodic check.
func (s *MainState) tickChores() {
	if s.tick%30 == 0 {
		s.evaluateQuests() // periodic catch-all; target kills resolve in stepWorld
	}
	s.advanceClock()
}

// adoptWorldPause turns the world pause into this level's own, so the Space toggle
// can release it. There is one clock: the pause follows the player between the
// dashboard and levels (openDashboard hands it back).
func (s *MainState) adoptWorldPause() {
	if s.wm.paused {
		s.wm.paused = false
		s.Paused = true
		s.pauseReason = s.wm.pauseReason
		s.wm.pauseReason = ""
	}
}

// incidentUp reports whether the incident popup holds the screen.
func (s *MainState) incidentUp() bool {
	return s.wm != nil && s.wm.PopupUp()
}

// clockStopped reports whether the world stands still on this level: paused by the
// player here, or the whole world clock stopped.
func (s *MainState) clockStopped() bool {
	return s.Paused || (s.wm != nil && s.wm.ClockStopped())
}

// pauseIndicatorText is the HUD marker for a stopped clock, "" while it runs. It
// follows clockStopped, so every cause of a stop shows.
func (s *MainState) pauseIndicatorText() string {
	switch {
	case !s.clockStopped():
		return ""
	case s.incidentUp():
		return "PAUSED - incident"
	case s.wm != nil && s.wm.paused:
		return pauseText(s.wm.pauseReason)
	}
	return pauseText(s.pauseReason)
}

func pauseText(reason string) string {
	if reason == "" {
		return "PAUSED"
	}
	return "PAUSED - " + reason
}

// dateLine is the HUD's date: the campaign's star date in a campaign (the same on
// every planet, however long one sat frozen), else this level's own day.
func (s *MainState) dateLine() string {
	if s.campaign != nil {
		return fmt.Sprintf("Star Date: %d", s.campaign.Day())
	}
	return fmt.Sprintf("Day: %d", s.day)
}

// titleClock is the window title's date and hour: the campaign's star date
// and the hour of its clock in a campaign (the same on every level; a level's
// own Hour is its lighting, which never moves on a fixed-light level such as
// the ship), else this level's own day and hour.
func (s *MainState) titleClock() string {
	if s.campaign != nil {
		return fmt.Sprintf("Star Date:%d Hour:%d Speed:x%d", s.campaign.Day(), campaignHour(s.campaign), s.speedFactor())
	}
	day, hour := s.day, 0
	if s.level != nil {
		day, hour = s.level.Day, s.level.Hour
	}
	return fmt.Sprintf("Day:%d Hour:%d Speed:x%d", day, hour, s.speedFactor())
}

// lightHourTicks is an hour of a level's own day and night: the planet's
// clock, independent of the people's day (day_length_plan.md, decision 3).
const lightHourTicks = 750

// advanceClock moves this level's hour and day on, every lightHourTicks.
func (s *MainState) advanceClock() {
	if s.tick%lightHourTicks != 0 || s.tick == 0 || s.level == nil || s.tick == s.clockTick {
		return
	}
	s.clockTick = s.tick
	if s.level.LightMode == world.LightModedayNight {
		s.level.NextHour()
	} else {
		// Still advance the day counter even without light changes
		s.level.Day++
	}
	if s.level.Day != s.lastDay {
		s.lastDay = s.level.Day
		s.day = s.level.Day
	}
}

func (s *MainState) Draw(screen *ebiten.Image) {
	if s.worldImage == nil {
		s.worldImage = ebiten.NewImage(config.Global().WorldWidth, config.Global().WorldHeight)
	}
	// Clear to black once per frame so never-seen tiles need no per-tile fill.
	s.worldImage.Fill(color.Black)

	// Snapshot the on-screen rect; Update (next frame) hands it to FOV clearing
	// and positional audio. Kept out of Level so the world model carries no view.
	s.viewport = s.camera.Viewport()
	world.EntityResource = s.entityResource // a station's look of the moment (looks.go)
	world.DrawLevel(s.level, s.worldImage, s.camera)
	world.EntityResource = nil
	world.DrawRadiationOverlay(s.level, s.worldImage, s.camera)

	s.drawYardColumns(s.worldImage) // a yard's outline on the decks over it (shipyard_outline.go)
	s.drawTasks(s.worldImage)
	s.drawBreachMarkers(s.worldImage) // hull breaches aboard, outlined (ship_alerts.go)
	drawStackLabels(s.worldImage, s.level, s.camera)
	s.drawAir(s.worldImage)     // rooms without air aboard (air_view.go)
	s.drawOpening(s.worldImage) // the damaged opening's dark structures aboard
	effect.GetEffectManager().Draw(s.worldImage, s.camera)
	screen.DrawImage(s.worldImage, nil)
	s.drawCursorLabel(screen)
	s.drawShipAlerts(screen) // under the HUD's modals and panels
	s.guiManager.Draw(screen)
	if !s.mapModal.Visible {
		s.smallMap.Draw(screen)
	}
	if s.wm != nil && !s.mapModal.Visible {
		s.dashboardBtn.Draw(screen)
		if s.ffShown() {
			s.syncFFBtn()
			s.ffBtn.Draw(screen)
		}
	}
	s.mapModal.Draw(screen)
	s.cheatModal.Draw(screen)
	if s.storageInspector != nil {
		s.storageInspector.Draw(screen)
	}
	if s.inspector != nil {
		s.inspector.Draw(screen)
	}
	tutorialDraw(screen)
	if s.wm != nil {
		s.wm.drawPopup(screen)
	}
}

func (s *MainState) Done() bool { return s.done }

func (s *MainState) HandleEvent(e event.EventData) error {
	if s.incidentUp() {
		switch e.(type) {
		case input.MouseClickEvent, input.KeyPressEvent, input.MouseWheelEvent:
			return nil // the popup has the input
		}
	}
	switch ev := e.(type) {
	case input.MouseClickEvent:
		s.asPlayerOrder(func() { s.handleMouseClick(ev) })
	case input.MouseReleasedEvent:
		if ev.Button == ebiten.MouseButtonLeft {
			s.mouseDragging = false
			if s.marqueeActive {
				s.asPlayerOrder(s.commitMarquee)
				s.marqueeActive = false
			}
		}
	case input.KeyPressEvent:
		s.asPlayerOrder(func() { s.handleKeyPress(ev) })
	case input.MouseWheelEvent:
		s.handleMouseWheel(ev)
	case gui.BuildOptionChangedEvent:
		s.buildMode = ev.Option
		if s.buildMode == "" {
			s.buildMode = "hull_wall"
		}
	case gui.CursorModeChangedEvent:
		if ev.Mode == gui.CursorModeTakeOver {
			// Not a mode: the world's take-over panel, the cursor unchanged.
			s.openWorldPanel()
			event.GetQueuedInstance().QueueEvent(gui.CursorModeChangedEvent{Mode: gui.CursorModeDefault})
			break
		}
		if s.CursorMode == gui.CursorModeFollow {
			s.cancelFollowMode()
		}
		// Leave the old modal tool (unless re-entering the same mode) and enter
		// the new one. Each tool clears its own pending state + context.
		if old, ok := s.cursorTools[s.CursorMode]; ok && ev.Mode != s.CursorMode {
			old.Exit()
		}
		s.CursorMode = ev.Mode
		if nt, ok := s.cursorTools[ev.Mode]; ok {
			nt.Enter()
		}
	case gui.MainMenuEvent:
		switch ev.Action {
		case "quit":
			os.Exit(0)
		case "newgame":
			s.teardown()
			s.next = NewTitleState()
			s.done = true
		}
	case eventsystem.EntityDamagedEvent:
		if s.wm != nil && s.level.Background {
			s.wm.noteAwayDamage(s, ev)
		}
	case gui.SaveGameEvent:
		if s.wm != nil {
			if err := s.wm.SaveCampaign(s); err != nil {
				log.Printf("campaign save failed: %v", err)
			} else {
				message.PostMessage("Mission", "Expedition saved.")
				s.saveNamesDirty = true
			}
			return nil
		}
		name := s.settlementCfg.Name
		if name == "" {
			name = "colony"
		}
		if err := SaveSettlement(s.level, SaveMeta{
			Name:       name,
			ScenarioID: s.settlementCfg.ScenarioID,
			MapID:      s.settlementCfg.MapID,
			Seed:       s.settlementCfg.Seed,
			MapSizeW:   s.level.GetWidth(),
			MapSizeH:   s.level.GetHeight(),
			MapSizeZ:   s.level.GetDepth(),
		}); err != nil {
			log.Printf("save failed: %v", err)
		} else {
			message.AddMessage("Game saved.")
		}
	case gui.LoadGameEvent:
		loaded, err := LoadSave(ev.Name)
		if err != nil {
			log.Printf("load failed: %v", err)
		} else {
			s.teardown()
			s.next = loaded
			s.done = true
		}
	case gui.CraftRequestedEvent:
		if s.ordersHere() {
			s.addCraftTask(ev.RecipeID, ev.Station)
		}
	case gui.StationClickedEvent:
		if s.MainSettlement != nil && !s.foreignStation(ev.Station) {
			cs := ev.Station.GetComponent(components.CraftingStation).(*components.CraftingStationComponent)
			knownTechs := map[string]bool{}
			for _, k := range s.knownTechs() {
				knownTechs[k] = true
			}
			stock := storage.Summarize(storage.LevelProvider{Level: s.level}, []string{s.colonyName()})
			allRecipes := printVariants(craftableAt(s.doctrineSettlement(), cs.StationID), ev.Station, stock)
			var recipes, lockedRecipes []crafting.Recipe
			for _, r := range allRecipes {
				if r.RequiresTech == "" || knownTechs[r.RequiresTech] {
					recipes = append(recipes, r)
				} else {
					lockedRecipes = append(lockedRecipes, r)
				}
			}
			title := cs.StationID
			if ev.Station.HasComponent(rlcomponents.Description) {
				title = ev.Station.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			}
			s.guiManager.OpenCraftingModal(title, recipes, lockedRecipes, ev.Station)
		}
	case gui.ResearchStationClickedEvent:
		if s.MainSettlement != nil && !s.foreignStation(ev.Station) {
			available, locked, completed, inProgress, queue := s.researchSnapshot()
			s.guiManager.SetResearchHull(s.hullLines())
			s.guiManager.OpenResearchModal(ev.Station, available, locked, completed, inProgress, queue)
		}
	case gui.StructurePanelActionEvent:
		s.panelAction(ev.Action, ev.Target)
	case gui.StructurePanelToggleEvent:
		s.panelToggle(ev.Group, ev.On)
	case gui.ResearchRequestedEvent:
		if s.ordersHere() {
			s.addResearchTask(ev.TechKey, ev.Station)
		}
	case eventsystem.StructureBuiltEvent:
		if ev.Settlement == s.colonyName() {
			if s.builtHere == nil {
				s.builtHere = map[string]int{}
			}
			s.builtHere[ev.Type]++
		}
	case eventsystem.ResearchDoneEvent:
		if ev.Settlement != "" && ev.Settlement != s.colonyName() {
			// A faction settlement's research is its own (reconcile writes it
			// onto its presence).
			if st := settlement.Settlements[ev.Settlement]; st != nil {
				st.UnlockTech(ev.TechKey)
				retypeSettlement(s.level, ev.Settlement, ev.TechKey) // upgrades reach the living
			}
			break
		}
		s.unlockTech(ev.TechKey)
		if !s.campaignTechs() && ev.Settlement != "" {
			retypeSettlement(s.level, ev.Settlement, ev.TechKey) // a race's evolve reaches its living
		}
		if spreadRun() && s.wm != nil {
			s.wm.syncPlayerTechs() // the evolve reaches every world the player holds
		}
		s.guiManager.SetKnownTechs(s.knownTechs())
		s.refreshResourceScanner()
	case gui.ColonistSelectedEvent:
		if ev.Entity.HasComponent(rlcomponents.Position) {
			pc := ev.Entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			s.camera.CenterOn(pc.GetX(), pc.GetY(), pc.GetZ())
		}
		s.openColonistModal(ev.Entity)
	case gui.EquipItemRequestedEvent:
		s.equipItem(ev.ColonistEntity, ev.ItemBlueprint)
	case gui.UnequipItemRequestedEvent:
		s.addUnequipTask(ev.ColonistEntity, ev.Slot)
	case gui.OutfitRequestedEvent:
		s.addOutfitTask(ev.ColonistEntity, ev.On)
	case gui.SetTaskFilterEvent:
		s.applyTaskFilter(ev.Colonist, ev.Action, ev.Enabled)
	case gui.DropOffRequestedEvent:
		s.requestDropOff(ev.Colonist, ev.Item)
	case gui.PickupRequestedEvent:
		s.requestPickup(ev.Colonist)
	case gui.SetSelfDefendEvent:
		s.applySelfDefend(ev.Colonist, ev.Enabled)
	case gui.EnterRogueModeEvent:
		s.enterRogueMode(ev.Entity)
	case gui.UnitActionEvent:
		s.onUnitAction(ev.Entity, ev.ID)
	case gui.ExitRogueModeEvent:
		s.exitRogueMode()
	}
	return nil
}

func (s *MainState) purgeCompletedTasks() {
	if s.MainSettlement == nil {
		return
	}
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.Completed {
			s.MainSettlement.Tasks.RemoveTask(t)
		}
	}
}

// researchSnapshot collects the lists the research modal needs: techs that
// can be started, those already known, those currently being researched, and
// the live progress queue.
func (s *MainState) researchSnapshot() (available, locked, completed, inProgress []research.Tech, queue []gui.ResearchQueueEntry) {
	if s.MainSettlement == nil {
		return
	}

	for _, k := range s.knownTechs() {
		if t, ok := research.GetTech(k); ok {
			completed = append(completed, t)
		}
	}

	inProgressSet := map[string]bool{}
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.Completed || t.Action != task_requests.ResearchAction {
			continue
		}
		rr, ok := t.Data.(*task_requests.ResearchRequest)
		if !ok {
			continue
		}
		inProgressSet[rr.TechKey] = true
		techDef, found := research.GetTech(rr.TechKey)
		if found {
			inProgress = append(inProgress, techDef)
		}
		name := rr.TechKey
		if found {
			name = techDef.Name
		}
		progress := 0.0
		if rr.Required > 0 {
			progress = float64(rr.Progress) / float64(rr.Required)
		}
		delivered, required := workerai.TaskDeliveryTotals(t)
		queue = append(queue, gui.ResearchQueueEntry{Name: name, Progress: progress, Delivered: delivered, Required: required})
	}

	st := s.doctrineSettlement()
	ui := st.UI()
	for _, t := range availableResearch(st, s.knownTechs()) {
		if inProgressSet[t.Key] || ui.ResearchHidden(t.Key) {
			continue
		}
		available = append(available, t)
	}
	for _, t := range lockedResearch(st, s.knownTechs()) {
		if !ui.ResearchHidden(t.Key) {
			locked = append(locked, t)
		}
	}
	return
}

func (s *MainState) addResearchTask(techKey string, station *ecs.Entity) bool {
	ok, why := orderResearch(s.MainSettlement, s.doctrineSettlement(), s.hasTech, techKey, station)
	if ok {
		if tech, found := research.GetTech(techKey); found {
			message.AddMessage("Queued research: " + tech.Name)
		}
	} else if why != "" && why != "unknown" && why != "no settlement" {
		message.AddMessage(why)
	}
	return ok
}

func (s *MainState) addCraftTask(recipeID string, station *ecs.Entity) bool {
	if !orderCraft(s.MainSettlement, s.doctrineSettlement(), s.hasTech, recipeID, station) {
		return false
	}
	if recipe, found := crafting.GetRecipe(recipeID); found {
		message.AddMessage("Queued: craft " + recipe.Name)
	}
	return true
}

// BeginRelocate is called from the storage inspector; it delegates to the
// Relocate cursor tool (see relocateTool.Begin).
func (s *MainState) BeginRelocate(source *ecs.Entity, blueprint string, qty int) {
	s.relocateTool.Begin(source, blueprint, qty)
}

// tileWalkable reports whether (x,y,z) is a non-solid tile suitable for a
// ground-drop destination — same predicate the move-task uses.
func (s *MainState) tileWalkable(x, y, z int) bool {
	tile := s.level.GetTileAt(x, y, z)
	if tile == nil {
		return false
	}
	t := tile.(*world.Tile)
	if t.Floor.IsEmpty() {
		return false
	}
	if !t.Middle.IsEmpty() && world.TileDefinitions[t.Middle.Type].Solid {
		return false
	}
	if s.level.GetSolidEntityAt(x, y, z) != nil {
		return false
	}
	return true
}

func (s *MainState) findCraftingStation(stationID string) *ecs.Entity {
	for _, e := range append(s.level.Entities, s.level.StaticEntities...) {
		if !e.HasComponent(components.CraftingStation) {
			continue
		}
		cs := e.GetComponent(components.CraftingStation).(*components.CraftingStationComponent)
		if cs.StationID == stationID {
			return e
		}
	}
	return nil
}

func (s *MainState) openColonistModal(colonist *ecs.Entity) {
	if colonist == nil || s.MainSettlement == nil {
		return
	}
	sc := s.MainSettlement
	var storageItems []gui.StorageItemEntry
	seen := map[string]bool{}
	for _, e := range s.level.Entities {
		if !e.HasComponent(components.Storage) {
			continue
		}
		storage := e.GetComponent(components.Storage).(*components.StorageComponent)
		if storage.OwnedBy != sc.Name {
			continue
		}
		for _, item := range storage.Items {
			if !item.HasComponent(rlcomponents.Item) {
				continue
			}
			// Skip bulk resources (metal_ore, biomass, fuel …) — those are for
			// crafting/building, not carrying. Everything else is offerable:
			// gear to equip, consumables/sleeping bags/medkits to carry.
			if item.HasComponent(components.Material) {
				continue
			}
			ic := item.GetComponent(rlcomponents.Item).(*rlcomponents.ItemComponent)
			if seen[item.Blueprint] {
				continue
			}
			seen[item.Blueprint] = true
			name := item.Blueprint
			if item.HasComponent(rlcomponents.Description) {
				name = item.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			}
			storageItems = append(storageItems, gui.StorageItemEntry{
				Blueprint: item.Blueprint,
				Name:      name,
				Slot:      string(ic.Slot),
			})
		}
	}
	s.guiManager.SetUnitExtras(s.unitExtras(colonist))
	s.guiManager.SetUnitLife(unitLifeLines(colonist))
	s.guiManager.SetUnitJob(s.unitJob(colonist))
	s.guiManager.ShowUnitModal(colonist, storageItems, unitTypeLine(s.campaign, colonist))
}

// equipItem equips an item onto the colonist. When the item is already carried
// in the colonist's bag it is equipped immediately — no walk to storage is
// needed — and the open colonist modal is refreshed in place so the change
// shows without closing it. Otherwise it falls back to queueing an equip task
// that fetches the item from settlement storage.
func (s *MainState) equipItem(colonist *ecs.Entity, blueprint string) {
	if colonist == nil {
		return
	}
	// Only short-circuit for gear the colonist already carries — equip it in
	// place. Consumables (rations, sleeping bags…) should always fetch another
	// from storage even if one is already in the bag, so the player can stock up.
	if colonist.HasComponent(rlcomponents.Inventory) {
		inv := colonist.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		for _, item := range inv.Bag {
			if item.Blueprint == blueprint && components.ItemIsGear(item) {
				inv.Equip(item)
				s.openColonistModal(colonist) // rebuild the modal with the updated bag/slots
				return
			}
		}
	}
	s.addEquipTask(colonist, blueprint)
}

func (s *MainState) addEquipTask(colonist *ecs.Entity, blueprint string) {
	if !components.IsColonyWorker(colonist, s.colonyName()) {
		return
	}
	wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
	if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
		return
	}
	t := &task.Task{
		Action:    task_requests.EquipAction,
		Escalated: true,
		Data:      task_requests.EquipRequest{ItemBlueprint: blueprint},
	}
	wc.CurrentTask = t
}

func (s *MainState) addUnequipTask(colonist *ecs.Entity, slot string) {
	if !components.IsColonyWorker(colonist, s.colonyName()) {
		return
	}
	wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
	if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
		return
	}
	t := &task.Task{
		Action:    task_requests.UnequipAction,
		Escalated: true,
		Data:      task_requests.UnequipRequest{Slot: slot},
	}
	wc.CurrentTask = t
}

// addOutfitTask gives colonist the Gear tab's Suit up (on) or Stow outfit:
// a walk to the suit locker and the whole enviro outfit on or off there
// (enviro_outfit_plan.md). It takes over from what they were doing, as
// going to a pod does: that task goes back to the queue (or stops, when it
// cannot be put back).
func (s *MainState) addOutfitTask(colonist *ecs.Entity, on bool) {
	if components.IsColonyWorker(colonist, s.colonyName()) {
		giveOutfitTask(colonist, on)
	}
}

// giveOutfitTask is addOutfitTask for someone known to be the player's.
func giveOutfitTask(colonist *ecs.Entity, on bool) {
	wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
	if t := wc.CurrentTask; t != nil && !t.Completed {
		if t.Interruptible {
			t.ReQueue()
		} else {
			t.Stop()
		}
	}
	if am, ok := colonist.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
		am.State = "idle"
	}
	action := task_requests.OutfitOffAction
	if on {
		action = task_requests.OutfitOnAction
	}
	wc.CurrentTask = &task.Task{Action: action, Escalated: true}
}

func (s *MainState) applySelfDefend(colonist *ecs.Entity, enabled bool) {
	if !components.IsColonyWorker(colonist, s.colonyName()) {
		return
	}
	wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
	wc.SelfDefend = enabled
}

func (s *MainState) applyTaskFilter(colonist *ecs.Entity, action string, enabled bool) {
	if !components.IsColonyWorker(colonist, s.colonyName()) {
		return
	}
	wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
	a := task.TaskAction(action)
	// Reject toggles for actions outside the chassis cap — these should
	// never reach us since the modal hides them, but defensive against any
	// stale event or scripted call.
	if !wc.IsTaskAvailable(a) {
		return
	}
	// universe is the set of actions the player can toggle: AvailableTasks
	// when set, otherwise every FilterableAction.
	universe := wc.AvailableTasks
	if len(universe) == 0 {
		universe = make([]task.TaskAction, 0, len(task_requests.FilterableActions))
		for _, fa := range task_requests.FilterableActions {
			universe = append(universe, fa.Action)
		}
	}
	if enabled {
		for _, existing := range wc.AllowedTasks {
			if existing == a {
				return
			}
		}
		wc.AllowedTasks = append(wc.AllowedTasks, a)
		// Only collapse to nil ("no filter") for uncapped workers; for
		// capped workers AllowedTasks stays explicit so the cap is
		// preserved if AvailableTasks is ever later cleared.
		if len(wc.AvailableTasks) == 0 && len(wc.AllowedTasks) >= len(universe) {
			wc.AllowedTasks = nil
		}
	} else {
		if wc.AllowedTasks == nil {
			wc.AllowedTasks = append(wc.AllowedTasks, universe...)
		}
		for i, existing := range wc.AllowedTasks {
			if existing == a {
				wc.AllowedTasks = append(wc.AllowedTasks[:i], wc.AllowedTasks[i+1:]...)
				return
			}
		}
	}
}

// requestDropOff is fired from the colonist inventory modal's per-item Drop
// button; it delegates to the Drop cursor tool (see dropTool.Request).
func (s *MainState) requestDropOff(colonist *ecs.Entity, item *ecs.Entity) {
	s.dropTool.Request(colonist, item)
}

// requestPickup is fired from the colonist modal's Pickup button; it delegates
// to the Pickup cursor tool (see pickupTool.Request).
func (s *MainState) requestPickup(colonist *ecs.Entity) {
	s.pickupTool.Request(colonist)
}

func (s *MainState) handleInput() {
	if s.mouseDragging {
		cX, cY := ebiten.CursorPosition()
		tX, tY := s.camera.ScreenToWorld(cX, cY)
		if tX != s.lastDragTileX || tY != s.lastDragTileY {
			switch s.CursorMode {
			case gui.CursorModeBuild:
				s.asPlayerOrder(func() { s.addBuildTask(tX, tY) })
			}
			s.lastDragTileX = tX
			s.lastDragTileY = tY
		}
	}

	if s.marqueeActive {
		cX, cY := ebiten.CursorPosition()
		s.marqueeEndX, s.marqueeEndY = s.camera.ScreenToWorld(cX, cY)
	}

	if s.rogueEntity != nil && s.rogueMoveActive {
		wasdHeld := ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyS) ||
			ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyD)
		if wasdHeld {
			s.rogueMoveActive = false
			s.rogueAutoMoveTick = 0
		} else {
			interval := config.Global().RogueAutoMoveInterval
			if interval <= 0 {
				interval = 8
			}
			s.rogueAutoMoveTick++
			if s.rogueAutoMoveTick >= interval {
				s.rogueAutoMoveTick = 0
				s.rogueStepToward(s.rogueMoveTargetX, s.rogueMoveTargetY, s.rogueMoveTargetZ)
			}
		}
	}
}

func (s *MainState) handleKeyPress(e input.KeyPressEvent) {
	if s.guiManager.GetInputFocused() {
		return
	}

	// Developer console: Shift+ESC opens it; while open it swallows all keys
	// except Esc (close) so typing doesn't drive the camera.
	if s.cheatModal.Visible {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			s.cheatModal.Visible = false
		}
		return
	}
	shift := ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight)
	if shift && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		s.cheatModal.Open()
		return
	}

	if s.rogueEntity != nil {
		s.handleRogueKeys()
		return
	}

	// Closing the map modal must be handled independently of e.JustPressed
	// (which only reflects the first held key, so it can mask Esc/M when a
	// camera key is also down) — otherwise the modal can't be dismissed.
	if s.mapModal.Visible {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyM) {
			s.mapModal.Visible = false
		}
		return
	}
	if s.inspectorUp() {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			s.inspector.Close()
		}
		return
	}

	for _, k := range e.Keys {
		switch k.String() {
		case "W":
			s.camera.Y--
		case "S":
			s.camera.Y++
		case "A":
			s.camera.X--
		case "D":
			s.camera.X++
		}
	}

	if !e.JustPressed {
		return
	}

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		s.Paused = !s.Paused
		s.pauseReason = ""
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) && s.camera.Z > 0 {
		s.camera.Z--
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) && s.camera.Z < s.level.GetDepth()-1 {
		s.camera.Z++
	}
	for i, k := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
		if inpututil.IsKeyJustPressed(k) {
			s.setSpeed(speedKeyFactor(i + 1)) // speed.go
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if s.mapModal.Visible {
			s.mapModal.Visible = false
		} else {
			s.guiManager.ToggleModal("mainMenu")
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		if s.mapModal.Visible {
			s.mapModal.Visible = false
		} else {
			s.mapModal.Open(s.camera.Z, s.camera.X, s.camera.Y)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyO) && s.wm != nil {
		s.openDashboard()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyB) && s.campaign != nil {
		s.beamUpSelected()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) && s.wm != nil && !s.done {
		s.cycleColony() // the ship, then each colony (colonies_panel.go)
	}
}

// beamUpSelected sends the currently selected colonist up to the ship roster.
func (s *MainState) beamUpSelected() {
	if shiplessRun() || observerMode() {
		return // the expedition director beams crew; a race has no ship
	}
	if s.wm != nil {
		if r := s.wm.shipAwayReason(); r != "" {
			message.PostMessage("Ship", r) // a viewed colony: no beaming
			return
		}
	}
	e := s.selectedEntity
	if !components.IsColonyWorker(e, s.colonyName()) {
		message.PostMessage("Ship", "Select a colonist to beam up.")
		return
	}
	if e.HasComponent(components.Worker) {
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
			wc.CurrentTask.Stop()
		}
		wc.CurrentTask = nil
	}
	if s.wm == nil {
		message.PostMessage("Ship", "No ship available.")
		return
	}
	if err := s.wm.BeamUp(e); err != nil {
		message.PostMessage("Ship", err.Error())
		return
	}
	if s.selectedEntity == e {
		s.selectedEntity = nil
	}
	message.PostMessage("Ship", "Colonist beamed up to "+s.wm.theShip(s.wm.viewedShip())+".")
	if w := catchingWarning(e); w != "" {
		message.PostMessage("Ship", w)
	}
}

// openDashboard parks the live location (keeps it in memory, detaches its event
// listeners) and switches to the Dashboard. The level is not serialized here —
// it stays loaded so colonists can be shuffled, and is only frozen to disk on
// Travel-away or Save.
func (s *MainState) openDashboard() {
	if s.wm == nil {
		return
	}
	s.leaveLevel()
	s.next = NewDashboardState(s.campaign, s.wm)
	s.done = true
}

// leaveLevel parks this level for a switch away from it (the Dashboard, the
// cycle key): listeners detached, the view ended (a viewed-only planet is
// frozen again, view.go) and its pause handed to the world clock.
func (s *MainState) leaveLevel() {
	s.teardown()
	s.wm.EndView()
	if s.Paused {
		s.Paused = false
		s.wm.paused = true
		s.wm.pauseReason = s.pauseReason
		s.pauseReason = ""
	}
}

func (s *MainState) handleMouseWheel(e input.MouseWheelEvent) {
	// Rest-detection runs before the modal/focus guards so the gesture latch
	// always rearms on wheel-rest — otherwise opening a modal mid-gesture swallows
	// the Y:0 reset and eats the first scroll after the modal closes.
	if e.Y > -0.1 && e.Y < 0.1 {
		s.wheelActive = false // wheel at rest — this gesture is over
		return
	}
	if s.mapModal.Visible || s.cheatModal.Visible {
		return
	}
	if s.guiManager.GetMouseFocused() {
		return
	}
	if s.wheelActive {
		return // momentum tail (or inertial rebound) of the current gesture — ignore
	}
	s.wheelActive = true

	// ZoomAt clamps the tile size to [view.MinTileSize, view.MaxTileSize], so a
	// scroll past a bound is a harmless no-op.
	mX, mY := ebiten.CursorPosition()
	s.camera.ZoomAt(mX, mY, e.Y > 0)
}

func (s *MainState) handleMouseClick(e input.MouseClickEvent) {
	if s.mapModal.Visible || s.cheatModal.Visible {
		return
	}
	if s.storageInspector != nil && s.storageInspector.Visible {
		return
	}
	if s.inspectorUp() {
		return
	}
	if s.guiManager.GetMouseFocused() || s.guiManager.WithinModalBounds(ebiten.CursorPosition()) {
		return
	}
	cXg, cYg := ebiten.CursorPosition()
	if s.smallMap.WithinBounds(cXg, cYg) || tutorialBlocksClick(cXg, cYg) {
		return
	}
	if e.Button == ebiten.MouseButtonLeft && s.clickAlert(cXg, cYg) {
		return // a ship alert's line: the camera goes to its place
	}
	if s.wm != nil {
		fx := (config.Global().ScreenWidth - smallMapSize - smallMapMargin) - followBtnW - 2
		bx := fx - dashboardBtnW - 6
		by := smallMapMargin
		if cXg >= bx && cXg <= bx+dashboardBtnW && cYg >= by && cYg <= by+dashboardBtnH {
			return // Dashboard button
		}
	}

	cX, cY := ebiten.CursorPosition()
	tX, tY := s.camera.ScreenToWorld(cX, cY)

	if s.rogueEntity != nil {
		if e.Button == ebiten.MouseButtonLeft {
			pc := s.rogueEntity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			s.rogueMoveTargetX = tX
			s.rogueMoveTargetY = tY
			s.rogueMoveTargetZ = pc.GetZ()
			s.rogueMoveActive = true
			s.rogueComputePath()
		} else if e.Button == ebiten.MouseButtonRight {
			s.rogueMoveActive = false
			s.rogueFire(tX, tY)
		}
		return
	}

	if e.Button == ebiten.MouseButtonLeft {
		if s.CursorMode == gui.CursorModeFollow {
			ent := s.level.GetEntityAt(tX, tY, s.camera.Z)
			if ent != nil && ent.HasComponent(rlcomponents.Position) {
				s.followEntity = ent
				name := "Entity"
				if ent.HasComponent(rlcomponents.Description) {
					name = ent.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
				}
				s.guiManager.SetSelectionLabel("Following: "+name, "Right-click to cancel follow.")
			} else {
				s.cancelFollowMode()
			}
			return
		}
		if s.CursorMode == gui.CursorModeDefault {
			ent := s.level.GetEntityAt(tX, tY, s.camera.Z)
			// A person on the tile comes before what they lie or stand on (a
			// baby on its crib: colonist lives, stage 4).
			var here []*ecs.Entity
			s.level.GetEntitiesAt(tX, tY, s.camera.Z, &here)
			for _, h := range here {
				// A person (or a prisoner on a cell's cot: getting a ship,
				// stage 2) before what they stand or lie on.
				if (components.LifeOf(h) != nil || components.PrisonerOf(h) != nil) && !h.HasComponent(rlcomponents.Dead) {
					ent = h
					break
				}
			}
			// Observer mode: a click only selects; the director gives the orders.
			orders := s.ordersHere()

			if orders && ent != nil && components.IsDefaultAttackTarget(ent) && !s.ownStructure(ent) && s.MainSettlement != nil {
				// Attack hostile entity (faction raiders, scripted mutants/zombies, etc.)
				s.MainSettlement.Tasks.AddTask(&task.Task{
					Action: task_requests.AttackAction, Data: ent,
					X: tX, Y: tY, Z: s.camera.Z, Escalated: true,
				})
			} else if orders && ent != nil && components.IsForageable(ent) && s.MainSettlement != nil {
				// Forage a wild plant (the Labourer's order).
				s.addForageTask(tX, tY)
			} else if orders && ent != nil && ent.HasComponent(components.Choppable) && s.MainSettlement != nil {
				// Mine a choppable thing that is not a plant (crystals, rocks, wrecks).
				s.addMineTask(tX, tY)
			} else if orders && ent != nil && ent.HasComponent(rlcomponents.Item) && s.MainSettlement != nil {
				// Retrieve dropped item
				s.queueRetrieve(ent, tX, tY, s.camera.Z)
			} else if orders && ent != nil && ent.HasComponent(components.Bed) && s.MainSettlement != nil {
				s.addSleepTask(tX, tY)
			} else if orders && components.AirlockDoorOf(ent) != nil && s.MainSettlement != nil {
				s.clickAirlock(ent) // open, shut or force it (airlock_orders.go)
			} else if orders && ent != nil && ent.HasComponent(components.Repairable) && s.MainSettlement != nil {
				s.addRepairTask(ent)
			} else if orders && s.clickPatches(ent, tX, tY) {
				// A hull breach: the Patch order, as the Patch cursor gives it
				// (once: orderPatch adds none where one is open).
				s.addPatchTask(tX, tY)
			} else {
				// Select entity (colonist, building, etc.)
				for _, e := range s.level.Entities {
					e.RemoveComponent(components.Selected)
				}
				for _, e := range s.level.StaticEntities {
					e.RemoveComponent(components.Selected)
				}
				s.selectedEntity = nil
				if ent == nil {
					for _, se := range s.level.StaticEntities {
						pc := se.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
						if pc.GetX() == tX && pc.GetY() == tY && pc.GetZ() == s.camera.Z {
							ent = se
							break
						}
					}
				}
				if ent != nil {
					ent.AddComponent(&components.SelectedComponent{})
					s.selectedEntity = ent
					event.GetQueuedInstance().SendEvent(gui.EntitySelectedEvent{Entity: ent})
					if !orders {
						// Observer mode: every entity opens the read-only
						// inspector (no settlement to give orders to).
						s.openInspector(ent)
					} else if s.opensGuns(ent) {
						s.openGunPanel(ent) // a gun or the tactical console aboard (gun_panel.go)
					} else if s.panelFor(ent) != nil && !s.foreignStation(ent) {
						s.openStructurePanel(ent) // the doctrine's panel for it (the Resin Spire, the Brood Heart)
					} else if (ent.HasComponent(components.CraftingStation) || ent.HasComponent(components.ResearchBuilding)) && s.foreignStation(ent) {
						s.openInspector(ent) // a rival's station: read it, never the player's modal
					} else if ent.HasComponent(components.CraftingStation) {
						event.GetQueuedInstance().QueueEvent(gui.StationClickedEvent{Station: ent})
					} else if ent.HasComponent(components.ResearchBuilding) {
						event.GetQueuedInstance().QueueEvent(gui.ResearchStationClickedEvent{Station: ent})
					} else if components.IsColonyWorker(ent, s.colonyName()) {
						event.GetQueuedInstance().QueueEvent(gui.ColonistSelectedEvent{Entity: ent})
					} else if ent.HasComponent(components.Storage) && s.storageInspector != nil {
						s.storageInspector.Open(ent)
					} else if components.StasisPodOf(ent) != nil || components.GraveOf(ent) != nil || components.LifeOf(ent) != nil ||
						components.VatOf(ent) != nil || // an algae vat: how it grows (farming)
						components.TroughOf(ent) != nil || components.KeptOf(ent) != nil || // a pen, a kept animal (farming stage 3)
						ent.Blueprint == yardConsoleBlueprint { // a shipyard's console: its readout and Launch
						// Who sleeps in a pod (and Wake), who lies under a
						// marker (colonist lives, stage 0), a baby or child
						// (stage 4: not a worker).
						s.openInspector(ent)
					} else if ent.HasComponent(rlcomponents.Health) && ent.HasComponent(rlcomponents.Initiative) {
						// A creature or another faction's worker (a body
						// that acts, not a door or wall) the click gives
						// no order to: read it.
						s.openInspector(ent)
					}
				} else if s.MainSettlement != nil {
					// Walkable empty tile — queue a move task
					tile := s.level.GetTileAt(tX, tY, s.camera.Z)
					if tile != nil {
						t := tile.(*world.Tile)
						walkable := t.Middle.IsEmpty() || !world.TileDefinitions[t.Middle.Type].Solid
						if walkable && !t.Floor.IsEmpty() {
							s.MainSettlement.Tasks.AddTask(&task.Task{
								X: tX, Y: tY, Z: s.camera.Z, Escalated: true,
							})
						}
					}
				}
				// Escalate any pending task at this tile
				if s.MainSettlement != nil {
					for _, t := range s.MainSettlement.Tasks.GetTasks() {
						if t.X == tX && t.Y == tY && t.Z == s.camera.Z {
							t.Escalated = true
						}
					}
				}
			}
		} else if s.MainSettlement != nil && s.ordersHere() {
			// Perform the active order
			switch s.CursorMode {
			case gui.CursorModeBuild:
				s.mouseDragging = true
				s.lastDragTileX = -1
				s.lastDragTileY = -1
				s.addBuildTask(tX, tY)
			case gui.CursorModeDig:
				s.startMarquee(tX, tY)
			case gui.CursorModeMine:
				s.startMarquee(tX, tY)
			case gui.CursorModeForage, gui.CursorModePatch, gui.CursorModeTakeApart:
				s.startMarquee(tX, tY)
			case gui.CursorModeMature:
				s.matureAt(tX, tY, s.camera.Z)
			case gui.CursorModeCancel:
				s.cancelPodAt(tX, tY, s.camera.Z) // a pod's unit back as it was
				for _, t := range s.MainSettlement.Tasks.GetTasks() {
					if t.X == tX && t.Y == tY && t.Z == s.camera.Z {
						t.Complete()
						s.MainSettlement.Tasks.RemoveTask(t)
					}
				}
			case gui.CursorModeSleep:
				s.addSleepTask(tX, tY)
			case gui.CursorModeDeploy:
				s.deployAt(tX, tY, s.camera.Z)
			case gui.CursorModePost:
				s.postAt(tX, tY, s.camera.Z)
			case gui.CursorModeReforge:
				s.reforgeAt(tX, tY, s.camera.Z)
			case gui.CursorModeExpandHull:
				s.hullOrder(s.expandHull(s.camera.Z), "The hull of deck %d begins to grow.", s.camera.Z+1) // DRAFT
				s.CursorMode = gui.CursorModeDefault
			case gui.CursorModeAddDeck:
				s.hullOrder(s.addDeck(), "A new deck begins.") // DRAFT
				s.CursorMode = gui.CursorModeDefault
			case gui.CursorModeConvert:
				// Lay the doctrine's conversion tile (the hive's resin).
				if tile := s.convertTile(); tile != "" {
					s.queueConvert(tX, tY, s.camera.Z, tile)
				}
			case gui.CursorModeAttack:
				target := s.level.GetEntityAt(tX, tY, s.camera.Z)
				if components.IsAttackTarget(target) && !s.ownStructure(target) {
					s.wm.orderKill(s.level, target) // one down: the order is what kills them (prisoners.go)
					for _, colonist := range s.level.Entities {
						if components.IsColonyWorker(colonist, s.colonyName()) {
							wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
							if wc.CurrentTask == nil || wc.CurrentTask.Completed {
								s.MainSettlement.Tasks.AddTask(&task.Task{
									Action: task_requests.AttackAction,
									Data:   target,
									X:      tX, Y: tY, Z: s.camera.Z,
								})
								break
							}
						}
					}
				}
			case gui.CursorModeRelocate, gui.CursorModeStore, gui.CursorModeDrop, gui.CursorModePickup, gui.CursorModeCatch, gui.CursorModeHelm, gui.CursorModeForceDoor:
				s.cursorTools[s.CursorMode].Click(tX, tY, s.camera.Z)
			}
		}
	}

	if e.Button == ebiten.MouseButtonRight {
		if s.marqueeActive {
			// Bail out of an in-progress drag-select without queuing anything.
			s.marqueeActive = false
			return
		}
		if s.CursorMode == gui.CursorModeFollow {
			s.cancelFollowMode()
			return
		}
		if s.CursorMode != gui.CursorModeDefault {
			// Cancel active order, return to default
			event.GetQueuedInstance().QueueEvent(gui.CursorModeChangedEvent{Mode: gui.CursorModeDefault})
		} else if s.MainSettlement != nil && s.ordersHere() {
			// Cancel any pending task at this tile
			for _, t := range s.MainSettlement.Tasks.GetTasks() {
				if t.X == tX && t.Y == tY && t.Z == s.camera.Z {
					t.Complete()
					s.MainSettlement.Tasks.RemoveTask(t)
				}
			}
		}
	}
}

func (s *MainState) toggleFollowMode() {
	if s.CursorMode == gui.CursorModeFollow {
		s.cancelFollowMode()
		return
	}
	s.followEntity = nil
	s.CursorMode = gui.CursorModeFollow
	s.smallMap.FollowActive = true
	s.guiManager.SetSelectionLabel("Follow Mode", "Click an entity to follow it.  Right-click to cancel.")
}

func (s *MainState) cancelFollowMode() {
	s.followEntity = nil
	s.CursorMode = gui.CursorModeDefault
	s.smallMap.FollowActive = false
	s.guiManager.SetSelectionLabel("", "")
}

func (s *MainState) addBuildTask(x, y int) {
	if s.MainSettlement == nil {
		return
	}
	// For multi-tile entities, offset position so the click lands on the top-left
	// corner. entityFootprint centers on the stored position using startX = x - w/2,
	// startY = y - h/2, so adding w/2 and h/2 back makes the click tile the origin.
	buildable := construction.GetBuildable(s.buildMode)
	if s.techLocked(s.buildMode) {
		message.PostMessage("Build", buildable.Name+" needs research first.") // DRAFT
		return
	}
	if _, _, ok := buildable.YardSize(); ok {
		// A shipyard: its yard laid out with its top-left at the click.
		if why := s.layYard(s.buildMode, x, y); why != "" {
			message.PostMessage("Build", "No shipyard here: "+why+".") // DRAFT
		} else {
			message.PostMessage("Build", buildable.Name+" laid out: its plates are ordered.") // DRAFT
		}
		s.CursorMode = gui.CursorModeDefault
		s.mouseDragging = false
		return
	}
	if buildable.IsEntity {
		if sc := factory.GetSize(s.buildMode); sc != nil {
			x += sc.Width / 2
			y += sc.Height / 2
		}
	}
	if !s.queueBuild(s.buildMode, x, y, s.camera.Z) {
		return
	}
	if !buildable.AllowMultiple {
		s.CursorMode = gui.CursorModeDefault
		return
	}
	if activeTutorial.placesOne(s.buildMode) {
		// The tutorial asks for one of these: leave build mode so the next
		// click (or the rest of a drag) does not lay a second.
		s.CursorMode = gui.CursorModeDefault
		s.mouseDragging = false
		message.PostMessage("Build", buildable.Name+" ordered. Build mode closed.") // DRAFT
	}
}

// queueRetrieve orders a dropped item brought into storage (a click on it,
// and the director's hauling).
func (s *MainState) queueRetrieve(item *ecs.Entity, x, y, z int) {
	orderRetrieve(s.MainSettlement, item, x, y, z)
}

// queueBuild posts a build of kind at (x, y, z), the BuildRequest position
// (a sized entity's centre), unless one is already ordered there. The build
// cursor and the director both order through it.
func (s *MainState) queueBuild(kind string, x, y, z int) bool {
	b := construction.GetBuildable(kind)
	if b.YardPiece && !b.ShipOnly && !s.onYard(x, y, z) {
		message.PostMessage("Build", b.Name+" can only be built on a shipyard's yard.") // DRAFT
		return false
	}
	if b.ShipOnly && !s.shipOnlyHere(kind) && !(b.YardPiece && s.onYard(x, y, z)) {
		message.PostMessage("Build", b.Name+" can only be built aboard the ship.") // DRAFT
		return false
	}
	if construction.GetBuildable(kind).SiteOnly && s.aboardShip() {
		message.PostMessage("Build", construction.GetBuildable(kind).Name+" can only be built on a site, not aboard.") // DRAFT
		return false
	}
	return orderBuild(s.MainSettlement, s.level, kind, x, y, z)
}

// techLocked reports whether kind needs a tech the player has not
// researched (the build menu shows it locked; a click orders nothing).
func (s *MainState) techLocked(kind string) bool {
	t := construction.GetBuildable(kind).RequiredTech
	return t != "" && !s.hasTech(t)
}

// onYard reports whether (x, y, z) is in a shipyard's column on this site:
// a tile of its yard or over one, on a deck a hull may be built on (a
// ship's pieces may be built there).
func (s *MainState) onYard(x, y, z int) bool {
	if s.level == nil || s.aboardShip() {
		return false
	}
	yd := s.level.YardColumnAt(x, y, z)
	return yd != nil && z <= yd.Top(s.level.GetDepth())
}

// aboardShip reports whether this state is one of the player's ships.
func (s *MainState) aboardShip() bool {
	return s.wm.isShipState(s)
}

// addRepairTask orders a broken machine repaired: a build of its Repairable
// Into at its tile, hauling Into's cost there (construction's hidden
// buildable), that replaces it when done.
func (s *MainState) addRepairTask(ent *ecs.Entity) {
	rc := ent.GetComponent(components.Repairable).(*components.RepairableComponent)
	pc, ok := entityPos(ent)
	if !ok || rc.Into == "" {
		return
	}
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.X == x && t.Y == y && t.Z == z && t.Action == task_requests.BuildAction {
			return
		}
	}
	b := construction.GetBuildable(rc.Into)
	required := b.BuildTime
	if b.Force {
		// A dead door (derelicts stage 2): its work is the data's.
		if w := derelict.Rules().ForceWork; w > 0 {
			required = w
		}
	}
	s.MainSettlement.Tasks.AddTask(&task.Task{
		Action: task_requests.BuildAction,
		Data:   task_requests.BuildRequest{X: x, Y: y, Z: z, Type: rc.Into, Required: required, Replace: true},
		X:      x, Y: y, Z: z,
	})
	if b.Force {
		message.PostMessage("Orders", fmt.Sprintf("Ordered forced open: %s.", rlentity.GetName(ent))) // DRAFT
		return
	}
	if len(b.Cost) == 0 {
		message.PostMessage("Orders", fmt.Sprintf("Repair ordered: %s.", rlentity.GetName(ent)))
		return
	}
	message.PostMessage("Orders", fmt.Sprintf("Repair ordered: %s (needs %s).", rlentity.GetName(ent), repairCostText(b.Cost)))
}

// repairCostText is a cost list for a message ("4 machine parts, 5 fuel").
func repairCostText(cost map[string]int) string {
	keys := make([]string, 0, len(cost))
	for k := range cost {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%d %s", cost[k], strings.ReplaceAll(k, "_", " ")))
	}
	return strings.Join(parts, ", ")
}

func (s *MainState) addSleepTask(x, y int) {
	if s.MainSettlement == nil {
		return
	}
	bed := s.level.GetEntityAt(x, y, s.camera.Z)
	if bed == nil || !bed.HasComponent(components.Bed) {
		return
	}
	pc := bed.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	bx, by, bz := pc.GetX(), pc.GetY(), pc.GetZ()
	// Dedup: one sleep task per bed, whether queued or already assigned.
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.Action == task_requests.SleepAction && t.X == bx && t.Y == by && t.Z == bz {
			return
		}
	}
	for _, colonist := range s.level.Entities {
		if !components.IsColonyWorker(colonist, s.colonyName()) {
			continue
		}
		wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.CurrentTask == nil || wc.CurrentTask.Completed {
			continue
		}
		if wc.CurrentTask.Action == task_requests.SleepAction &&
			wc.CurrentTask.X == bx && wc.CurrentTask.Y == by && wc.CurrentTask.Z == bz {
			return
		}
	}
	// Find the idle worker in this settlement with the lowest current health.
	var bestWorker *ecs.Entity
	var bestHealth int
	for _, colonist := range s.level.Entities {
		if !components.IsColonyWorker(colonist, s.colonyName()) || !colonist.HasComponent(rlcomponents.Health) {
			continue
		}
		wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
			continue
		}
		hc := colonist.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
		if bestWorker == nil || hc.Health < bestHealth {
			bestWorker = colonist
			bestHealth = hc.Health
		}
	}
	sleepTask := &task.Task{
		Action: task_requests.SleepAction,
		Data:   &task_requests.SleepRequest{X: bx, Y: by, Z: bz, Required: 10},
		X:      bx, Y: by, Z: bz,
	}
	if bestWorker != nil {
		sleepTask.Start()
		bestWorker.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = sleepTask
		return
	}
	// No idle workers — fall back to the settlement queue so the next free worker picks it up.
	s.MainSettlement.Tasks.AddTask(sleepTask)
}

// startMarquee anchors a Dig/Mine drag-select at (x,y). The end tracks the
// cursor each frame (handleInput) and the box is committed on mouse release.
func (s *MainState) startMarquee(x, y int) {
	s.marqueeActive = true
	s.marqueeStartX, s.marqueeStartY = x, y
	s.marqueeEndX, s.marqueeEndY = x, y
}

// commitMarquee queues a Dig, Mine or Forage task on every tile in the selected box.
// addDigTask/addMineTask self-filter ineligible tiles and dedup, so a sweep over
// the whole rectangle is safe; a plain click commits a 1x1 box (one tile).
func (s *MainState) commitMarquee() {
	if !s.ordersHere() {
		return // the director gives the orders (or nothing of the player's is here)
	}
	minX, maxX := minMax(s.marqueeStartX, s.marqueeEndX)
	minY, maxY := minMax(s.marqueeStartY, s.marqueeEndY)
	if s.CursorMode == gui.CursorModeTakeApart {
		s.commitTakeApart(minX, maxX, minY, maxY) // fixtures only (cursor_tool_take_apart.go)
		return
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			switch s.CursorMode {
			case gui.CursorModeDig:
				// Mine anything with drops (ore, crystals), forage plants and
				// plain-dig the rest, so clearing a room also collects its loot.
				if !s.addMineTask(x, y) && !s.addForageTask(x, y) {
					s.addDigTask(x, y)
				}
			case gui.CursorModeMine:
				s.addMineTask(x, y)
			case gui.CursorModeForage:
				s.addForageTask(x, y)
			case gui.CursorModePatch:
				s.addPatchTask(x, y)
			}
		}
	}
}

// minMax returns a,b ordered low-to-high.
func minMax(a, b int) (int, int) {
	if a <= b {
		return a, b
	}
	return b, a
}

func (s *MainState) addDigTask(x, y int) { s.queueDig(x, y, s.camera.Z) }

// queueDig orders a solid tile dug out, unless it is already ordered.
func (s *MainState) queueDig(x, y, z int) bool {
	return orderDig(s.MainSettlement, s.level, x, y, z)
}

// addMineTask queues a Mine order at (x,y) when the tile holds something
// worth collecting — a Choppable entity that is not a plant (crystals, rocks)
// or a deposit tile (ore). It reports whether it queued (or already had) such
// a task, so the Dig sweep can mine those tiles and plain-dig the rest. Plain
// rock/dirt and plants (foraged: addForageTask) return false.
func (s *MainState) addMineTask(x, y int) bool { return s.queueMine(x, y, s.camera.Z) }

// queueMine is addMineTask on level z (the Mine and Dig cursors and the
// director).
func (s *MainState) queueMine(x, y, z int) bool {
	return orderMine(s.MainSettlement, s.level, x, y, z)
}

// addForageTask queues a Forage order at (x,y) when a wild plant stands
// there (materials_plan.md, decision 2), reporting whether one is open.
func (s *MainState) addForageTask(x, y int) bool { return s.queueForage(x, y, s.camera.Z) }

// queueForage is addForageTask on level z (the Forage and Dig cursors and
// the director).
func (s *MainState) queueForage(x, y, z int) bool {
	return orderForage(s.MainSettlement, s.level, x, y, z)
}

func (s *MainState) updateHovered() {
	cfg := config.Global()
	cX, cY := ebiten.CursorPosition()
	if cX < view.SidebarWidth || cX >= cfg.WorldWidth || cY < 0 || cY >= cfg.WorldHeight {
		s.guiManager.ClearHover()
		s.hoverActive = false
		// Off the map a left-click does nothing there, so the default
		// context ("Move Here", "Inspect: ...") goes with the hover.
		if s.CursorMode == gui.CursorModeDefault {
			s.SetContext("", "", "")
		}
		return
	}
	gui.EntityHoverLines = func(e *ecs.Entity) []string {
		if derelict.IsDeadDoor(e) {
			// Derelicts stage 2: a dead door, and what opens it. DRAFT.
			return []string{"Dead: no power, jammed shut.", "Click to have a Labourer force it open."}
		}
		if l := s.airlockHover(e); l != nil {
			return l
		}
		if l := workerai.AirlockLine(e); l != "" {
			return []string{l} // what they wait for at an airlock
		}
		return penHover(s.level, e)
	}
	tX, tY := s.camera.ScreenToWorld(cX, cY)
	s.hoverTileX = tX
	s.hoverTileY = tY
	s.hoverActive = true

	tile := s.level.GetTileAt(tX, tY, s.camera.Z)
	entity := s.level.GetEntityAt(tX, tY, s.camera.Z)
	s.hoverHasEntity = entity != nil

	if tile == nil && entity == nil {
		s.guiManager.ClearHover()
		if s.CursorMode == gui.CursorModeDefault {
			s.SetContext("", "", "")
		} else if tool, ok := s.cursorTools[s.CursorMode]; ok {
			tool.Hover(tX, tY, s.camera.Z)
		}
		s.hoverActive = false
		return
	}

	if tile != nil {
		t := tile.(*world.Tile)
		// Middle slot wins for display (walls, ore, doors). Floor is the fallback
		// for cells where Middle is air/empty (caverns, open surface).
		var def world.TileDefinition
		if !t.Middle.IsEmpty() {
			def = world.TileDefinitions[t.Middle.Type]
		}
		floorName := ""
		if !t.Floor.IsEmpty() {
			floorName = world.TileDefinitions[t.Floor.Type].DisplayName()
		}
		var smells []gui.TileSmell
		for tag, tagMap := range s.level.SmellMap {
			if v := tagMap[world.PackCoord(tX, tY, s.camera.Z)]; v >= 0.1 {
				smells = append(smells, gui.TileSmell{Tag: string(tag), Strength: v})
			}
		}
		resourceAmt := 0
		if !t.Middle.IsEmpty() && world.IsDepositTileName(def.Name) {
			resourceAmt = s.level.ResourceAmountAt(tX, tY, s.camera.Z)
		}
		taskNeeds, taskPaid := s.taskNeedsAt(tX, tY, s.camera.Z)
		s.guiManager.SetHoveredTile(gui.HoveredTileInfo{
			TaskName:       s.taskNamesAt(tX, tY, s.camera.Z),
			TaskNeeds:      taskNeeds,
			TaskPaid:       taskPaid,
			TaskWaiting:    s.taskWaitingAt(tX, tY, s.camera.Z),
			LooseStacks:    looseStacksAt(s.level, tX, tY, s.camera.Z),
			Name:           def.Name,
			FloorName:      floorName,
			X:              tX,
			Y:              tY,
			Z:              s.camera.Z,
			LightLevel:     t.LightLevel,
			Radiation:      int(t.Radiation),
			ResourceAmount: resourceAmt,
			Solid:          def.Solid,
			Water:          def.Water,
			Air:            def.Air,
			Space:          def.Space,
			Smells:         smells,
			Room:           s.roomLine(tX, tY, s.camera.Z),
		})
	}

	s.guiManager.SetHoveredEntity(entity)

	if entity != nil {
		// Register the entity in the Encyclopedia (no-op if already known or
		// no Description). AddKnownEntity returns true exactly once per
		// blueprint, so the message log gets one "Catalogued: …" line per
		// new discovery without any extra dedup state.
		if s.campaign != nil && entity.HasComponent(rlcomponents.Description) {
			if s.campaign.AddKnownEntity(entity.Blueprint) {
				desc := entity.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent)
				name := desc.DisplayName()
				if name == "" {
					name = entity.Blueprint
				}
				message.PostMessage("Encyclopedia", "Catalogued: "+name)
			}
		}
	}

	// An order's hover on radiated ground says so (SetContext adds it).
	s.hoverNote = s.radiationHoverNote(tX, tY, s.camera.Z)
	if s.CursorMode == gui.CursorModeDefault {
		s.updateDefaultContext(tX, tY)
	} else if s.CursorMode == gui.CursorModePatch {
		s.patchContext(tX, tY, s.camera.Z)
	} else if tool, ok := s.cursorTools[s.CursorMode]; ok {
		tool.Hover(tX, tY, s.camera.Z)
	}
	s.hoverNote = ""
}

// updateDefaultContext detects what a Default-mode left-click would do at (tX,tY)
// and updates the HUD context hint accordingly.
func (s *MainState) updateDefaultContext(tX, tY int) {
	if !s.ordersHere() {
		s.observerContext(tX, tY)
		return
	}
	if entity := s.level.GetEntityAt(tX, tY, s.camera.Z); entity != nil {
		if components.IsDefaultAttackTarget(entity) && !s.ownStructure(entity) {
			name := "Enemy"
			if entity.HasComponent(rlcomponents.Description) {
				name = entity.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			}
			s.SetContextEntity("Attack: "+name, "Order "+s.unitsWord()+" to attack this target.", entity)
			return
		}
		if components.IsForageable(entity) {
			name := "Plant"
			if entity.HasComponent(rlcomponents.Description) {
				name = entity.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			}
			s.SetContext("Forage: "+name, forageHint(entity), entity.Blueprint) // DRAFT
			return
		}
		if entity.HasComponent(components.Choppable) {
			name := "Flora"
			if entity.HasComponent(rlcomponents.Description) {
				name = entity.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			}
			s.SetContext("Mine: "+name, "Order "+s.unitsWord()+" to mine this.", entity.Blueprint) // DRAFT
			return
		}
		if entity.HasComponent(rlcomponents.Item) {
			name := "Item"
			if entity.HasComponent(rlcomponents.Description) {
				name = entity.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			}
			s.SetContext("Retrieve: "+name, "Order "+s.unitsWord()+" to pick this up.", entity.Blueprint)
			return
		}
		if entity.HasComponent(components.Bed) {
			name := "Bed"
			if entity.HasComponent(rlcomponents.Description) {
				name = entity.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			}
			s.SetContext("Sleep: "+name, "Order the most wounded idle colonist to rest here.", entity.Blueprint)
			return
		}
		if components.IsColonyWorker(entity, s.colonyName()) {
			name := s.unitWord()
			if entity.HasComponent(rlcomponents.Description) {
				name = entity.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			}
			s.SetContextEntity("Inspect: "+name, "View equipment, inventory, and task filters.", entity)
			return
		}
	}

	if s.clickPatches(s.level.GetEntityAt(tX, tY, s.camera.Z), tX, tY) {
		s.patchContext(tX, tY, s.camera.Z) // a click orders the Patch
		return
	}

	tile := s.level.GetTileAt(tX, tY, s.camera.Z)
	if tile != nil {
		t := tile.(*world.Tile)
		walkable := t.Middle.IsEmpty() || !world.TileDefinitions[t.Middle.Type].Solid
		hasFloor := !t.Floor.IsEmpty()
		if walkable && hasFloor {
			s.SetContext("Move Here", "Send "+s.unitsWord()+" to this location.", "")
			return
		}
	}

	s.SetContext("", "", "")
}

// refreshSaveNames re-reads the saves directory and updates the HUD list. Called
// on the first HUD refresh and after a save (gated by saveNamesDirty, not run
// every frame).
func (s *MainState) refreshSaveNames() {
	metas, err := ListSaves()
	if err != nil {
		return
	}
	names := make([]string, len(metas))
	for i, m := range metas {
		names[i] = m.Name
	}
	s.guiManager.SetSaveNames(names)
}

// populationEntries lists this level's colony workers for the population tab.
func (s *MainState) populationEntries() []gui.PopulationEntry {
	var entries []gui.PopulationEntry
	for _, entity := range s.level.Entities {
		if !components.IsColonyWorker(entity, s.colonyName()) {
			continue
		}
		dc := entity.GetComponent(rlcomponents.Description)
		name := "?"
		if dc != nil {
			name = dc.(*rlcomponents.DescriptionComponent).Name
		}
		state := "idle"
		taskName := ""
		if aiRaw := entity.GetComponent(rlcomponents.AIMemory); aiRaw != nil {
			state = string(aiRaw.(*rlcomponents.AIMemoryComponent).State)
		}
		wc := entity.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
			taskName = string(wc.CurrentTask.Action)
		}
		entries = append(entries, gui.PopulationEntry{Name: name, State: state, Task: taskName, Entity: entity})
	}
	return entries
}

func (s *MainState) refreshHUD() {
	if s.MainSettlement == nil {
		return
	}

	// Count resources held in on-site storage only. Ship hold is separate and
	// managed via the Star Map beam interface.
	// The slots and what each counts are the doctrine's (interface_doctrine.go).
	resources := s.resourceValues()

	for id, count := range resources {
		s.guiManager.UpdateResource(id, count)
	}
	s.guiManager.RefreshPopulationTab(s.populationEntries())

	// The save list only changes when the player saves — don't hit disk every
	// refreshHUD (~2×/sec). Load once, then only when a save marks it dirty.
	if !s.saveNamesLoaded || s.saveNamesDirty {
		s.refreshSaveNames()
		s.saveNamesLoaded = true
		s.saveNamesDirty = false
	}

	var goalLines []string
	goalLines = append(goalLines, s.dateLine())
	if s.campaign != nil {
		active := s.campaign.ActiveQuests()
		if len(active) > 0 {
			goalLines = append(goalLines, "Quests:")
			for _, q := range active {
				goalLines = append(goalLines, fmt.Sprintf("  %s", q.Name))
				goalLines = append(goalLines, fmt.Sprintf("    %s", q.Description))
			}
		}
		if done := s.campaign.CompletedQuests(); len(done) > 0 {
			goalLines = append(goalLines, fmt.Sprintf("Completed quests: %d", len(done)))
		}
	}
	s.guiManager.RefreshGoalsTab(goalLines)
	s.refreshCraftQueue()
	if s.MainSettlement != nil {
		available, locked, completed, inProgress, queue := s.researchSnapshot()
		s.guiManager.SetResearchHull(s.hullLines())
		s.guiManager.RefreshResearchModal(available, locked, completed, inProgress, queue)
	}
}

// taskNeedsAt returns the delivery state of the first cost-bearing task at a tile.
func (s *MainState) taskNeedsAt(x, y, z int) ([]gui.TaskNeed, bool) {
	if s.MainSettlement == nil {
		return nil, false
	}
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.Completed || t.X != x || t.Y != y || t.Z != z {
			continue
		}
		if _, required := workerai.TaskDeliveryTotals(t); required == 0 {
			continue
		}
		needs := workerai.TaskNeeds(t)
		if needs == nil {
			return nil, true
		}
		out := make([]gui.TaskNeed, len(needs))
		for i, n := range needs {
			out[i] = gui.TaskNeed{Blueprint: n.Blueprint, Delivered: n.Delivered, Required: n.Required}
		}
		return out, false
	}
	return nil, false
}

func (s *MainState) refreshCraftQueue() {
	if s.MainSettlement == nil {
		return
	}
	var entries []gui.CraftQueueEntry
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.Action != task_requests.CraftAction || t.Completed {
			continue
		}
		cr, ok := t.Data.(task_requests.CraftRequest)
		if !ok {
			continue
		}
		recipe, found := crafting.GetRecipe(cr.RecipeID)
		if !found {
			continue
		}
		progress := 0.0
		if cr.Required > 0 {
			progress = float64(cr.Progress) / float64(cr.Required)
		}
		var sprite *ebiten.Image
		if ac := factory.GetAppearance(recipe.Output); ac != nil {
			if tex := resource.Textures[ac.Resource]; tex != nil {
				w, h := ac.Size(s.camera.SpriteW)
				sprite = tex.SubImage(image.Rect(ac.SpriteX, ac.SpriteY, ac.SpriteX+w, ac.SpriteY+h)).(*ebiten.Image)
			}
		}
		delivered, required := workerai.TaskDeliveryTotals(t)
		entries = append(entries, gui.CraftQueueEntry{
			Name:      recipe.Name,
			Sprite:    sprite,
			Progress:  progress,
			Delivered: delivered,
			Required:  required,
		})
	}
	s.guiManager.RefreshCraftQueue(entries)
}

// buildEvalContext snapshots the live level into the shared win/quest
// evaluation context.
func (s *MainState) buildEvalContext() objective.EvalContext {
	colonistPop := 0
	entityCounts := map[string]int{}
	resourceCounts := map[string]int{}
	accumulate := func(e *ecs.Entity) {
		if e == nil || e.HasComponent(rlcomponents.Dead) {
			return
		}
		if components.IsColonyWorker(e, s.colonyName()) {
			colonistPop++
		}
		if e.Blueprint != "" {
			entityCounts[e.Blueprint]++
		}
		if e.HasComponent(components.Storage) {
			st := e.GetComponent(components.Storage).(*components.StorageComponent)
			for _, item := range st.Items {
				if item.Blueprint == "" {
					continue
				}
				if item.HasComponent(components.Material) {
					mc := item.GetComponent(components.Material).(*components.MaterialComponent)
					resourceCounts[item.Blueprint] += mc.Quantity
				} else {
					resourceCounts[item.Blueprint]++
				}
				if item.HasComponent(rlcomponents.Food) && !item.HasComponent(components.Material) {
					resourceCounts["food"]++
				}
			}
		}
	}
	// Built structures (research lab, workbenches, storage lockers) live in
	// StaticEntities — scan both so structure_built / resource objectives see
	// them.
	for _, e := range s.level.Entities {
		accumulate(e)
	}
	for _, e := range s.level.StaticEntities {
		accumulate(e)
	}
	return objective.EvalContext{
		Entities:        s.level.Entities,
		Flags:           s.level.Flags,
		SettlementPop:   map[string]int{"colony": colonistPop},
		StructuresBuilt: entityCounts,
		EntityCounts:    entityCounts,
		ResourceCounts:  resourceCounts,
		KnownTechs:      s.knownTechs(),
		Day:             s.day,
	}
}

// collectDatapads recovers any datapad a colonist is standing on: it consumes
// the item and unlocks its (hidden) quest into the available pool, with a
// "new lead" message. Runs every world step so it works in both real-time and
// Rogue mode.
func (s *MainState) collectDatapads() {
	if s.campaign == nil || s.level == nil {
		return
	}
	// Tiles occupied by living colony colonists.
	occupied := map[[3]int]bool{}
	for _, e := range s.level.Entities {
		if !components.IsColonyWorker(e, s.colonyName()) {
			continue
		}
		if !e.HasComponent(rlcomponents.Position) {
			continue
		}
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		occupied[[3]int{pc.GetX(), pc.GetY(), pc.GetZ()}] = true
	}
	if len(occupied) == 0 {
		return
	}
	for _, e := range s.level.Entities {
		if e == nil || !e.HasComponent(components.Datapad) || !e.HasComponent(rlcomponents.Position) {
			continue
		}
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if !occupied[[3]int{pc.GetX(), pc.GetY(), pc.GetZ()}] {
			continue
		}
		dp := e.GetComponent(components.Datapad).(*components.DatapadComponent)
		s.level.RemoveEntity(e)
		if dp.Log {
			s.readStationLog()
			continue
		}
		// A clue left in a structure reads as its own words; the event it
		// belongs to becomes known all the same.
		text, lead := datapadReading(s.campaign, dp)
		s.campaign.RevealDatapad(dp.EventID)
		if key, ok := strings.CutPrefix(dp.EventID, campaign.RivalMissionPad); ok {
			s.campaign.LearnRivalMission(key) // a rival's ship's log: its mission (stage 4)
		}
		if text != "" {
			message.PostMessage("Datapad", "Recovered a datapad: "+text)
			s.campaign.RecordDatapad(s.siteName(), text)
		}
		if q := s.campaign.UnlockQuest(dp.QuestID); q != nil {
			message.PostMessage("Datapad", "Recovered a datapad — new lead: "+lead)
			s.campaign.RecordDatapad(s.siteName(), "New lead: "+lead)
		}
	}
}

// siteName names the location this level is, "" without one.
func (s *MainState) siteName() string {
	if s.campaign != nil {
		if loc := s.campaign.Locations[s.locationID]; loc != nil {
			return loc.Name
		}
	}
	return ""
}

// readStationLog reads a station's log console: every event with an origin
// on this level becomes known, each new one read out.
func (s *MainState) readStationLog() {
	n := 0
	for _, id := range stationLogIDs(s.level) {
		if text, newly := s.campaign.RevealDatapad(id); text != "" {
			n++
			if newly {
				message.PostMessage("Datapad", "Station log: "+text)
				s.campaign.RecordDatapad(s.siteName(), "Station log: "+text)
			}
		}
	}
	message.PostMessage("Datapad", fmt.Sprintf("Recovered the station log: %d records.", n))
}

// evaluateQuests progresses campaign quests against the shared eval context,
// additionally counting the ship hold so "deliver/gather"
// objectives recognise the campaign-wide stockpile.
func (s *MainState) evaluateQuests() {
	if s.campaign == nil {
		return
	}
	ctx := s.buildEvalContext()
	// Resource quests are evaluated against the current site's stockpile only.
	// Players must beam resources to site before a gather quest completes.
	ctx.KilledTargets = s.campaign.KilledTargets

	colony := ""
	if s.wm.noShipLeft() && isStaffed(s) {
		colony = s.locationID // with no ship, a quest here is met by the people here
	}
	for _, q := range s.campaign.EvaluateQuestsAt(ctx, colony) {
		if foundSet(s.level, q) {
			// Derelicts stage 2 (draft): a station found with its power still
			// on meets its Power Restored goal on arrival; nothing was done,
			// so nothing is paid.
			message.PostMessage("Mission", "Quest met: "+q.Name+". It was already so when you came: no reward.") // DRAFT
			continue
		}
		if s.wm != nil {
			s.wm.applyQuestReward(q, s)
		}
		msg := "Quest complete: " + q.Name
		if r := questRewardText(q); r != "" {
			msg += "  (reward: " + r + ")"
		}
		message.PostMessage("Mission", msg)
	}
	s.checkTotalWipe()
}

// checkTotalWipe ends the run in defeat if nobody of the player's is left
// who is awake or can be woken, on any ship or world (runOver). The
// dashboard asks the same as it steps (stepDashboardFrame).
func (s *MainState) checkTotalWipe() {
	if s.wm == nil || !s.wm.checkRunOver() {
		return
	}
	s.teardown()
	s.next = s.wm.takeEnd()
	s.done = true
}

func (s *MainState) drawTasks(screen *ebiten.Image) {
	if s.MainSettlement != nil {
		viewW := s.camera.ViewW()
		viewH := s.camera.ViewH()
		tw := float32(s.camera.TileW)
		th := float32(s.camera.TileH)
		reticle := resource.Textures["task_reticle"]
		for _, t := range s.MainSettlement.Tasks.GetTasks() {
			if t.Completed || t.Z != s.camera.Z {
				continue
			}
			// The reticle sprite is tinted by the task's family
			// (data/task_looks.json); alpha 255 lets the sprite's own alpha
			// define the shape.
			look := taskLook(t)
			tint := look.Color
			// For multi-tile build tasks, highlight the full footprint.
			// t.X/Y is the offset position; startX = t.X - Width/2, startY = t.Y - Height/2.
			fpW, fpH := 1, 1
			if t.Action == task_requests.BuildAction {
				if br, ok := t.Data.(task_requests.BuildRequest); ok {
					if sc := factory.GetSize(br.Type); sc != nil && sc.Width > 0 && sc.Height > 0 {
						fpW, fpH = sc.Width, sc.Height
					}
				}
			}
			startX := t.X - fpW/2
			startY := t.Y - fpH/2
			fill := 1.0
			if delivered, required := workerai.TaskDeliveryTotals(t); required > 0 {
				fill = float64(delivered) / float64(required)
			}
			for dx := 0; dx < fpW; dx++ {
				for dy := 0; dy < fpH; dy++ {
					tx := startX + dx
					ty := startY + dy
					if tx < s.camera.X || tx >= s.camera.X+viewW || ty < s.camera.Y || ty >= s.camera.Y+viewH {
						continue
					}
					sx, sy := s.camera.WorldToScreenF(tx, ty)
					s.drawTaskReticle(screen, reticle, sx, sy, tw, th, tint, fill)
					if dx == 0 && dy == 0 {
						drawTaskIcon(screen, look, sx, sy, tw, th)
					}
				}
			}
		}
	}

	for i, p := range s.roguePath {
		sx, sy := s.camera.WorldToScreenF(p[0], p[1])
		tw := float32(s.camera.TileW)
		th := float32(s.camera.TileH)
		alpha := uint8(45)
		if i == len(s.roguePath)-1 {
			alpha = 80 // destination tile slightly brighter
		}
		vector.DrawFilledRect(screen, sx, sy, tw, th, color.NRGBA{R: 80, G: 200, B: 255, A: alpha}, false)
		vector.StrokeRect(screen, sx, sy, tw, th, 1, color.NRGBA{R: 80, G: 200, B: 255, A: 150}, false)
	}

	if s.hoverActive {
		tw := float32(s.camera.TileW)
		th := float32(s.camera.TileH)
		look, _, moded := s.cursorLook()
		if s.CursorMode == gui.CursorModeBuild && moded {
			// The structure's ghost over its footprint, red where the click
			// would place nothing.
			s.drawBuildGhost(screen, look)
		} else {
			// Single tile: the cursor reticle, tinted with the mode's colour
			// (untinted in the default mode). Frame 1 (index 0) over open
			// ground, frame 2 (index 1) when an entity is under the cursor.
			frame := 0
			if s.hoverHasEntity {
				frame = 1
			}
			tint := color.RGBA{255, 255, 255, 255}
			if moded {
				tint = look.Color
			}
			sx, sy := s.camera.WorldToScreenF(s.hoverTileX, s.hoverTileY)
			s.drawCursorReticle(screen, resource.Textures["cursor_reticle"], frame, sx, sy, tw, th, tint)
		}
	}

	s.drawMarquee(screen)
	s.drawStorePickHighlight(screen)
}

// drawCursorReticle draws one frame of the two-frame cursor reticle sprite
// (frame 0 = open ground, frame 1 = entity under cursor), scaled to fill a
// tile and tinted (white: as drawn).
// Falls back to the subtle white square + outline if the sprite isn't loaded.
func (s *MainState) drawCursorReticle(screen, img *ebiten.Image, frame int, sx, sy, tw, th float32, tint color.RGBA) {
	if img == nil {
		vector.DrawFilledRect(screen, sx, sy, tw, th, color.NRGBA{R: tint.R, G: tint.G, B: tint.B, A: 30}, false)
		vector.StrokeRect(screen, sx, sy, tw, th, 1, color.NRGBA{R: tint.R, G: tint.G, B: tint.B, A: 70}, false)
		return
	}
	fw := img.Bounds().Dx() / 2 // two frames laid out horizontally
	fh := img.Bounds().Dy()
	if fw == 0 || fh == 0 {
		return
	}
	sub := img.SubImage(image.Rect(frame*fw, 0, frame*fw+fw, fh)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(tw)/float64(fw), float64(th)/float64(fh))
	op.GeoM.Translate(float64(sx), float64(sy))
	op.ColorScale.ScaleWithColor(tint)
	screen.DrawImage(sub, op)
}

// taskReticleUnpaidAlpha dims the part of a reticle whose materials haven't arrived.
const taskReticleUnpaidAlpha = 0.4

// reticleUnpaidRows returns how many rows from the top of a reticle of the given
// height stay dimmed at a delivery fill of 0..1; the paid part fills bottom-up.
func reticleUnpaidRows(height int, fill float64) int {
	if fill >= 1 {
		return 0
	}
	if fill <= 0 {
		return height
	}
	return height - int(float64(height)*fill)
}

// drawTaskReticle draws the tinted task-location reticle sprite at screen
// (sx,sy), scaled to fill one tile, as a gauge of the task's delivery fill: full
// brightness for what's paid, dimmed for the rest. If the sprite isn't loaded it
// falls back to a tinted square + outline so indicators still render.
func (s *MainState) drawTaskReticle(screen, img *ebiten.Image, sx, sy, tw, th float32, tint color.RGBA, fill float64) {
	if img == nil {
		vector.DrawFilledRect(screen, sx, sy, tw, th, color.RGBA{tint.R, tint.G, tint.B, 40}, false)
		unpaid := float32(reticleUnpaidRows(int(th), fill))
		vector.DrawFilledRect(screen, sx, sy+unpaid, tw, th-unpaid, color.RGBA{tint.R, tint.G, tint.B, 40}, false)
		vector.StrokeRect(screen, sx, sy, tw, th, 1, color.RGBA{tint.R, tint.G, tint.B, 200}, false)
		return
	}
	bounds := img.Bounds()
	iw, ih := bounds.Dx(), bounds.Dy()
	if iw == 0 || ih == 0 {
		return
	}
	unpaid := reticleUnpaidRows(ih, fill)
	draw := func(rows image.Rectangle, top int, alpha float32) {
		if rows.Empty() {
			return
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(0, float64(top))
		op.GeoM.Scale(float64(tw)/float64(iw), float64(th)/float64(ih))
		op.GeoM.Translate(float64(sx), float64(sy))
		op.ColorScale.ScaleWithColor(tint)
		op.ColorScale.ScaleAlpha(alpha)
		screen.DrawImage(img.SubImage(rows).(*ebiten.Image), op)
	}
	split := bounds.Min.Y + unpaid
	draw(image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, split), 0, taskReticleUnpaidAlpha)
	draw(image.Rect(bounds.Min.X, split, bounds.Max.X, bounds.Max.Y), unpaid, 1)
}

// drawMarquee renders the live drag-select (Dig, Mine, Forage, Patch): a
// translucent fill over each on-screen tile in the box plus a single outline
// around the whole rectangle, in the mode's colour from the task looks table,
// which the squares it leaves share.
func (s *MainState) drawMarquee(screen *ebiten.Image) {
	if !s.marqueeActive {
		return
	}
	// The mode's colour (data/task_looks.json), the same as the squares
	// the drag leaves.
	look, _, ok := s.cursorLook()
	if !ok {
		return
	}
	fill, border := lookFill(look), lookEdge(look)
	minX, maxX := minMax(s.marqueeStartX, s.marqueeEndX)
	minY, maxY := minMax(s.marqueeStartY, s.marqueeEndY)
	tw := float32(s.camera.TileW)
	th := float32(s.camera.TileH)
	viewW := s.camera.ViewW()
	viewH := s.camera.ViewH()
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if x < s.camera.X || x >= s.camera.X+viewW || y < s.camera.Y || y >= s.camera.Y+viewH {
				continue
			}
			sx, sy := s.camera.WorldToScreenF(x, y)
			vector.DrawFilledRect(screen, sx, sy, tw, th, fill, false)
		}
	}
	sx, sy := s.camera.WorldToScreenF(minX, minY)
	w := float32(maxX-minX+1) * tw
	h := float32(maxY-minY+1) * th
	vector.StrokeRect(screen, sx, sy, w, h, 2, border, false)
}

// drawStorePickHighlight renders a yellow halo over the tile of the item
// picked in Phase 1 of Store mode, on top of the SelectedComponent's sprite
// brightening.
func (s *MainState) drawStorePickHighlight(screen *ebiten.Image) {
	item := s.storeTool.item
	if item == nil || !item.HasComponent(rlcomponents.Position) {
		return
	}
	pc := item.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if pc.GetZ() != s.camera.Z {
		return
	}
	tw := float32(s.camera.TileW)
	th := float32(s.camera.TileH)
	sx, sy := s.camera.WorldToScreenF(pc.GetX(), pc.GetY())

	stroke := color.RGBA{R: 255, G: 220, B: 60, A: 220}
	vector.DrawFilledRect(screen, sx, sy, tw, th, color.RGBA{R: 255, G: 220, B: 60, A: 60}, false)
	vector.StrokeRect(screen, sx, sy, tw, th, 3, stroke, false)
	vector.StrokeRect(screen, sx+2, sy+2, tw-4, th-4, 1, stroke, false)
}

// plazaIntn is the plaza search's random source: the global one in the game;
// tests swap in a seeded one so two builds of a site land in the same place.
var plazaIntn = rand.Intn

// findStartingPlaza picks a spawn anchor with `slots` adjacent standable
// tiles in a horizontal row, preferring region anchors emitted by terrain
// primers ("starting_floor", "starting_asteroid", "station_hub"), then the
// landing reserve generation picked before any feature (the nearest fit
// inside its box: a later tree or lava lake may have taken its centre). Falls
// back to a random scan at preferZ. Returns (centerX, centerY, z); x = -1 if
// no valid plaza was found.
func findStartingPlaza(level *world.Level, preferZ, slots int) (int, int, int) {
	for _, tag := range []string{"starting_floor", "starting_asteroid", "station_hub"} {
		for _, p := range level.Regions[tag] {
			if cx, cy, ok := tryPlaza(level, p[0], p[1], p[2], slots); ok {
				return cx, cy, p[2]
			}
		}
	}
	if lx, ly, lz, ok := generation.Landing(level); ok {
		half := generation.Budget().LandingHalf
		for r := 0; r <= half; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					if max(abs(dx), abs(dy)) != r {
						continue
					}
					if cx, cy, ok := tryPlaza(level, lx+dx, ly+dy, lz, slots); ok {
						return cx, cy, lz
					}
				}
			}
		}
	}
	w, h := level.GetWidth(), level.GetHeight()
	for i := 0; i < 1000; i++ {
		x := plazaIntn(w)
		y := plazaIntn(h)
		if cx, cy, ok := tryPlaza(level, x, y, preferZ, slots); ok {
			return cx, cy, preferZ
		}
	}
	return -1, -1, preferZ
}

func tryPlaza(level *world.Level, x, y, z, slots int) (int, int, bool) {
	half := slots / 2
	for i := -half; i < slots-half; i++ {
		if !isStandable(level, x+i, y, z) {
			return 0, 0, false
		}
	}
	return x, y, true
}

func isStandable(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil {
		return false
	}
	if t.IsSolid() || t.IsWater() {
		return false
	}
	if world.IsSpaceTile(t) {
		return false
	}
	if level.GetEntityAt(x, y, z) != nil {
		return false
	}
	return true
}

// openInspector opens the read-only entity inspector on e.
func (s *MainState) openInspector(e *ecs.Entity) {
	if s.inspector == nil {
		s.inspector = newEntityInspector()
	}
	s.inspector.canWake = s.wakeReason
	s.inspector.onWake = s.wakeFromInspector
	s.inspector.sleepers = s.podCandidates
	s.inspector.onSleep = s.sleepFromInspector
	s.inspector.onSow = nil
	s.inspector.onSlaughter = nil
	s.inspector.onLaunch = nil
	s.inspector.onPrisoner, s.inspector.prisonerInfo, s.inspector.moveTo, s.inspector.brigInfo = nil, nil, nil, nil
	if s.wm != nil {
		s.inspector.brigInfo = s.wm.brigLines
	}
	if s.wm != nil && s.ordersHere() {
		s.inspector.onPrisoner = s.wm.prisonerAction
		s.inspector.prisonerInfo = s.wm.prisonerLines
		s.inspector.moveTo = s.wm.moveToTitle
	}
	if s.MainSettlement != nil && s.campaign != nil {
		s.inspector.onSow = s.sowFromInspector
		s.inspector.onSlaughter = s.slaughterFromInspector
		if s.ordersHere() && !s.aboardShip() {
			s.inspector.onLaunch = s.launchFromConsole
		}
	}
	previewLevel = s.level // a sleeper's job lean is weighed here
	s.inspector.Open(s.campaign, s.level, e)
}

// inspectorUp reports whether the entity inspector is open.
func (s *MainState) inspectorUp() bool { return s.inspector != nil && s.inspector.Visible }

// observerContext is the default cursor's hint in observer mode: no
// colonists to order, so a click on an entity inspects it (a datapad reads),
// and an empty tile does nothing. DRAFT text: the owner rewrites it.
func (s *MainState) observerContext(tX, tY int) {
	e := s.level.GetEntityAt(tX, tY, s.camera.Z)
	if e == nil {
		for _, se := range s.level.StaticEntities {
			if pc, ok := entityPos(se); ok && pc.GetX() == tX && pc.GetY() == tY && pc.GetZ() == s.camera.Z {
				e = se
				break
			}
		}
	}
	switch {
	case e == nil:
		s.SetContext("", "", "")
	case e.HasComponent(components.Datapad):
		s.SetContext("Read: "+entityDisplayLabel(e), "Click to read it.", e.Blueprint)
	default:
		s.SetContextEntity("Inspect: "+entityDisplayLabel(e), "Click to see its stats and inventory.", e)
	}
}

// foundSet reports whether q waits on a level flag the place already had
// set when it was found (generation.FoundSuffix: a station's grid still
// live), not one the player's people set.
func foundSet(level *world.Level, q *campaign.Quest) bool {
	if level == nil || q == nil || q.Objective.Trigger != objective.TriggerFlagSet || q.Objective.Flag == "" {
		return false
	}
	v, ok := level.Flags[q.Objective.Flag+generation.FoundSuffix]
	return ok && v != nil && v != 0.0 && v != false && v != ""
}

// foundSettlement makes the level's colony settlement, name, at (x, y, z).
func (s *MainState) foundSettlement(name string, x, y, z int) {
	s.MainSettlement = settlement.NewSettlement(x, y, z)
	oldName := s.MainSettlement.Name
	s.MainSettlement.Name = name
	delete(settlement.Settlements, oldName)
	settlement.Settlements[name] = s.MainSettlement
}

// foundSettlementLate makes the colony settlement of a level that had no
// landing spot when it was built (a ship's deck: the hull alone, stamped
// after, multiple_ships_plan.md decision 17), as a level's first build does.
func (s *MainState) foundSettlementLate() {
	if s.MainSettlement != nil || s.level == nil {
		return
	}
	x, y, z := findStartingPlaza(s.level, s.level.SurfaceZ, 5)
	if x == -1 {
		return
	}
	name := s.settlementCfg.ColonyName
	if name == "" {
		name = s.settlementCfg.Name
	}
	if name == "" {
		name = "Colony Alpha"
	}
	s.camera.CenterOn(x, y, z)
	s.foundSettlement(name, x, y, z)
}
