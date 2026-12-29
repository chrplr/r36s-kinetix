// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"path"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/chrplr/pgzgo"
)

// The R36S panel. The game draws in Width x Height units, which SDL scales to it:
// the square arena becomes 480x480, centred between two black bars.
const (
	screenWidth  = 640
	screenHeight = 480
)

type State int

const (
	StateTitle State = iota
	StatePlay
	StateGameOver
)

var (
	state       State
	paused      bool
	game        *Game
	totalFrames int

	assets           *Assets
	audio            *Audio
	keyboardControls *KeyboardControls
	aiControls       *AIControls
	joystickControls *JoystickControls

	startLatch latch

	terminated atomic.Bool // set when the system asks the program to stop
)

// latch reports a press once. pgzgo may run two updates on the same input
// snapshot, and its own "pressed" queries are then true in both, which would
// pause and unpause at once.
type latch struct{ down bool }

func (l *latch) pressed(down bool) bool {
	p := down && !l.down
	l.down = down
	return p
}

// startControls returns the controller the player just pressed fire or Start on
// (keyboard takes priority over the gamepad), or nil if there was no press.
func startControls(start bool) Controls {
	if keyboardControls.firePressed() || start && keyP() {
		return keyboardControls
	}
	if joystickControls.firePressed() || start {
		return joystickControls
	}
	return nil
}

func update() {
	keyboardControls.update()
	joystickControls.update()
	start := startLatch.pressed(startDown())

	if terminated.Load() || startDown() && selectDown() {
		app.Quit()
		return
	}

	if paused {
		if start {
			paused = false
		}
		return
	}

	totalFrames++

	switch state {
	case StateTitle:
		aiControls.update()
		game.Update()
		if c := startControls(start); c != nil {
			game = NewGame(c, 3, assets, audio)
			state = StatePlay
			audio.StopMusic()
		}

	case StatePlay:
		if game.lives <= 0 {
			game.playSound("game_over", 1)
			state = StateGameOver
		} else if start {
			paused = true
		} else {
			game.Update()
		}

	case StateGameOver:
		if startControls(start) != nil {
			showTitle()
		}
	}
}

// showTitle starts the title screen, over a game played by the computer.
func showTitle() {
	game = NewGame(aiControls, 3, assets, audio)
	state = StateTitle
	audio.PlayMusic("title_theme", 0.3)
}

func draw() {
	game.Draw()

	switch state {
	case StateTitle:
		assets.Blit("title", 0, 0)
		assets.Blit("startgame", 20, 80)
		assets.Blit("start"+itoa((totalFrames/4)%13), Width/2-125, 530)

	case StatePlay:
		if paused {
			drawPause()
		}

	case StateGameOver:
		assets.Blit("gameover"+itoa((totalFrames/4)%15), Width/2-225, 450)
	}
	logFrameRate()
}

// drawPause dims the arena under a pause symbol: the game has no text font.
func drawPause() {
	assets.FillRectAlpha(0, 0, Width, Height, 0, 0, 0, 140)
	assets.FillRect(Width/2-45, Height/2-60, 30, 120, 230, 230, 230)
	assets.FillRect(Width/2+15, Height/2-60, 30, 120, 230, 230, 230)
}

var (
	rateStart  time.Time
	rateFrames int
)

// logFrameRate reports the measured drawing rate every 10 seconds.
func logFrameRate() {
	if rateStart.IsZero() {
		rateStart = time.Now()
		return
	}
	rateFrames++
	if d := time.Since(rateStart); d >= 10*time.Second {
		log.Printf("%.1f frames/s over %.0f s", float64(rateFrames)/d.Seconds(), d.Seconds())
		rateStart, rateFrames = time.Now(), 0
	}
}

// setupDisplay scales the game's coordinates to the screen.
func setupDisplay(r *sdl.Renderer) {
	if err := r.SetLogicalPresentation(Width, Height, sdl.LOGICAL_PRESENTATION_LETTERBOX); err != nil {
		log.Printf("cannot scale the display: %v", err)
	}
	if err := r.SetVSync(1); err != nil {
		log.Printf("no vsync: %v", err)
	}
	sdl.HideCursor()
}

// logSystem records what the device offers: the log is the only diagnostic
// available when the game is started from the handheld's menu.
func logSystem(r *sdl.Renderer) {
	name, _ := r.Name()
	log.Printf("video %s, renderer %s, audio %s, %d sounds",
		sdl.GetCurrentVideoDriver(), name, sdl.GetCurrentAudioDriver(), app.Audio.SoundCount())

	ids, err := sdl.GetJoysticks()
	if err != nil {
		log.Printf("cannot list joysticks: %v", err)
	}
	for _, id := range ids {
		// go-sdl3's GUID methods panic; the mapping starts with the GUID anyway.
		name, _ := id.JoystickNameForID()
		log.Printf("joystick %q, mapping %q", name, id.GamepadMapping())
	}
	if !app.Gamepad.Connected() {
		log.Print("no usable gamepad: keyboard only")
	}
}

// preloadImages decodes the images before play starts. pgzgo otherwise decodes
// each one when it is first drawn, which could delay frames on a slow processor.
func preloadImages() {
	entries, err := imagesFS.ReadDir("images")
	if err != nil {
		log.Printf("cannot list the images: %v", err)
	}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), path.Ext(e.Name()))
		if strings.HasPrefix(name, "meanie") {
			continue // enemies, which this version of the game does not have
		}
		if assets.Texture(name) == nil {
			log.Printf("cannot load image %s", name)
		}
	}
}

// setup prepares everything the loop needs. The test uses it too, so that it
// covers what runs on the device.
func setup(a *pgzgo.App) {
	app = a
	assets = a.Screen
	audio = a.Audio
	setupDisplay(a.Renderer())
	logSystem(a.Renderer())
	preloadImages()

	keyboardControls = &KeyboardControls{}
	aiControls = &AIControls{}
	joystickControls = &JoystickControls{}
}

func main() {
	r36s := flag.Bool("r36s", false, "run on the handheld: fullscreen, with -mapping applied to its controls")
	mapping := flag.String("mapping", r36sMapping, "SDL gamepad mapping used with -r36s")
	flag.Parse()
	log.SetOutput(os.Stdout)
	launched := time.Now()

	// go-sdl3 intercepts these signals to remove its temporary files, without
	// exiting, so the game has to stop itself.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-signals
		terminated.Store(true)
	}()

	no := false
	cfg := pgzgo.Config{
		Title:       "Kinetix",
		Width:       screenWidth,
		Height:      screenHeight,
		Images:      imagesFS,
		Audio:       audioFS,
		QuitOnStart: &no, // Start pauses; Start+Select quits
	}
	if *r36s {
		cfg.Fullscreen = true
		cfg.OpenGLES = true // the only OpenGL its driver has
		cfg.GamepadMapping = *mapping
	}
	a, err := pgzgo.New(cfg)
	if err != nil {
		log.Fatalf("cannot start: %v", err)
	}
	defer a.Close()

	setup(a)
	log.Printf("loaded in %.1f s", time.Since(launched).Seconds())

	showTitle()
	a.Loop(
		func(*pgzgo.App) { update() },
		func(*pgzgo.App) { draw() },
	)
}
