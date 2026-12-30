package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

// The mission's place (expedition_setup_plan.md, stage 3; campaign's
// mission.go): a story, never an objective. Before anyone goes it is a
// sentence on the dashboard and the old charts on the Star Map; the first
// landing there builds what happened while the crew slept, changes the
// sentence, writes to Legends, and moves the crew who signed on for it.
// Nothing completes, nothing is paid, nothing nags.

// moodMissionFound is the mood reason id of finding the mission's place
// (its label and value are the outcome's).
const moodMissionFound = "mission_found"

// originEarlier is a found sleeper's origin: an earlier crossing
// (decision 8 keeps it for people found later).
const originEarlier = "earlier"

// survivorPod is the blueprint of a found sleeper's pod.
const survivorPod = "stasis_pod"

// missionLine is the dashboard's sentence on the mission: what the crew
// were sent to do, or, once they have landed there, what they found. ""
// without a mission.
func missionLine(c *campaign.Campaign) string {
	m, o := c.MissionData()
	if m == nil {
		return ""
	}
	if c.Mission.Found() && o != nil {
		return o.Line
	}
	return m.Line
}

// missionTag is the Star Map list's tag on loc: the mission's before it is
// found, the outcome's after. "" for any other place.
func missionTag(c *campaign.Campaign, loc *campaign.Location) string {
	m, o := c.MissionData()
	if m == nil || loc == nil || loc.ID != c.Mission.LocationID {
		return ""
	}
	if c.Mission.Found() && o != nil {
		return "  " + o.Tag
	}
	return "  " + m.Tag
}

// missionLanded is the first landing at the mission's place: found, in
// Legends, and the crew of this expedition, awake, feel it and remember
// it. Those still asleep feel it when they wake (missionOnWake).
func (wm *WorldManager) missionLanded(loc *campaign.Location, lvl *world.Level) {
	c := wm.Campaign
	if !c.FindMission(loc, setupVessel(c).Short) {
		return
	}
	_, o := c.MissionData()
	if o == nil {
		return
	}
	now := stasisNow()
	seen := map[*ecs.Entity]bool{}
	var people []*ecs.Entity
	for _, sh := range wm.ships {
		people = append(people, sh.people()...) // awake aboard any ship
	}
	if lvl != nil {
		for _, e := range lvl.Entities {
			if components.LifeOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
				people = append(people, e)
			}
		}
	}
	for _, e := range people {
		l := components.LifeOf(e)
		if seen[e] || l == nil || l.Origin != lives.OriginExpedition {
			continue
		}
		seen[e] = true
		lives.AddMoodLabelled(l, moodMissionFound, o.Mood.Label, o.Mood.Value, o.Mood.Ticks, now)
		if o.Memory != "" {
			l.Past = append(l.Past, o.Memory)
		}
	}
	message.PostMessage("Mission", o.Line) // DRAFT
}

// missionOnWake: a sleeper of this expedition woken after the place was
// found hears of it, and feels it.
func missionOnWake(c *campaign.Campaign, e *ecs.Entity) {
	_, o := c.MissionData()
	l := components.LifeOf(e)
	if o == nil || l == nil || !c.Mission.Found() || l.Origin != lives.OriginExpedition {
		return
	}
	lives.AddMoodLabelled(l, moodMissionFound, o.Mood.Label, o.Mood.Value, o.Mood.Ticks, stasisNow())
}

// placeSurvivors puts the mission's found sleepers in pods near (x, y, z)
// on the site (a derelict's people, still asleep): each of an earlier
// crossing, rolled from the place's own seed. Once.
func placeSurvivors(c *campaign.Campaign, loc *campaign.Location, lvl *world.Level, x, y, z int) {
	m := c.Mission
	if m == nil || loc.ID != m.LocationID || m.Survivors <= 0 || m.Placed {
		return
	}
	m.Placed = true
	rng := rand.New(rand.NewSource(loc.Seed*31 + 7))
	for i := 0; i < m.Survivors; i++ {
		px, py, pz := freeLandingTile(lvl, x+i*2-m.Survivors, y, z)
		pod, err := factory.Create(survivorPod, px, py, pz)
		if err != nil {
			return
		}
		p := lives.RollWith(rng, lives.RollOptions{Origin: originEarlier})
		sp := components.StasisPodOf(pod)
		sp.Sleeper, sp.Found = &p, true
		setPodSprite(pod)
		lvl.AddEntity(pod)
	}
}

// isFoundPod reports whether pod is a found sleeper's pod on the level in
// orbit, woken where it stands.
func (wm *WorldManager) isFoundPod(pod *ecs.Entity) bool {
	sp := components.StasisPodOf(pod)
	at := wm.site()
	if sp == nil || !sp.Found || at == nil || at.level == nil {
		return false
	}
	lvl := at.level
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		if slices.Contains(list, pod) {
			return true
		}
	}
	return false
}

// wakeFoundPod wakes a found sleeper beside their pod, one of the landing
// party now (the colony in orbit), and leaves the pod empty.
func (wm *WorldManager) wakeFoundPod(pod *ecs.Entity) (*ecs.Entity, error) {
	sp := components.StasisPodOf(pod)
	at := wm.site() // with no ship left, the colony on screen
	lvl := at.level
	pc, ok := entityPos(pod)
	if !ok {
		return nil, fmt.Errorf("the pod is nowhere") // DRAFT
	}
	x, y, z := freeLandingTile(lvl, pc.GetX(), pc.GetY()+1, pc.GetZ())
	e, err := factory.Create(personBlueprint, x, y, z)
	if err != nil {
		return nil, err
	}
	tagColonistSettlement(e, at.colonyName())
	lives.Apply(e, *sp.Sleeper)
	sp.Sleeper, sp.Found = nil, false
	setPodSprite(pod)
	lvl.AddEntity(e)
	message.PostMessage("Mission", fmt.Sprintf("%s wakes from a stasis that outlasted their ship.", colonistName(e))) // DRAFT
	return e, nil
}

// missionCursor lays a mission's structures in a row: n built so far, the
// right edge of the last (from the landing) and the row's offset down.
type missionCursor struct{ n, right, y int }

// missionOffset is where a mission structure goes from the landing (ax,
// ay): the first a walk away on ground the landing reaches (vaultSite),
// each next one beside the one before; always on the map.
func missionOffset(lvl *world.Level, ax, ay, az int, f *campaign.QuestFixture, cur *missionCursor) (int, int) {
	var ox, oy int
	if cur.n == 0 {
		if vx, vy, ok := vaultSite(lvl, ax, ay, az, f.StructW, f.StructH, 5); ok {
			ox, oy = vx-ax, vy-ay
		} else {
			ox, oy = 30, 0
		}
		cur.y = oy
	} else {
		ox, oy = cur.right+4+f.StructW/2, cur.y
	}
	hw, hh := f.StructW/2+2, f.StructH/2+2
	ox = min(max(ax+ox, hw), lvl.GetWidth()-1-hw) - ax
	oy = min(max(ay+oy, hh), lvl.GetHeight()-1-hh) - ay
	cur.n++
	cur.right = ox + f.StructW/2
	return ox, oy
}

// missionColor is the mission's colour on the Star Map: the old charts'
// circle and the info panel's tag.
var missionColor = color.RGBA{220, 190, 120, 255}

// drawOldCharts draws the mission's place as the crew remember it, until
// they land there: a dashed circle round (near) it and its label ("where
// the colony should be"). The place itself shows only once seen, like any
// system.
func (p *starMapPanel) drawOldCharts(canvas *ebiten.Image) {
	c := p.campaign
	m, _ := c.MissionData()
	if m == nil || c.Mission.Found() || observerRun() || spreadRun() {
		return
	}
	cx, cy := p.worldToScreen(c.Mission.ChartX, c.Mission.ChartY)
	r := float32(c.Mission.ChartR * p.zoom)
	col := color.RGBA{missionColor.R, missionColor.G, missionColor.B, 170}
	const dashes = 24
	for i := 0; i < dashes; i++ {
		a0 := float64(i) * 2 * math.Pi / dashes
		a1 := a0 + math.Pi/dashes
		vector.StrokeLine(canvas, cx+r*float32(math.Cos(a0)), cy+r*float32(math.Sin(a0)),
			cx+r*float32(math.Cos(a1)), cy+r*float32(math.Sin(a1)), 1.5, col, true)
	}
	w, _ := mlge_text.Measure(m.Chart, 11)
	mlge_text.Draw(canvas, m.Chart, 11, int(cx)-int(w)/2, int(cy-r)-16, col)
}
