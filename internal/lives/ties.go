package lives

import (
	"sort"

	"github.com/mechanical-lich/landing_party/internal/components"
)

// Stage 2 of colonist lives: ties (docs/developer/lives.md).

// TieRules is data/lives.json's ties block.
type TieRules struct {
	// Levels, highest first: an opinion at or above Min (the last one, at
	// or below) is that level.
	Levels []TieLevel `json:"levels"`
	// Events are the opinion changes by event id (talk, sour_talk, worked,
	// ate, slept, fought).
	Events map[string]int `json:"events"`
	// TalkCooldown is the ticks between a pair's talks; TalkReach how near
	// two people talk from; TalkChance the percent a turn near someone
	// becomes a talk.
	TalkCooldown int `json:"talk_cooldown"`
	TalkReach    int `json:"talk_reach"`
	TalkChance   int `json:"talk_chance"`
	// Clashes are trait pairs whose holders' talks go sour.
	Clashes [][2]string `json:"clashes"`
	// Grief by level: the mood value and how long, before loyal's scaling.
	Grief map[string]GriefRule `json:"grief"`
	// NearReach is how near a friend or an enemy counts as near.
	NearReach int `json:"near_reach"`
}

// TieLevel is one named level of opinion.
type TieLevel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Min  int    `json:"min"`
}

// GriefRule is the grief for a tie of a level.
type GriefRule struct {
	Value int `json:"value"`
	Ticks int `json:"ticks"`
}

// Tie level ids the code reads.
const (
	TieCloseFriend = "close_friend"
	TieFriend      = "friend"
	TieEnemy       = "enemy"
	TieRival       = "rival"
)

// Tie event ids.
const (
	TieTalk     = "talk"
	TieSourTalk = "sour_talk"
	TieWorked   = "worked"
	TieAte      = "ate"
	TieSlept    = "slept"
	TieFought   = "fought"
)

// TieLevelOf is the level of an opinion.
func TieLevelOf(op int) TieLevel {
	ls := Get().Ties.Levels
	if len(ls) == 0 {
		return TieLevel{ID: "stranger", Name: "stranger"}
	}
	for _, lv := range ls[:len(ls)-1] {
		if op >= lv.Min {
			return lv
		}
	}
	return ls[len(ls)-1]
}

// IsFriend reports a level of friend or better.
func IsFriend(id string) bool { return id == TieFriend || id == TieCloseFriend }

// IsFoe reports a level of rival or worse.
func IsFoe(id string) bool { return id == TieRival || id == TieEnemy }

// TieOf is l's tie to the person id (nil when they have not met).
func TieOf(l *components.LifeComponent, id string) *components.Tie {
	for i := range l.Ties {
		if l.Ties[i].ID == id {
			return &l.Ties[i]
		}
	}
	return nil
}

// Meet returns l's tie to id, making a stranger's if they had not met.
func Meet(l *components.LifeComponent, id, name string) *components.Tie {
	if t := TieOf(l, id); t != nil {
		if name != "" {
			t.Name = name
		}
		return t
	}
	l.Ties = append(l.Ties, components.Tie{ID: id, Name: name})
	return &l.Ties[len(l.Ties)-1]
}

// warmth is the sum of l's warmth trait effects (warm 1, prickly -1).
func warmth(l *components.LifeComponent) int {
	w := 0
	for _, id := range l.Traits {
		if t := Get().Trait(id); t != nil && t.Effect.Kind == EffectTie && t.Effect.Target == "warmth" {
			w += t.Effect.Add
		}
	}
	return w
}

// ShiftOpinion moves l's opinion of id by delta, a gain scaled by l's warmth
// (warm 1.5 times, prickly half), clamped to -100..100. It returns the tie.
func ShiftOpinion(l *components.LifeComponent, id, name string, delta int) *components.Tie {
	t := Meet(l, id, name)
	if delta > 0 {
		switch w := warmth(l); {
		case w > 0:
			delta = (delta*3 + 1) / 2
		case w < 0:
			delta = max(1, delta/2)
		}
	}
	t.Opinion = max(-100, min(100, t.Opinion+delta))
	return t
}

// Event is a tie event between two people: each one's view of the other
// moves by the event's amount. It returns the pair's new moment ("" none):
// close_friend when both now see the other so, enemy likewise, once each.
func Event(a *components.LifeComponent, aID, aName string, b *components.LifeComponent, bID, bName, event string) string {
	d, ok := Get().Ties.Events[event]
	if !ok {
		return ""
	}
	ta := ShiftOpinion(a, bID, bName, d)
	tb := ShiftOpinion(b, aID, aName, d)
	la, lb := TieLevelOf(ta.Opinion).ID, TieLevelOf(tb.Opinion).ID
	for _, m := range []string{TieCloseFriend, TieEnemy} {
		if la == m && lb == m && ta.Moment != m {
			ta.Moment, tb.Moment = m, m
			return m
		}
	}
	return ""
}

// Clash reports whether two people's traits clash (their talks go sour).
func Clash(a, b *components.LifeComponent) bool {
	has := func(l *components.LifeComponent, id string) bool {
		for _, t := range l.Traits {
			if t == id {
				return true
			}
		}
		return false
	}
	for _, c := range Get().Ties.Clashes {
		if has(a, c[0]) && has(b, c[1]) || has(a, c[1]) && has(b, c[0]) {
			return true
		}
	}
	return false
}

// GriefFor is the grief mood a death gives someone with tie t (ok false:
// none). Loyal doubles it.
func GriefFor(l *components.LifeComponent, t *components.Tie) (value, ticks int, ok bool) {
	g, found := Get().Ties.Grief[TieLevelOf(t.Opinion).ID]
	if !found {
		return 0, 0, false
	}
	value, ticks = g.Value, g.Ticks
	for _, id := range l.Traits {
		if tr := Get().Trait(id); tr != nil && tr.Effect.Kind == EffectTie && tr.Effect.Target == "grief" && tr.Effect.Mult > 0 {
			value = int(float64(value) * tr.Effect.Mult)
			ticks = int(float64(ticks) * tr.Effect.Mult)
		}
	}
	return value, ticks, true
}

// Forget drops l's tie to id (after the grief for them).
func Forget(l *components.LifeComponent, id string) {
	for i := range l.Ties {
		if l.Ties[i].ID == id {
			l.Ties = append(l.Ties[:i], l.Ties[i+1:]...)
			return
		}
	}
}

// TiesByStrength is l's ties, strongest (by size of opinion) first, then by
// name.
func TiesByStrength(l *components.LifeComponent) []components.Tie {
	out := append([]components.Tie(nil), l.Ties...)
	sort.SliceStable(out, func(i, j int) bool {
		ai, aj := abs(out[i].Opinion), abs(out[j].Opinion)
		if ai != aj {
			return ai > aj
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// OnMoment is told of a pair's moment (close friends, enemies) by name; the
// game sets it (a message line and a Legends line).
var OnMoment func(moment, a, b string)
