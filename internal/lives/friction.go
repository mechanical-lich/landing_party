package lives

import "github.com/mechanical-lich/landing_party/internal/components"

// Stage 3 of colonist lives: friction (docs/developer/lives.md).

// FrictionRules is data/lives.json's friction block.
type FrictionRules struct {
	ArgueBelow   int `json:"argue_below"`
	ArgueMood    int `json:"argue_mood"`
	ArgueOpinion int `json:"argue_opinion"`
	BrawlBelow   int `json:"brawl_below"`
	BrawlMood    int `json:"brawl_mood"`
	BrawlDamage  int `json:"brawl_damage"`
	BrawlBlows   int `json:"brawl_blows"`
	BrawlOpinion int `json:"brawl_opinion"`
	FeudReach    int `json:"feud_reach"`
	BreakMood    int `json:"break_mood"`
	BreakTicks   int `json:"break_ticks"`
	BreakDamage  int `json:"break_damage"`
	BreakReach   int `json:"break_reach"`
}

// Mood reasons of stage 3.
const (
	MoodArgued    = "argued"
	MoodBrawled   = "brawled"
	MoodBrokeDown = "broke_down"
)

// Trouble kinds, told to the game (OnTrouble).
const (
	TroubleArgument = "argument"
	TroubleBrawl    = "brawl"
	TroubleWithdraw = "withdraw"
	TroubleBinge    = "binge"
	TroubleSmash    = "smash"
)

// OnTrouble is told of trouble by name (b "" for one person's); the game
// sets it (message lines, a brawl's Legends line).
var OnTrouble func(kind, a, b string)

// opinionOf is l's opinion of id (0 for a stranger).
func opinionOf(l *components.LifeComponent, id string) int {
	if t := TieOf(l, id); t != nil {
		return t.Opinion
	}
	return 0
}

// Argues reports whether a talk between a and b would be an argument.
func Argues(a *components.LifeComponent, aID string, b *components.LifeComponent, bID string) bool {
	f := Get().Friction
	low := opinionOf(a, bID) < f.ArgueBelow || opinionOf(b, aID) < f.ArgueBelow
	sour := a.Mood < f.ArgueMood || b.Mood < f.ArgueMood
	return low && sour
}

// Brawls reports whether an argument between a and b comes to blows.
func Brawls(a *components.LifeComponent, aID string, b *components.LifeComponent, bID string) bool {
	f := Get().Friction
	return opinionOf(a, bID) <= f.BrawlBelow && opinionOf(b, aID) <= f.BrawlBelow &&
		(a.Mood < f.BrawlMood || b.Mood < f.BrawlMood)
}

// FrictionMult is l's friction trait multiplier (hothead 1.5, easygoing
// 0.6; 1 for neither).
func FrictionMult(l *components.LifeComponent) float64 {
	m := 1.0
	for _, id := range l.Traits {
		if t := Get().Trait(id); t != nil && t.Effect.Kind == EffectTie && t.Effect.Target == "friction" && t.Effect.Mult > 0 {
			m *= t.Effect.Mult
		}
	}
	return m
}

// Sour moves l's opinion of id down by loss (negative), scaled by l's
// friction traits.
func Sour(l *components.LifeComponent, id, name string, loss int) *components.Tie {
	return ShiftOpinion(l, id, name, int(float64(loss)*FrictionMult(l)))
}

// Feuding reports whether l counts id an enemy (they avoid each other).
func Feuding(l *components.LifeComponent, id string) bool {
	t := TieOf(l, id)
	return t != nil && TieLevelOf(t.Opinion).ID == TieEnemy
}

// BreakKind picks how a person breaks from a number (a hash of who and the
// day): withdraw, binge, picks a fight (argument), breaks something.
func BreakKind(n uint32) string {
	return []string{TroubleWithdraw, TroubleBinge, TroubleArgument, TroubleSmash}[n%4]
}
