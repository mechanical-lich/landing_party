package lives

import (
	"github.com/mechanical-lich/landing_party/internal/clock"
	"hash/fnv"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/components"
)

// Stage 1 of colonist lives: a job and a day (docs/developer/lives.md).

// TicksPerDay is a person's day: the star-date day (clock.TicksPerDay, the
// one constant history.TicksPerDay also reads): 18,000 ticks, an hour 750.
const TicksPerDay = clock.TicksPerDay

// Now is the campaign clock as one count: star date * TicksPerDay + the
// day's tick. The game sets it; nil (tests, the sandbox) means no clock, and
// people work as before stage 1.
var Now func() int

// Paused, when it reports true, sets the day aside for everyone: people
// take any work at any hour as before stage 1. Nothing sets it now (the
// tutorial holds the clock instead: HeldHour); kept for a game mode that
// wants lives off.
var Paused func() bool

// HeldHour, when it reports ok, holds every person's day at that hour (the
// guided first landing holds a working hour until its workbench step, so no
// step stalls while the crew sleep). Jobs still apply. The game sets it.
var HeldHour func() (hour int, ok bool)

// Active reports whether people live by their day now: a clock, not paused.
func Active() bool { return Now != nil && (Paused == nil || !Paused()) }

// HourNow is the hour of everyone's day now: the held hour while the clock
// is held, else the campaign clock's.
func HourNow() int {
	if HeldHour != nil {
		if h, ok := HeldHour(); ok {
			return h
		}
	}
	return HourOf(Now())
}

// JobCap is the player's cap on a job (0: none); the game sets it from the
// campaign. nil: no caps.
var JobCap func(job string) int

// HourOf is the hour (0 to 23) of a day's tick: day.start_hour at the
// day's first tick (a campaign begins at the start of the ordinary shift,
// not at midnight). Star dates are not moved by it.
func HourOf(tick int) int {
	t := ((tick % TicksPerDay) + TicksPerDay) % TicksPerDay
	return (t*24/TicksPerDay + Get().Day.StartHour) % 24
}

// TickOfHour is the first tick of the day at hour h (HourOf's inverse).
func TickOfHour(h int) int {
	return (((h-Get().Day.StartHour)%24+24)%24*TicksPerDay + 23) / 24
}

// Shift is a job's hours: work from Start up to End (End below Start runs
// past midnight).
type Shift struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Job is one named job.
type Job struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Actions are the queue task actions it takes ("craft" with Food set:
	// food crafts only; with NoFood: everything but).
	Actions []string `json:"actions"`
	// Food: of craft, only recipes that make food (the cook); NoFood: only
	// those that do not (the crafter).
	Food   bool `json:"food,omitempty"`
	NoFood bool `json:"no_food,omitempty"`
	// Stations, when set: of craft, only recipes at these stations (the
	// refiner's digester). A station a job names is worked by that job
	// alone (farming_plan.md, decision 5).
	Stations []string `json:"stations,omitempty"`
	// Keep: the job is worth holding with nothing queued (the guard, the
	// cook, the farmer: their work comes and goes).
	Keep bool `json:"keep,omitempty"`
	// Workplaces are blueprints one of which must stand on the level for the
	// job to be open there (none: always open).
	Workplaces []string `json:"workplaces,omitempty"`
	// Stat is the stat that makes someone apt for it ("" none).
	Stat string `json:"stat,omitempty"`
	// Traits are the trait ids that draw someone to it.
	Traits []string `json:"traits,omitempty"`
	Shift  Shift    `json:"shift"`
	// NightShift, when set, is the guard's second shift: a person of the
	// job works it when their hash says so (half of them).
	NightShift *Shift `json:"night_shift,omitempty"`
	// Default: the job of anyone without one, and always some draw.
	Default bool `json:"default,omitempty"`
	// Posts are the ship stations a ship's job stands at on shift
	// (ship_stations_plan.md, stage 2a: the Pilot's helm); a job with posts
	// is a post job. Cover names a group whose jobs stand in at each
	// other's posts ("bridge").
	Posts []string `json:"posts,omitempty"`
	Cover string   `json:"cover,omitempty"`
	// CoverIdle is the engine room's looser cover (decision 29): one of the
	// job stands in at another's post of the group whenever their own has
	// nothing to do, not only when another of their job staffs it.
	CoverIdle bool `json:"cover_idle,omitempty"`
	// LeadPost is the one of Posts that works all the others from where it
	// stands (the tactical console, ship_combat_plan.md stage 1): the job
	// goes there first, and another's cover is given only there. At any
	// other of its posts one of the job works that one alone.
	LeadPost string `json:"lead_post,omitempty"`
}

// DayRules is data/lives.json's day block.
type DayRules struct {
	// Dawn is the hour people may change their job.
	Dawn int `json:"dawn"`
	// StartHour is the hour of each day's first tick (8: a campaign starts
	// at the ordinary shift's start).
	StartHour int `json:"start_hour"`
	// SleepHours is how long a person sleeps: their bedtime is that many
	// hours before their shift starts; free time runs from the shift's end
	// to bedtime.
	SleepHours int `json:"sleep_hours"`
	// FreeTurns of free time at a seat (turns: a person acts about every
	// 10 ticks) earn the had-free-time mood.
	FreeTurns int `json:"free_turns"`
	// EarlyShift and LateShift are the hours an early riser and a night owl
	// move their day by; EarlyShare and LateShare the percent of people.
	EarlyShift int `json:"early_shift"`
	LateShift  int `json:"late_shift"`
	EarlyShare int `json:"early_share"`
	LateShare  int `json:"late_share"`
	// Seats are the blueprints free time is spent at; Tables those meals
	// are eaten at; TableReach how far a hungry person walks to one.
	Seats      []string `json:"seats"`
	Tables     []string `json:"tables"`
	TableReach int      `json:"table_reach"`
	// GuardRadius is how far from home a guard on shift answers hostiles.
	GuardRadius int `json:"guard_radius"`
	// DeathRadius is how near a death must be to be seen.
	DeathRadius int `json:"death_radius"`
	// MealRecipes and MealStation: what the cook stocks (the first the
	// stores can pay for), and where; MealItems are counted together as
	// the stock.
	MealRecipes []string `json:"meal_recipes"`
	MealStation string   `json:"meal_station"`
	MealItems   []string `json:"meal_items"`
	// DraftedToHit is what a drafted non-guard loses to hit.
	DraftedToHit int `json:"drafted_to_hit"`
}

// MoodRules is data/lives.json's mood block.
type MoodRules struct {
	Base int `json:"base"`
	// WorkLow and WorkHigh are the work speed at mood 0 and at 100 (1 at
	// the base, linear either side).
	WorkLow  float64               `json:"work_low"`
	WorkHigh float64               `json:"work_high"`
	Reasons  map[string]MoodReason `json:"reasons"`
}

// MoodReason is a kind of mood reason: its label, its value and how long it
// lasts (ticks; 0 while its condition holds).
type MoodReason struct {
	Label string `json:"label"`
	Value int    `json:"value"`
	Ticks int    `json:"ticks"`
}

// Job returns the job with id, or nil.
func (d *Data) Job(id string) *Job {
	for i := range d.Jobs {
		if d.Jobs[i].ID == id {
			return &d.Jobs[i]
		}
	}
	return nil
}

// DefaultJob is the job of anyone without one ("" when the data has none).
func (d *Data) DefaultJob() string {
	for _, j := range d.Jobs {
		if j.Default {
			return j.ID
		}
	}
	return ""
}

// JobName is a job's name, the id when unknown.
func JobName(id string) string {
	if j := Get().Job(id); j != nil {
		return j.Name
	}
	return id
}

// Takes reports whether job takes a queue task of action (food: a craft of
// food; station: a craft's station, "" for none or not a craft).
func (j *Job) Takes(action string, food bool, station string) bool {
	for _, a := range j.Actions {
		if a != action {
			continue
		}
		if action == "craft" {
			if j.Food && !food || j.NoFood && food {
				return false
			}
			if len(j.Stations) > 0 {
				return hasString(j.Stations, station)
			}
			if station != "" && Get().StationClaimed(station) {
				return false // another job's machine
			}
		}
		return true
	}
	return false
}

// StationClaimed reports whether a job names station as its own.
func (d *Data) StationClaimed(station string) bool {
	for _, j := range d.Jobs {
		if hasString(j.Stations, station) {
			return true
		}
	}
	return false
}

func hasString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// personHash is a stable number from who someone is (name and age), so the
// day's bends and the disliked job need no random draw.
func personHash(name string, age int, salt string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(salt))
	h.Write([]byte(name))
	h.Write([]byte{byte(age)})
	return h.Sum32()
}

// RollChrono is the chrono of a person of that name and age.
func RollChrono(name string, age int) int {
	r := Get().Day
	n := int(personHash(name, age, "chrono") % 100)
	switch {
	case n < r.EarlyShare:
		return -1
	case n < r.EarlyShare+r.LateShare:
		return 1
	}
	return 0
}

// Disliked is the job a person dislikes (from their name and age).
func Disliked(name string, age int) string {
	d := Get()
	if len(d.Jobs) == 0 {
		return ""
	}
	ids := make([]string, 0, len(d.Jobs))
	for _, j := range d.Jobs {
		if !j.Default && len(j.Posts) == 0 { // a ship's post is nobody's dislike (ship stations, stage 2a: so the old jobs' dislikes stand)
			ids = append(ids, j.ID)
		}
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return ""
	}
	return ids[personHash(name, age, "dislike")%uint32(len(ids))]
}

// NightGuard reports whether a person of that name works a job's night
// shift.
func NightGuard(name string, age int) bool {
	return personHash(name, age, "night")%2 == 1
}

// Phase is where a person is in their day.
type Phase int

const (
	// PhaseNone: no clock (no campaign) or no job yet.
	PhaseNone Phase = iota
	PhaseWork
	PhaseFree
	PhaseSleep
)

func (p Phase) String() string {
	switch p {
	case PhaseWork:
		return "working" // DRAFT
	case PhaseFree:
		return "free time" // DRAFT
	case PhaseSleep:
		return "sleeping hours" // DRAFT
	}
	return ""
}

// ShiftOf is the hours a person works: the job's shift (or its night shift
// for half its people), moved by their chrono.
func ShiftOf(name string, l *components.LifeComponent) (Shift, bool) {
	d := Get()
	j := d.Job(l.Job)
	if j == nil {
		return Shift{}, false
	}
	s := j.Shift
	if j.NightShift != nil && NightGuard(name, l.Age) {
		s = *j.NightShift
	}
	bend := 0
	switch l.Chrono {
	case -1:
		bend = d.Day.EarlyShift
	case 1:
		bend = d.Day.LateShift
	}
	s.Start = (s.Start + bend + 24) % 24
	s.End = (s.End + bend + 24) % 24
	return s, true
}

// inHours reports whether hour h is in [start, end) going round midnight.
func inHours(h, start, end int) bool {
	if start == end {
		return false
	}
	if start < end {
		return h >= start && h < end
	}
	return h >= start || h < end
}

// PhaseAt is a person's phase at an hour: work in their shift, free for
// free from its end to bedtime (SleepHours before it starts again), sleep
// from bedtime until it starts. Someone called to a post works, whatever the
// hour.
func PhaseAt(name string, l *components.LifeComponent, hour int) Phase {
	if l.Called != "" {
		return PhaseWork
	}
	s, ok := ShiftOf(name, l)
	if !ok {
		return PhaseNone
	}
	if inHours(hour, s.Start, s.End) {
		return PhaseWork
	}
	bed := Bedtime(s)
	if inHours(hour, s.End, bed) {
		return PhaseFree
	}
	return PhaseSleep
}

// Mood reason ids the code sets.
const (
	MoodSleptInBed = "slept_in_bed"
	MoodSleptRough = "slept_rough"
	MoodAteAtTable = "ate_at_table"
	MoodFreeTime   = "had_free_time"
	MoodNoFreeTime = "no_free_time"
	MoodSawDeath   = "saw_death"
	// MoodFTLAwake: awake through an FTL hop (ftl_travel_plan.md, stage 2).
	MoodFTLAwake = "ftl_awake"
	// MoodFTLShaken: shaken by an awake hop (stage 3).
	MoodFTLShaken = "ftl_shaken"
	// MoodStaleAir: life support worn below its mark (ship_stations_plan.md,
	// stage 2b); renewed while it lasts, so it runs out within the hour off
	// the ship.
	MoodStaleAir = "stale_air"
	// MoodShipWrong: a thing a hop left is aboard (stage 5).
	MoodShipWrong    = "ship_wrong"
	MoodHungry       = "hungry"
	MoodDislikedJob  = "disliked_job"
	MoodDrafted      = "drafted"
	MoodCompany      = "company"
	MoodSolitude     = "solitude"
	MoodFriendNear   = "friend_near"
	MoodEnemyNear    = "enemy_near"
	MoodGrief        = "grief"
	// The ship's living fixtures (ship_stations_plan.md, stage 1).
	MoodAteInMess   = "ate_in_mess"
	MoodRecRoom     = "rec_room"
	MoodOwnQuarters = "own_quarters"
	MoodComforts    = "small_comforts"
	moodTraitBaseKey = "base"
)

// AddMood gives l the reason id (from the data) as of now, replacing one of
// the same id, and recomputes the mood. Unknown ids do nothing.
func AddMood(l *components.LifeComponent, id string, now int) {
	r, ok := Get().Mood.Reasons[id]
	if !ok {
		return
	}
	AddMoodValue(l, id, r.Value, r.Ticks, now)
}

// AddMoodValue is AddMood with the value and length given (a trait's
// company value).
func AddMoodValue(l *components.LifeComponent, id string, value, ticks, now int) {
	until := 0
	if ticks > 0 {
		until = now + ticks
	}
	for i := range l.Moods {
		if l.Moods[i].ID == id {
			l.Moods[i] = components.MoodReason{ID: id, Value: value, Until: until}
			RecomputeMood(l, now)
			return
		}
	}
	l.Moods = append(l.Moods, components.MoodReason{ID: id, Value: value, Until: until})
	RecomputeMood(l, now)
}

// DropMood removes the reason id.
func DropMood(l *components.LifeComponent, id string, now int) {
	for i := range l.Moods {
		if l.Moods[i].ID == id {
			l.Moods = append(l.Moods[:i], l.Moods[i+1:]...)
			RecomputeMood(l, now)
			return
		}
	}
}

// HasMood reports whether l has the reason id.
func HasMood(l *components.LifeComponent, id string) bool {
	for _, m := range l.Moods {
		if m.ID == id {
			return true
		}
	}
	return false
}

// RecomputeMood drops expired reasons and sets Mood: the base, the mood
// traits' base shifts, the reasons, clamped to 0..100.
func RecomputeMood(l *components.LifeComponent, now int) {
	d := Get()
	kept := l.Moods[:0]
	for _, m := range l.Moods {
		if m.Until == 0 || m.Until > now {
			kept = append(kept, m)
		}
	}
	l.Moods = kept
	mood := d.Mood.Base
	for _, id := range l.Traits {
		if t := d.Trait(id); t != nil && t.Effect.Kind == EffectMood && t.Effect.Target == moodTraitBaseKey {
			mood += t.Effect.Add
		}
	}
	for _, m := range l.Moods {
		mood += m.Value
	}
	l.Mood = max(0, min(100, mood))
}

// TraitMood is the value of a mood trait of target ("company") l has, and
// whether l has one.
func TraitMood(l *components.LifeComponent, target string) (int, bool) {
	d := Get()
	for _, id := range l.Traits {
		if t := d.Trait(id); t != nil && t.Effect.Kind == EffectMood && t.Effect.Target == target {
			return t.Effect.Add, true
		}
	}
	return 0, false
}

// WorkMult is the work speed a mood gives: WorkLow at 0, 1 at the base,
// WorkHigh at 100.
func WorkMult(mood int) float64 {
	m := Get().Mood
	if m.WorkLow <= 0 || m.WorkHigh <= 0 || m.Base <= 0 || m.Base >= 100 {
		return 1
	}
	if mood <= m.Base {
		return m.WorkLow + (1-m.WorkLow)*float64(mood)/float64(m.Base)
	}
	return 1 + (m.WorkHigh-1)*float64(mood-m.Base)/float64(100-m.Base)
}

// AddMoodLabelled is AddMoodValue with its own label ("Grieving Asha").
func AddMoodLabelled(l *components.LifeComponent, id, label string, value, ticks, now int) {
	AddMoodValue(l, id, value, ticks, now)
	for i := range l.Moods {
		if l.Moods[i].ID == id {
			l.Moods[i].Label = label
		}
	}
}

// MoodLabel is a reason's label, the id when unknown.
func MoodLabel(id string) string {
	if r, ok := Get().Mood.Reasons[id]; ok && r.Label != "" {
		return r.Label
	}
	return id
}

// Bedtime is the hour a person with shift s goes to bed: SleepHours before
// the shift starts.
func Bedtime(s Shift) int {
	return ((s.Start-Get().Day.SleepHours)%24 + 24) % 24
}
