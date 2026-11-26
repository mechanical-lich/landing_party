package game

import (
	_ "image/png"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/audio"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/mlge/event"
	"github.com/mechanical-lich/mlge/input"
	"github.com/mechanical-lich/mlge/resource"
	"github.com/mechanical-lich/mlge/state"
	"github.com/mechanical-lich/mlge/task"
	"github.com/mechanical-lich/mlge/vmtest/guest"
)

type Game struct {
	// frames counts updates: the task clock is game time, start plus one
	// TPS-th of a second per update (see gameTime).
	frames int64
	start  time.Time

	title        string
	StateMachine state.StateMachine
	InputManager *input.InputManager
	Audio        *audio.System
}

func NewGame(title string) (*Game, error) {
	g := &Game{title: title, InputManager: input.NewInputManager(event.GetQueuedInstance())}
	ebiten.SetWindowSize(config.Global().ScreenWidth, config.Global().ScreenHeight)
	ebiten.SetWindowTitle(title)
	ebiten.SetTPS(tps)

	// Tasks are stamped and a stopped task's restart delay timed on game
	// time, not the wall clock, so a run faster than real time (vmtest)
	// plays the same every time. Starting from the wall clock keeps a saved
	// task's stamp in the past when it is loaded.
	g.start = time.Now()
	task.SetClock(g.gameTime)

	if err := resource.LoadAssetsFromJSON("data/assets.json"); err != nil {
		return nil, err
	}

	// Audio is non-critical: log and continue silently if the sound map fails
	// to load rather than blocking startup.
	if a, err := audio.New("data/audio.json"); err != nil {
		log.Printf("audio: disabled (%v)", err)
	} else {
		g.Audio = a
	}
	// Apply the player's saved audio settings (config.local.json overrides).
	cfg := config.Global()
	audio.ApplyVolumes(cfg.UIVolume, cfg.GameVolume, cfg.MusicVolume)
	audio.SetFootstepAudio(cfg.FriendlyFootsteps, cfg.EnemyFootsteps)

	g.StateMachine.PushState(NewTitleState())
	return g, nil
}

// vmHook builds the VM play-testing hook; set by vmhook.go in guest builds
// (-tags ebitenginevmguest) and nil otherwise.
var vmHook func(*Game) guest.Hook

func (g *Game) Run() error {
	var h guest.Hook
	if vmHook != nil {
		h = vmHook(g)
	}
	// Wrap returns g itself unless this is a guest build run by vmtest.
	return ebiten.RunGame(guest.Wrap(g, h))
}

// tps is the game's updates a second.
const tps = 60

// gameTime is the task clock: the game's start plus the time its updates
// stand for, which is real time in normal play.
func (g *Game) gameTime() time.Time {
	return g.start.Add(time.Duration(g.frames) * time.Second / tps)
}

func (g *Game) Update() error {
	g.frames++
	g.InputManager.HandleInput()
	event.GetQueuedInstance().HandleQueue()
	g.Audio.Update() // drain finished voices; safe on a nil System
	g.StateMachine.Update()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.StateMachine.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return config.Global().ScreenWidth, config.Global().ScreenHeight
}
