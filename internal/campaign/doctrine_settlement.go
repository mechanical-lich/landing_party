package campaign

import (
	"encoding/json"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"math"

	"github.com/mechanical-lich/landing_party/internal/construction"
)

// The player's settlement reads from a doctrine too (phase C0,
// docs/brainstorm/enemy_factions_plan.md, "Playable races"): the build menu,
// the research tree, the printer units, the crafting recipes and the starting
// crew are the doctrine's settlement block. The "colony" doctrine reproduces
// the game as it was before doctrines; a playable race is another doctrine
// with the same block, chosen by GenOptions.Doctrine.

// DoctrineSettlement is what a settlement run by the doctrine can do. The
// lists name entries of the shared content files, so one file serves every
// race: buildables are data/build.json keys, research data/research.json
// keys, units and recipes data/crafting_recipes.json keys.
type DoctrineSettlement struct {
	// Interface is what the player's HUD and modals show for this doctrine
	// (phase F step 2; doctrine_interface.go). Absent: the colony's as it was.
	Interface *DoctrineInterface `json:"interface,omitempty"`
	// Crew is the starting crew's composition (SeedShipCrew).
	Crew []DoctrineCrew `json:"crew"`
	// Needs is whether the crew eats and sleeps (a race that does not skips
	// the needs system). Declared for the race table; the crew blueprints
	// carry the component, and nothing reads the flag until phase F.
	Needs bool `json:"needs"`
	// BuildMenu is the build menu's categories in order. Each lists the
	// build.json entries of its category that are in Buildables (by order,
	// then name); "orders" holds the cursor modes, bound in code.
	BuildMenu  []DoctrineMenuCategory `json:"build_menu"`
	Buildables []string               `json:"buildables"`
	// Research is the tree the settlement can research.
	Research []string `json:"research"`
	// Units are the recipes that make a unit (a printed colonist, a robot);
	// Recipes the rest. Together they are what the crafting modals offer.
	Units   []string `json:"units"`
	Recipes []string `json:"recipes"`
	// Camp is how a rival's camp is laid on its level (phase D; nil: the
	// bunker room every settlement doctrine had in C2).
	Camp *DoctrineCamp `json:"camp,omitempty"`
	// Director is how the faction director runs this settlement (phase C1;
	// internal/director): observer mode for the player's, later the AI's.
	Director *DoctrineDirector `json:"director,omitempty"`
	// Diet is the material tags its workers eat besides food, one item of
	// a stack at a time (the hive: biomass). hive_plan.md.
	Diet []string `json:"diet,omitempty"`
	// Pod is how a typed body matures (the hive: hive_rework_plan.md, b);
	// nil for a doctrine whose bodies do not.
	Pod *DoctrinePod `json:"pod,omitempty"`
	// Spawn is how its bodies are born (the hive's Mother Plants spawning
	// Crawlers); nil for none.
	Spawn *DoctrineSpawn `json:"spawn,omitempty"`
	// Walls are its regrowing walls (the hive's plant walls); nil for none.
	Walls *DoctrineWalls `json:"walls,omitempty"`
	// Larvae is the larva timer (the hive's grey eggs); nil for none.
	Larvae *DoctrineLarvae `json:"larvae,omitempty"`
	// Converts is the settlement's direct conversion (materials_plan.md,
	// decisions 4 and 8): a material its stores take in (by blueprint) and
	// the material it becomes there, unit for unit, with nobody to staff it
	// (the hive's pools and the autonz' lockers turn wood and fruit into
	// biomass). The director's mine rung counts a source that drops one as
	// yielding what it becomes.
	Converts map[string]string `json:"converts,omitempty"`
	// KillDrops are items a kill by one of its workers drops into the
	// killer's bag, on top of the victim's own drops (corpses as biomass).
	KillDrops map[string]int `json:"kill_drops,omitempty"`
	// StartStock is a settlement's feedstock when it first materialises and
	// its record holds none (the autonz' node: little metal, much biomass;
	// autonz_materials_plan.md); nil for none.
	StartStock map[string]int `json:"start_stock,omitempty"`
	// Bloom is a choppable that grows on the settlement's floor (the
	// hive's resin bloom: open question 7's farm), nil for none.
	Bloom *DoctrineBloom `json:"bloom,omitempty"`
	// StoragePocket: every container the settlement owns on a level is a
	// door onto one shared inventory (the greys; greyish_plan.md, "The
	// storage pocket"); the last door destroyed spills it.
	StoragePocket bool `json:"storage_pocket,omitempty"`
	// Ship is the player's ship's shape (phase F step 6c; greyish_plan.md,
	// "The saucer"): nil or layout "grid" is the colony's grid of rooms.
	Ship *DoctrineShip `json:"ship,omitempty"`
	// Ground is the structures a ship settlement builds on the ground (the
	// greys' armory, array and emitters; greyish_plan.md, "Structures"):
	// Built counts them, ShipBuilt predicts them, and on lift-off each is
	// replaced by its Wrecks entry. Modules (the hull tier's) are packed.
	Ground []string          `json:"ground,omitempty"`
	Wrecks map[string]string `json:"wrecks,omitempty"`
	// GearFloor is the gear an abstract ship's bodies are assumed to hold
	// (the autonz' stock floor precedent; greyish_plan.md, open question
	// 12): used when the record has no Gear.
	GearFloor []DoctrineGear `json:"gear_floor,omitempty"`
}

// DoctrineGear: one Item per body of Types, once RequiresTech is known (""
// always) and while UnlessTech is not.
type DoctrineGear struct {
	Types        []string `json:"types"`
	Item         string   `json:"item"`
	RequiresTech string   `json:"requires_tech,omitempty"`
	UnlessTech   string   `json:"unless_tech,omitempty"`
}

// DoctrineBloom: every EveryTicks a Blueprint grows on an open tile of the
// settlement's conversion floor within its radius, while fewer than one per
// PerTiles such tiles stand.
type DoctrineBloom struct {
	Blueprint  string `json:"blueprint"`
	EveryTicks int    `json:"every_ticks"`
	PerTiles   int    `json:"per_tiles"`
}

// DoctrinePod is how a body matures: it walks onto a tile whose floor is
// one of Floor and, after Ticks there, becomes a Blueprint pod (a feed
// station); fed, the pod's sprite moves FedDX along the sheet.
type DoctrinePod struct {
	Blueprint string   `json:"blueprint"`
	Ticks     int      `json:"ticks"`
	Floor     []string `json:"floor,omitempty"`
	FedDX     int      `json:"fed_dx,omitempty"`
}

// DoctrineLarvae is a settlement's larva timer: a Blueprint larva appears
// beside each of its Stations every EveryTicks, while the settlement holds
// fewer than Cap + PerCluster per standing Stations[1:] structure (the egg
// clusters).
type DoctrineLarvae struct {
	Blueprint  string   `json:"blueprint"`
	EveryTicks int      `json:"every_ticks"`
	Cap        int      `json:"cap"`
	PerCluster int      `json:"per_cluster"`
	Stations   []string `json:"stations"`
}

// DoctrineCamp is a stamped camp: a structure script and its params at the
// presence's centre (the greyish: their landed saucer), the settlement's
// storage claimed inside it, and Station placed by its centre.
type DoctrineCamp struct {
	Stamp   string         `json:"stamp"`
	Params  map[string]any `json:"params,omitempty"`
	W       int            `json:"w"`
	H       int            `json:"h"`
	Station string         `json:"station,omitempty"`
	// Staged: the camp is the presence's stage stamp (phase E, the autonz'
	// node then hub), stamped again over the last when the stage rises;
	// Stamp is then unused.
	Staged bool `json:"staged,omitempty"`
	// Storage is the blueprint a staged camp places when its stamp holds no
	// storage (the hive's biomass pool; default a storage locker).
	Storage string `json:"storage,omitempty"`
	// Modules: the camp's stations are the landed ship's hull-tier modules
	// (phase E4, the greys), not Station.
	Modules bool `json:"modules,omitempty"`
}

// DoctrineDirector is a settlement director's table. Priorities are walked
// in order every EveryTicks ticks: an unmet entry orders its next step. The
// ones that spend materials (build, research, craft) share MaxOpen open
// orders, so the higher ones get the stock first; mining and hauling run
// beside them.
type DoctrineDirector struct {
	EveryTicks int `json:"every_ticks"`
	MaxOpen    int `json:"max_open"`
	// Radius is how far from the settlement centre it builds, and counts
	// structures as its own.
	Radius int `json:"radius"`
	// Reach is how far it looks for deposits to mine and loose things to haul.
	Reach int `json:"reach"`
	// MaxMines is the most mining orders it keeps open per resource;
	// MaxHauls the most haul orders.
	MaxMines int `json:"max_mines"`
	MaxHauls int `json:"max_hauls"`
	// StuckTicks: an order of its own that has made no progress for this
	// long is cancelled (the Cancel Task order) and its site avoided.
	StuckTicks int `json:"stuck_ticks"`
	// DigDepth is how many levels below the centre it digs for a resource
	// that no reachable face yields (0: it never digs); DigReach how far from
	// the centre, across, it looks for that ore below and tunnels to it.
	DigDepth int `json:"dig_depth,omitempty"`
	DigReach int `json:"dig_reach,omitempty"`
	// MaxHunts is the most hunting orders it keeps open (phase D; default
	// 2); HuntTicks how long one may run before it is called off (default
	// 750); HuntReach how far from the centre it hunts (default twice
	// Reach: game wanders).
	MaxHunts  int `json:"max_hunts,omitempty"`
	HuntTicks int `json:"hunt_ticks,omitempty"`
	HuntReach int `json:"hunt_reach,omitempty"`
	// PrintMaterials is how a printing doctrine with materials chooses a
	// print's (the autonz), nil: every print its first material.
	PrintMaterials *DirectorPrintMaterials `json:"print_materials,omitempty"`
	Priorities     []DirectorPriority      `json:"priorities"`
}

// DirectorPrintMaterials: a print is the first material in Order whose cost
// the free stock covers with Reserve left of every resource it spends (metal
// ore kept for wire, structures and research), else the last
// (Doctrine.AvailablePrint; autonz_materials_plan.md, "The director"). A
// station whose material was chosen on its panel (a player's) prints that
// instead.
type DirectorPrintMaterials struct {
	Order   []string       `json:"order"`
	Reserve map[string]int `json:"reserve,omitempty"`
}

// DirectorRaid is a raid rung (phase D): a hostile faction settlement sends
// a party against the player's nearest colonist (or a storage container of
// the player's that can be hit) when it has enough fighters, then calls it
// off. Neutral settlements, and the player's own, never raid.
type DirectorRaid struct {
	// Fighters is the armed workers wanted before a raid at aggression 5;
	// the threshold scales by 5 / aggression (an aggression 8 faction goes
	// with fewer, a timid one waits for more), at least 1.
	Fighters int `json:"fighters"`
	// Party is the most attack orders a raid gives (at most the fighters).
	Party int `json:"party"`
	// CooldownTicks between raids at aggression 5, scaled the same way;
	// MaxTicks a raid may run before the party is called home.
	CooldownTicks int `json:"cooldown_ticks"`
	MaxTicks      int `json:"max_ticks"`
	// Reach is how far from the settlement centre it looks for a target.
	Reach int `json:"reach"`
	// Home is how many workers a raid leaves at the camp (at least 1).
	Home int `json:"home,omitempty"`
	// Roles: only workers whose crew role is one of these fight (the
	// greyish send their soldiers); none: any worker.
	Roles []string `json:"roles,omitempty"`
	// Unarmed: every worker counts as a fighter (a race that fights with
	// what it is born with); otherwise only workers holding a weapon, and
	// the rung equips stored weapons first.
	Unarmed bool `json:"unarmed,omitempty"`
	// Scouted: only once a scout has seen the player's colony (the hive's
	// contact; hive_plan.md).
	Scouted bool `json:"scouted,omitempty"`
	// Leader: once the settlement can raise this type (the autonz' warden),
	// a party forms only around one of them, which leads it.
	Leader string `json:"leader,omitempty"`
}

// DirectorGuard: workers of Roles hold posts Post tiles out from the
// centre; a hostile within Radius of the centre is set upon by every one,
// and they go back to their posts once it is dead or gone.
type DirectorGuard struct {
	Roles  []string `json:"roles"`
	Radius int      `json:"radius"`
	Post   int      `json:"post"`
	// Posts: one guard holds beside each standing structure of this
	// blueprint instead of a ring (the autonz' sentinels at defence pylons).
	Posts string `json:"posts,omitempty"`
	// Reach: a guard is set only on a hostile within this many tiles of
	// itself (the hive's ranged line holds its ring and shoots); 0: any.
	Reach int `json:"reach,omitempty"`
}

// DirectorDeploy: while fewer of the As structure stand than the stage
// holds, a unit of Type is printed if none is idle, then walked to a wired
// tile at least Edge from the centre, toward the nearest site its signal
// could reach, and deployed there (the autonz' relay drone; autonz_plan.md).
type DirectorDeploy struct {
	Type string `json:"type"`
	As   string `json:"as"`
	Edge int    `json:"edge"`
}

// DirectorLaunch: on a day the launcher would fire (Site.LaunchReady),
// the shot's bodies (the economy types first) walk to stand within Walk
// tiles of the spire, where the day's live rule takes them.
type DirectorLaunch struct {
	Walk int `json:"walk"`
	// At names the structure the bodies walk to (the autonz' signal_core;
	// default the doctrine's launcher); Roles, when set, are the only roles
	// sent, in order of preference (wire placers, then relay drones).
	At    string   `json:"at,omitempty"`
	Roles []string `json:"roles,omitempty"`
}

// DirectorPatrol: idle workers of Roles are sent to a waypoint on a ring
// Radius from the centre every EveryTicks.
type DirectorPatrol struct {
	Roles      []string `json:"roles"`
	Radius     int      `json:"radius"`
	EveryTicks int      `json:"every_ticks"`
}

// DirectorExcavate: workers of Roles dig the rock nearest the centre within
// Radius when the convert rung found nothing to lay its floor on.
type DirectorExcavate struct {
	Roles  []string `json:"roles"`
	Radius int      `json:"radius"`
}

// DirectorPriority is one rung of the needs ladder. Exactly one of Build,
// Research, Craft, Mine, Haul, Dig, Convert, Hunt, Raid and Grow says what it orders:
//   - build: a build.json key, wanted Min + PerColonist * colonists times
//     within Radius (built, or ordered);
//   - research: the next tech of the settlement's tree, one at a time, at a
//     research building;
//   - craft: a recipe, at its station, until Min + PerColonist * colonists
//     of its output are stored or carried;
//   - mine: resource -> stock wanted in storage; mines deposits and chops
//     what drops it until then;
//   - haul: "food" (or a blueprint): loose items of it brought into storage;
//   - dig: for each resource a mine rung wanted and found no face for, the
//     next order toward ore below (DigDepth, DigReach). Where it sits in
//     the ladder is what it may spend on stairs: what the rungs above it
//     left, and the rest of the shaft is held back from the rungs below;
//   - hunt: "food": attack orders on creatures that drop food (critters),
//     nearest first, until Min + PerColonist * colonists food items are
//     stored or carried (the haul rung brings the drops home), and the
//     doctrine's food recipe crafted (its input chopped or mined first),
//     once someone's hunger reaches Hunger;
//   - raid: see DirectorRaid;
//   - grow: see Grow;
//   - convert: a floor tile; ConvertAction orders on the reachable ground
//     nearest the centre until Min + PerColonist * colonists tiles within
//     Radius are it (the conversion economy; no doctrine uses it yet).
type DirectorPriority struct {
	// Group is the rung group a player may take over (interface.groups;
	// phase F step 3): taken over, the director skips the rung.
	Group    string         `json:"group,omitempty"`
	ID       string         `json:"id"`
	Build    string         `json:"build,omitempty"`
	Research bool           `json:"research,omitempty"`
	Craft    string         `json:"craft,omitempty"`
	Mine     map[string]int `json:"mine,omitempty"`
	Haul     string         `json:"haul,omitempty"`
	Dig      bool           `json:"dig,omitempty"`
	Convert  string         `json:"convert,omitempty"`
	Hunt     string         `json:"hunt,omitempty"`
	// Grow: bio-print the doctrine's units at their station until the crew
	// reaches the site's crew cap (a ship's tier), the type most under its
	// crew share first (phase D, the greyish). `true` in the file, or (a
	// typed doctrine, the hive) an object naming a type to keep at Min +
	// Share x bodies (hive_plan.md, "The director table").
	Grow *DirectorGrow `json:"grow,omitempty"`
	// Hunger: a hunt rung acts once the hungriest colonist's hunger reaches
	// this (0: always), so the opening's builds come first.
	Hunger int           `json:"hunger,omitempty"`
	Raid   *DirectorRaid `json:"raid,omitempty"`
	// The hive's rungs (hive_plan.md, "The director table"): Guard holds
	// its guards at posts round the heart and sets them on a hostile inside
	// the radius; Launch walks a shot's bodies to the spire on a day the
	// launcher would fire; Patrol sends scouts round a ring (a scout seeing
	// the player's colony records contact); Excavate digs rock near the
	// heart when resin has no floor to spread on.
	Guard    *DirectorGuard    `json:"guard,omitempty"`
	Launch   *DirectorLaunch   `json:"launch,omitempty"`
	Patrol   *DirectorPatrol   `json:"patrol,omitempty"`
	Excavate *DirectorExcavate `json:"excavate,omitempty"`
	Deploy   *DirectorDeploy   `json:"deploy,omitempty"`
	// Mature matures bodies into a type in pods (the hive rework:
	// hive_rework_plan.md, i; a pod orders its own feed: the game's pod
	// step); WhenFull: a build rung builds only while the bodies stand at the
	// spawn cap and the cap is under the site's capacity (the Hive Node).
	Mature   *DirectorMature `json:"mature,omitempty"`
	WhenFull bool            `json:"when_full,omitempty"`
	// Ring: a build rung's sites lie on the ring this far out from the
	// centre (the hive's plant walls round its Mother Plant).
	Ring int `json:"ring,omitempty"`
	// Reforge: the reforge rung (the autonz: autonz_materials_plan.md,
	// "Reforging"): one body at a time, the fleshiest first, is sent to
	// reforge one step toward metal when the free stock covers it with the
	// print_materials reserve left.
	Reforge bool `json:"reforge,omitempty"`
	// ConvertOrigins: the convert rung works outward from the centre and
	// from each standing structure of these blueprints (the autonz'
	// converter nodes).
	ConvertOrigins []string `json:"convert_origins,omitempty"`
	// AtCap: the convert rung keeps laying while the crew is at its crew
	// cap, whatever its want (the autonz, whose cap is its conversion).
	AtCap       bool    `json:"at_cap,omitempty"`
	Min         int     `json:"min,omitempty"`
	PerColonist float64 `json:"per_colonist,omitempty"`
	// StageMin: the rung runs only once the presence has reached this stage
	// (the hive's chamber at the nest, its spire at the launcher stage).
	StageMin int `json:"stage_min,omitempty"`
	// StayLeft: the rung runs only while a landed ship has at least this
	// many days of its stay left (phase E4, the greys' ground structures);
	// TierMin only from this hull tier.
	StayLeft int `json:"stay_left,omitempty"`
	TierMin  int `json:"tier_min,omitempty"`
	// UnlessTech: the rung stops once the settlement knows this tech (the
	// greys' pistols once rifles are known).
	UnlessTech string `json:"unless_tech,omitempty"`
	// After: the rung waits until a structure of this blueprint stands
	// (materials stage 3: the colony's smelter after its lab, so the two
	// builds do not share the labourers).
	After string `json:"after,omitempty"`
	// Until: the rung stops once a structure of this blueprint stands or
	// is ordered (materials stage 4: the colony makes machine parts for
	// its gun bench, and no more once the bench is under way).
	Until string `json:"until,omitempty"`
	// People: the rung runs only when the colony's workers are people (a
	// life, or since farming stage 4 a human of a crew with none: a rival
	// colony's, the observer run's). Farm work is a person's, so a crew of
	// robots builds no vat it cannot work (the full soaks' food, 2026-12-06).
	People bool `json:"people,omitempty"`
	// Near "mines": a build rung of a storage container wants one standing
	// within 8 tiles of the open mine orders on ore (their nearest; below
	// the camp or beyond its radius; never a plant), and builds it
	// on open ground there that is no corridor (the greys' pocket doors by
	// their far, deep mines, so haulers drop ore at the nearest door).
	Near string `json:"near,omitempty"`
	// Reserve: a spending rung (grow, build, craft) orders only from what
	// is above this share of a ship's hold target (the greys go home with
	// something; greyish_plan.md, "Economy").
	Reserve float64 `json:"reserve,omitempty"`
	// PerRole: a craft rung's want is this many per living body of each
	// role (held, worn, carried and stored items all count), in place of
	// Min + PerColonist.
	PerRole map[string]int `json:"per_role,omitempty"`
	// Arm: see DirectorArm.
	Arm *DirectorArm `json:"arm,omitempty"`
	// Farm: the farming rung (farming stage 4): see DirectorFarm.
	Farm *DirectorFarm `json:"farm,omitempty"`
}

// DirectorFarm is the settlement director's farming rung (farming_plan.md,
// stage 4): where its site grows a food crop it researches CropTech, forages
// seed from the wild plants within Reach and builds Plot until PlotsPerColonist
// stand (at least MinPlots); where a kept species is wild within Reach it
// researches AnimalTech, lays a pen of Pen ground (w, h) fenced with Fence,
// a Gate in its top side and a Trough in its middle, and catches animals
// into it while the stores hold CatchFeed feed for each one penned and one
// more. A tech's cost the stores cannot cover is made by Make (an item: a
// recipe, whose station it builds first: biomass from algae at the
// digester). All numbers are DRAFT.
type DirectorFarm struct {
	CropTech         string            `json:"crop_tech"`
	Plot             string            `json:"plot"`
	PlotsPerColonist float64           `json:"plots_per_colonist"`
	MinPlots         int               `json:"min_plots"`
	Forage           int               `json:"forage"`
	Reach            int               `json:"reach"`
	AnimalTech       string            `json:"animal_tech,omitempty"`
	Trough           string            `json:"trough,omitempty"`
	Fence            string            `json:"fence,omitempty"`
	Gate             string            `json:"gate,omitempty"`
	Pen              [2]int            `json:"pen,omitempty"`
	Catch            int               `json:"catch,omitempty"`
	CatchFeed        int               `json:"catch_feed,omitempty"`
	Make             map[string]string `json:"make,omitempty"`
}

// DirectorArm: each worker of Roles with no weapon in hand takes the best
// stored weapon (by expected damage), with Best one better than what it
// holds, and with Armour stored armour for each empty armour slot (the
// greys' armed soldiers; greyish_plan.md, "The director table").
type DirectorArm struct {
	Roles  []string `json:"roles"`
	Armour bool     `json:"armour,omitempty"`
	Best   bool     `json:"best,omitempty"`
}

// Want is how many the entry wants for a settlement of colonists.
func (p DirectorPriority) Want(colonists int) int {
	return p.Min + int(math.Ceil(p.PerColonist*float64(colonists)))
}

// DirectorGrow is a grow rung. Type "" grows the crew to its cap (the
// greyish: the crew share; a typed doctrine: the type most under the stage's
// mix among unlocked types); a Type keeps that type's bodies (adults, young
// and eggs) at Min + Share x bodies.
type DirectorGrow struct {
	Type  string  `json:"type,omitempty"`
	Min   int     `json:"min,omitempty"`
	Share float64 `json:"share,omitempty"`
	// Reserve is the stock per body an egg must leave behind (a hungry hive
	// feeds before it breeds); in the economy's resource.
	Reserve float64 `json:"reserve,omitempty"`
	// Per: with Type, one of the type for each standing structure of this
	// blueprint within the radius (the greys' lancer at each emitter), in
	// place of Min + Share, printed over the crew cap (the crew is at its
	// cap long before the posts stand).
	Per string `json:"per,omitempty"`
}

// DirectorMature is a mature rung: with Type, mature a body into it while
// that type is under Min + Share x bodies (None: only while none stands, a
// Mother Plant to replace a lost one); without, the type most under the
// stage's mix among Only (when set). The body is the idle one nearest the
// centre of a type that matures into the target, when the stock covers the
// pod's feed and leaves Reserve a body; the pod goes where Site says:
// "here" (lichen where the body stands, else the nearest), "ring" (a free
// lichen tile Ring out from the centre: the ranged line's posts) or
// "centre" (the centre, else the nearest free tile to it).
type DirectorMature struct {
	Type    string   `json:"type,omitempty"`
	Min     int      `json:"min,omitempty"`
	Share   float64  `json:"share,omitempty"`
	None    bool     `json:"none,omitempty"`
	Only    []string `json:"only,omitempty"`
	Reserve float64  `json:"reserve,omitempty"`
	Site    string   `json:"site,omitempty"`
	Ring    int      `json:"ring,omitempty"`
	// Keep: a body of a role that feeds pods (a worker) goes into one only
	// while at least this many others of its role stay out (pods are fed
	// by workers: podding the last ones would starve every pod).
	Keep int `json:"keep,omitempty"`
}

// UnmarshalJSON reads `true` (grow to the cap), `false` (no rung) or an
// object.
func (g *DirectorGrow) UnmarshalJSON(b []byte) error {
	switch string(b) {
	case "true":
		*g = DirectorGrow{}
		return nil
	case "false", "null":
		return nil
	}
	type plain DirectorGrow
	return json.Unmarshal(b, (*plain)(g))
}

// DoctrineCrew is one kind of starting crew member and its share of the crew.
type DoctrineCrew struct {
	Blueprint string  `json:"blueprint"`
	Share     float64 `json:"share"`
	// Role is what the type is for (the greyish: miner, hauler, soldier,
	// scientist); the director's rungs read it (a raid's fighters).
	Role string `json:"role,omitempty"`
	// Type is the doctrine unit type the crew member is given (the hive's
	// drone, scout); factory.ApplyType.
	Type string `json:"type,omitempty"`
}

// DoctrineMenuCategory is one build menu category.
type DoctrineMenuCategory struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Aboard: shown only aboard the ship, with every build.json entry of
	// its category (the ship stations by department, ship_stations_plan.md
	// stage 1), whether or not Buildables lists it.
	Aboard bool `json:"aboard,omitempty"`
	// Site: shown only on a site, never aboard (the shipyard's category).
	Site bool `json:"site,omitempty"`
	// Types are build.json entries listed in this category besides its own
	// (the shipyard's: the ship pieces built on a yard, whose own category
	// is the ship's), whether or not Buildables lists them.
	Types []string `json:"types,omitempty"`
}

// PlayerDoctrine is the doctrine the player's settlement runs: the campaign's
// player presence's, else DefaultPlayerDoctrine (no campaign, or none set).
// nil only when the doctrine file lacks it.
func PlayerDoctrine(c *Campaign) *Doctrine {
	return LoadFactionData().Doctrine(PlayerDoctrineKey(c))
}

// PlayerDoctrineKey is PlayerDoctrine's key.
func PlayerDoctrineKey(c *Campaign) string {
	if c != nil && c.Player != nil && c.Player.Doctrine != "" {
		return c.Player.Doctrine
	}
	return DefaultPlayerDoctrine
}

// CampaignMode is the campaign shape the doctrine's mobility implies for a
// player running it (playable_races_plan.md): ModeShip (hold, roster, fuel,
// travel: the colony, a fleet doctrine) or ModeSpread (no ship; the player's
// presences spread by launcher or signal: the hive, the autonz).
func (d *Doctrine) CampaignMode() string {
	switch d.Mobility.Kind {
	case "launcher", MobilitySignal:
		return ModeSpread
	}
	return ModeShip
}

// CanBuild reports whether the doctrine's settlement may build a build.json
// entry.
func (s *DoctrineSettlement) CanBuild(key string) bool {
	return s != nil && contains(s.Buildables, key)
}

// CanResearch reports whether research.json entry key is in the tree.
func (s *DoctrineSettlement) CanResearch(key string) bool {
	return s != nil && contains(s.Research, key)
}

// CanCraft reports whether crafting recipe key is offered (a unit or a
// recipe).
func (s *DoctrineSettlement) CanCraft(key string) bool {
	if s == nil {
		return false
	}
	if base, m := SplitPrintVariant(key); m != "" {
		// A unit printed from a material (print_enforcer@flesh): the unit's.
		_, ok := crafting.GetRecipe(key)
		return ok && contains(s.Units, base)
	}
	return contains(s.Units, key) || contains(s.Recipes, key)
}

// CrewBlueprints is n crew members' blueprints: n split by share, the
// remainder to the first entry, in Crew order.
func (s *DoctrineSettlement) CrewBlueprints(n int) []string {
	var out []string
	for _, c := range s.CrewEntries(n) {
		out = append(out, c.Blueprint)
	}
	return out
}

// CrewEntries is CrewBlueprints with each member's crew entry (its type and
// role).
func (s *DoctrineSettlement) CrewEntries(n int) []DoctrineCrew {
	if s == nil || len(s.Crew) == 0 || n <= 0 {
		return nil
	}
	total := 0.0
	for _, c := range s.Crew {
		total += c.Share
	}
	// Largest remainder: whole shares first, then the rest to the largest
	// fractions (ties in list order), so a small crew still mixes its types.
	counts := make([]int, len(s.Crew))
	fracs := make([]float64, len(s.Crew))
	used := 0
	for i, c := range s.Crew {
		if total > 0 {
			v := float64(n) * c.Share / total
			counts[i] = int(v)
			fracs[i] = v - float64(counts[i])
		}
		used += counts[i]
	}
	for ; used < n; used++ {
		best := 0
		for i := range fracs {
			if fracs[i] > fracs[best] {
				best = i
			}
		}
		counts[best]++
		fracs[best] = -1
	}
	out := make([]DoctrineCrew, 0, n)
	for i, c := range s.Crew {
		for j := 0; j < counts[i]; j++ {
			out = append(out, c)
		}
	}
	return out
}

func contains(list []string, key string) bool {
	for _, k := range list {
		if k == key {
			return true
		}
	}
	return false
}

// WithMix is s with its crew shares replaced by mix (blueprint to share)
// where mix names them: a stage's composition (phase E). s itself when mix
// is empty.
func (s *DoctrineSettlement) WithMix(mix map[string]float64) *DoctrineSettlement {
	if s == nil || len(mix) == 0 {
		return s
	}
	cp := *s
	cp.Crew = make([]DoctrineCrew, len(s.Crew))
	for i, c := range s.Crew {
		if v, ok := mix[c.Blueprint]; ok {
			c.Share = v
		} else if v, ok := mix[c.Type]; ok && c.Type != "" {
			c.Share = v
		}
		cp.Crew[i] = c
	}
	return &cp
}

// StageSettlement is d's settlement block at stage i: its crew by the
// stage's mix.
func (d *Doctrine) StageSettlement(i int) *DoctrineSettlement {
	if d == nil || d.Settlement == nil {
		return nil
	}
	if i < 0 || i >= len(d.Stages) {
		return d.Settlement
	}
	return d.Settlement.WithMix(d.Stages[i].Mix)
}

// StageSettlementAt is StageSettlement for a presence on loc knowing techs:
// a typed doctrine's crew by its type mix (locked types' shares given to
// their fallbacks, so an autonz node with nothing unlocked keeps Phase E's
// 0.75 / 0.25).
func (d *Doctrine) StageSettlementAt(i int, loc *Location, techs []string) *DoctrineSettlement {
	if d == nil || d.Settlement == nil || !d.HasTypes() || i < 0 || i >= len(d.Stages) {
		return d.StageSettlement(i)
	}
	return d.Settlement.WithMix(d.TypeMix(i, loc, techs))
}

// RoleOf is a crew blueprint's role ("" when it has none or is not crew).
func (s *DoctrineSettlement) RoleOf(blueprint string) string {
	if s == nil {
		return ""
	}
	for _, c := range s.Crew {
		if c.Blueprint == blueprint {
			return c.Role
		}
	}
	return ""
}

// ShareOf is a crew blueprint's share of the crew (0 when not crew).
func (s *DoctrineSettlement) ShareOf(blueprint string) float64 {
	if s == nil {
		return 0
	}
	total, mine := 0.0, 0.0
	for _, c := range s.Crew {
		total += c.Share
		if c.Blueprint == blueprint {
			mine += c.Share
		}
	}
	if total <= 0 {
		return 0
	}
	return mine / total
}

// GearFloorFor is the gear a ship's bodies (units by type) knowing techs
// are assumed to hold, by item: the doctrine's gear floor.
func (d *Doctrine) GearFloorFor(units map[string]int, techs []string) map[string]int {
	if d == nil || d.Settlement == nil {
		return nil
	}
	var out map[string]int
	for _, g := range d.Settlement.GearFloor {
		if g.RequiresTech != "" && !d.KnowsTech(techs, g.RequiresTech) {
			continue
		}
		if g.UnlessTech != "" && d.KnowsTech(techs, g.UnlessTech) {
			continue
		}
		n := 0
		for _, t := range g.Types {
			n += units[t]
		}
		if n > 0 {
			if out == nil {
				out = map[string]int{}
			}
			out[g.Item] += n
		}
	}
	return out
}

// IsGround reports whether key is one of the settlement's ground structures.
func (s *DoctrineSettlement) IsGround(key string) bool { return s != nil && contains(s.Ground, key) }

// ShipBuilt is the ground structures a landed ship of tier knowing techs
// would have built by days on the ground (greyish_plan.md, "Tier 1: two
// walks", built): the director's build rungs for ground structures in
// order, each wanting its min less what the tier carries as modules, one
// structure a day from the landing, each only if its buildable's tech is
// known, the tier is at its tier_min, and on the day it would go up the
// stay has its stay_left still to run. Bookkeeping: nothing blocks on it.
func (d *Doctrine) ShipBuilt(tier int, techs []string, days int) map[string]int {
	out := map[string]int{}
	if d == nil || d.Settlement == nil || d.Settlement.Director == nil {
		return out
	}
	carried := d.ShipModules(tier, techs)
	all := construction.ListBuildables()
	day := 0
	for _, p := range d.Settlement.Director.Priorities {
		if p.Build == "" || !d.Settlement.IsGround(p.Build) || tier < p.TierMin {
			continue
		}
		if b, ok := all[p.Build]; ok && b.RequiredTech != "" && !d.KnowsTech(techs, b.RequiredTech) {
			continue
		}
		for n := carried[p.Build] + out[p.Build]; n < p.Min; n++ {
			day++
			if day > days || d.Mobility.StayDays > 0 && d.Mobility.StayDays-day < p.StayLeft {
				break
			}
			out[p.Build]++
		}
	}
	return out
}

// Ship layouts (DoctrineShip.Layout).
const (
	ShipGrid   = "grid"   // the colony's grid of rooms (the default)
	ShipSaucer = "saucer" // a round hull grown in rings and decks (the greys)
)

// DoctrineShip is the player's ship's shape.
type DoctrineShip struct {
	Layout string      `json:"layout,omitempty"`
	Saucer *SaucerSpec `json:"saucer,omitempty"`
}

// SaucerSpec is a saucer ship: its start, the rings and decks it grows by
// (each step may need a tech; step 6d), and its hull tiles.
type SaucerSpec struct {
	Start SaucerStart  `json:"start"`
	Rings []SaucerStep `json:"rings,omitempty"`
	Decks []SaucerStep `json:"decks,omitempty"`
	Floor string       `json:"floor"`
	Wall  string       `json:"wall"`
}

// SaucerStart is the hull a run starts with: decks from 0, each of radius.
type SaucerStart struct {
	Radius int `json:"radius"`
	Decks  int `json:"decks"`
}

// SaucerStep is one ring (Radius) or deck (Deck) the hull may grow to.
type SaucerStep struct {
	Radius       int    `json:"radius,omitempty"`
	Deck         int    `json:"deck,omitempty"`
	RequiresTech string `json:"requires_tech,omitempty"`
}

// SaucerShip is the settlement's saucer spec, nil for a grid ship.
func (s *DoctrineSettlement) SaucerShip() *SaucerSpec {
	if s == nil || s.Ship == nil || s.Ship.Layout != ShipSaucer || s.Ship.Saucer == nil {
		return nil
	}
	return s.Ship.Saucer
}

// DoctrineSpawn is how a typed settlement's bodies are born (the hive's
// Mother Plants: hive_rework_plan.md, c): every EveryTicks each standing
// body of type From spawns a body of Type beside it, paying Cost from the
// settlement's storage, while the settlement's bodies are under its cap:
// Cap plus PerNode for each standing Node structure, never above the site's
// capacity.
type DoctrineSpawn struct {
	Type       string         `json:"type"`
	From       string         `json:"from"`
	EveryTicks int            `json:"every_ticks"`
	Cost       map[string]int `json:"cost,omitempty"`
	Cap        int            `json:"cap"`
	PerNode    int            `json:"per_node,omitempty"`
	Node       string         `json:"node,omitempty"`
}

// SpawnCap is the population cap of a settlement with nodes Node
// structures on a site of capacity (0: no bound), 0 without a spawn block.
func (s *DoctrineSettlement) SpawnCap(nodes, capacity int) int {
	if s == nil || s.Spawn == nil {
		return 0
	}
	c := s.Spawn.Cap + s.Spawn.PerNode*nodes
	if capacity > 0 {
		c = min(c, capacity)
	}
	return c
}

// NodesFor is how many Node structures a settlement of pop bodies needs for
// them to fit under its cap (materialise stands that many).
func (s *DoctrineSettlement) NodesFor(pop int) int {
	if s == nil || s.Spawn == nil || s.Spawn.PerNode <= 0 || pop <= s.Spawn.Cap {
		return 0
	}
	return (pop - s.Spawn.Cap + s.Spawn.PerNode - 1) / s.Spawn.PerNode
}

// DoctrineWalls is a settlement's regrowing walls (the hive's plant walls:
// hive_rework_plan.md, e): a standing Blueprint wall regains RegrowHP every
// RegrowEvery ticks; one destroyed leaves a Stump, which grows back into the
// wall at full health after StumpTicks.
type DoctrineWalls struct {
	Blueprint   string `json:"blueprint"`
	Stump       string `json:"stump"`
	RegrowEvery int    `json:"regrow_every"`
	RegrowHP    int    `json:"regrow_hp"`
	StumpTicks  int    `json:"stump_ticks"`
}

// ConvertsTo is what material becomes in the settlement's stores: its
// conversion, or itself.
func (s *DoctrineSettlement) ConvertsTo(material string) string {
	if s != nil {
		if to, ok := s.Converts[material]; ok {
			return to
		}
	}
	return material
}
