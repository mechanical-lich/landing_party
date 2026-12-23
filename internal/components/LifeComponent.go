package components

import (
	"encoding/json"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"

	"github.com/mechanical-lich/mlge/ecs"
)

// Component types of a human's life (docs/brainstorm/colonist_lives_plan.md,
// stage 0; docs/developer/lives.md).
const (
	Life      ecs.ComponentType = "Life"
	StasisPod ecs.ComponentType = "StasisPod"
	Grave     ecs.ComponentType = "Grave"
	// FoundThing marks what an FTL hop left aboard (ftl_travel_plan.md,
	// stage 5): the crew will not work near it, and the ship is uneasy
	// until it is found and destroyed.
	FoundThing ecs.ComponentType = "FoundThing"
)

// FoundThingComponent is the mark of a thing a hop left aboard.
type FoundThingComponent struct{}

func (f *FoundThingComponent) GetType() ecs.ComponentType { return FoundThing }

// LifeComponent is who a human of the player's is: their age (adults do not
// age; it is part of who they are), the arrival they belong to, their traits
// and a few lines of past. Only the colony doctrine's people have one; a
// robot or another race never does. Later stages add here: the job and the
// mood (stage 1), the ties keyed by the other person's stable id (stage 2),
// the kin (stage 4).
type LifeComponent struct {
	Age int `json:"age"`
	// Origin is a data/lives.json origin id ("expedition", "earlier",
	// "forgotten").
	Origin string `json:"origin"`
	// Traits are data/lives.json trait ids. Their effects were applied once,
	// when the person became an entity (lives.ApplyTraits).
	Traits []string `json:"traits,omitempty"`
	// Past is the rolled lines, kept as text so an edit of the templates
	// does not rewrite anyone's past.
	Past []string `json:"past,omitempty"`

	// Stage 1: a job and a day.

	// Chrono bends the day: -1 an early riser, 1 a night owl, 0 neither.
	// Set from a hash of the person when they are rolled.
	Chrono int `json:"chrono,omitempty"`
	// Job is a data/lives.json job id ("" none yet: they choose at once).
	// JobSetBy is "player" when the player chose it (they keep it), ""
	// when they chose it themselves (they may change it at dawn).
	Job      string `json:"job,omitempty"`
	JobSetBy string `json:"job_set_by,omitempty"`
	// JobDay is the star date they last chose (once a day, at dawn).
	JobDay int `json:"job_day,omitempty"`
	// Drafted: the player called them to fight; the day is set aside.
	Drafted bool `json:"drafted,omitempty"`
	// Mood is 0 to 100, the base plus the trait shifts plus Moods.
	Mood  int          `json:"mood"`
	Moods []MoodReason `json:"moods,omitempty"`
	// VatMeals is how many meals in a row have been vat food (algae, raw or
	// mashed): farming stage 3's weariness of it. Something better clears it.
	VatMeals int `json:"vat_meals,omitempty"`
	// FreeTicks counts the turns of this evening's free time spent at a
	// seat; FreeDay is 1 while an evening's free time is under way (0 once
	// it was weighed at bedtime).
	FreeTicks int `json:"free_ticks,omitempty"`
	FreeDay   int `json:"free_day,omitempty"`
	// SeatsOut are the seats found this evening with no path to them
	// (behind rubble, a sealed door): free time passes them over until
	// bedtime (ship stations stage 1).
	SeatsOut [][3]int `json:"seats_out,omitempty"`

	// Stage 2: ties. One per person they have met, their own view.
	Ties []Tie `json:"ties,omitempty"`

	// Stage 3: the breaking point. BrokeDay is the star date + 1 they last
	// broke (0 never); Withdrawn the star tick they keep to themselves until.
	BrokeDay  int `json:"broke_day,omitempty"`
	Withdrawn int `json:"withdrawn,omitempty"`

	// Stage 4: families. Born is when a child was born (lives.BornAt; 0: an
	// adult who arrived grown); Childhood their childhood in days;
	// LastChild the star tick + 1 their last child was born (a couple's
	// gap). Kin are partner, parents, children, siblings. LookBody and
	// LookHair carry a baby's look (a baby is drawn by skin tone only)
	// until it grows into a layered child.
	Born      int      `json:"born,omitempty"`
	Childhood int      `json:"childhood,omitempty"`
	LastChild int      `json:"last_child,omitempty"`
	Kin       []Family `json:"kin,omitempty"`
	LookBody  string   `json:"look_body,omitempty"`
	LookHair  string   `json:"look_hair,omitempty"`

	// FTL travel, stage 5: Changed is a person who came back wrong from an
	// awake hop. Nothing shows it (setting decision 8): they break without
	// the low mood, sour on everyone near, and draw others to them.
	Changed bool `json:"changed,omitempty"`

	// Called is a post job they are called to for now, whatever their own
	// job and hours (ship combat stage 1: the order to fire calls someone to
	// the guns; workerai/post_call.go). Their own Job is left as it is, and
	// they are back at it when the call ends. Not saved: whoever called
	// them calls again.
	Called string `json:"-"`

	// FightSuit: they put the enviro outfit on for a ship fight, unasked,
	// and stow it when it is over (game/ship_fight.go).
	FightSuit bool `json:"fight_suit,omitempty"`
}

// WorkingJob is the job they work at now: the one they are called to, or
// their own.
func (l *LifeComponent) WorkingJob() string {
	if l.Called != "" {
		return l.Called
	}
	return l.Job
}

// Family is one family tie (colonist lives, stage 4): the other's stable id
// and name, the relation ("partner", "parent", "child", "sibling": what
// they are to this person), and whether they have died.
type Family struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Rel  string `json:"rel"`
	Dead bool   `json:"dead,omitempty"`
}

// Tie is one person's opinion of another they have met (colonist lives,
// stage 2): keyed by the other's stable id, with their name kept so it
// reads after they are gone.
type Tie struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Opinion int    `json:"opinion"`
	// LastTalk is the star tick they last talked; Moment the level the
	// pair's last moment was noted at ("close_friend", "enemy", "").
	LastTalk int    `json:"last_talk,omitempty"`
	Moment   string `json:"moment,omitempty"`
	// CloseSince is the star tick + 1 both first saw each other as close
	// friends (stage 4: a pair after some days of it), 0 when they do not.
	CloseSince int `json:"close_since,omitempty"`
}

// MoodReason is one listed reason for a mood: an id from data/lives.json's
// mood reasons, its value, and the star tick (day*TicksPerDay+tick) it lasts until
// (0: while a condition holds, refreshed by whoever sets it).
type MoodReason struct {
	ID    string `json:"id"`
	Value int    `json:"value"`
	Until int    `json:"until"`
	// Label overrides the data's label (grief names who it is for).
	Label string `json:"label,omitempty"`
}

func (l *LifeComponent) GetType() ecs.ComponentType { return Life }

// LifeOf returns e's Life component, or nil.
func LifeOf(e *ecs.Entity) *LifeComponent {
	if e == nil || !e.HasComponent(Life) {
		return nil
	}
	return e.GetComponent(Life).(*LifeComponent)
}

// PersonSpecies is the Description species of a human body (the colonist
// blueprint, which rival colonies' and the observer run's crews are made
// from too).
const PersonSpecies = "colonist"

// IsPerson reports whether e is a person: one with a life, or a human of a
// crew that has none (a rival colony's, the observer run's expedition).
// Farm work is a person's (farming_plan.md); a robot is not one (farming
// stage 4: a crew with no lives farms too).
func IsPerson(e *ecs.Entity) bool {
	if LifeOf(e) != nil {
		return true
	}
	if e == nil || !e.HasComponent(rlcomponents.Description) {
		return false
	}
	return e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Species == PersonSpecies
}

// Breathes reports whether e needs air (ship_stations_plan.md, stage 2b,
// decision 26): a person (the crew, prisoners) or a kept animal or captive,
// alive. Robots and other creatures do not; a body that resists vacuum is
// protected (workerai.ResistsVacuum), not breathless.
func Breathes(e *ecs.Entity) bool {
	if e == nil || e.HasComponent(rlcomponents.Dead) || !e.HasComponent(rlcomponents.Health) {
		return false
	}
	return IsPerson(e) || KeptOf(e) != nil
}

// Person is a whole human as data, for one who is not an entity: a sleeper
// in a pod, the dead under a grave marker. Waking makes an entity from it.
type Person struct {
	Name string `json:"name"`
	// Build, Body and Hair are the layered look's names (the manifest's);
	// the outfit is the blueprint's.
	Build string        `json:"build,omitempty"`
	Body  string        `json:"body,omitempty"`
	Hair  string        `json:"hair,omitempty"`
	Life  LifeComponent `json:"life"`
	// StatBonus is the crew's leaning's stat points (expedition_setup_plan.md
	// stage 1: Str, Dex, Int, Con), added to the stats when they wake.
	StatBonus map[string]int `json:"stat_bonus,omitempty"`
}

// StasisPodComponent is a stasis pod aboard the ship: who sleeps in it, nil
// once they are woken. A pod with a sleeper cannot be destroyed.
//
// Pods are reusable (ftl_travel_plan.md, stage 1): anyone aboard can be put
// back. Body is then the whole person as they were (a world.SaveEntity as
// JSON: stats, gear, job, ties, mood, kin), Sleeper their Person for the
// inspector and the wake list, and Since the star tick (lives.Now) they went
// under, so the time asleep can be taken off their clocks on waking. A
// sleeper from the start has no Body: waking makes them from Sleeper.
type StasisPodComponent struct {
	Sleeper *Person         `json:"sleeper,omitempty"`
	Body    json.RawMessage `json:"body,omitempty"`
	Since   int             `json:"since,omitempty"`
	// Unpowered: the pod stands in a room with no power while the drive is
	// down (the damaged opening, expedition_setup_plan.md stage 0); it can
	// be neither opened nor slept in until the power comes back.
	Unpowered bool `json:"unpowered,omitempty"`
	// Found: a pod found on a site with someone still asleep in it (the
	// mission's derelict, expedition_setup_plan.md stage 3), woken where it
	// stands, into the landing party.
	Found bool `json:"found,omitempty"`
}

func (p *StasisPodComponent) GetType() ecs.ComponentType { return StasisPod }

// StasisPodOf returns e's StasisPod component, or nil.
func StasisPodOf(e *ecs.Entity) *StasisPodComponent {
	if e == nil || !e.HasComponent(StasisPod) {
		return nil
	}
	return e.GetComponent(StasisPod).(*StasisPodComponent)
}

// GraveComponent is a grave marker: who lies here, when, where and how they
// died.
type GraveComponent struct {
	Person Person `json:"person"`
	// Died is the star date line ("Day 12, 3301"); Place the site's name
	// ("the ship"); Cause the killer's clause (", killed by a xeno"), "" for
	// none.
	Died  string `json:"died,omitempty"`
	Place string `json:"place,omitempty"`
	Cause string `json:"cause,omitempty"`
}

func (g *GraveComponent) GetType() ecs.ComponentType { return Grave }

// GraveOf returns e's Grave component, or nil.
func GraveOf(e *ecs.Entity) *GraveComponent {
	if e == nil || !e.HasComponent(Grave) {
		return nil
	}
	return e.GetComponent(Grave).(*GraveComponent)
}
