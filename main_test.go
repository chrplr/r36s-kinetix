// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/chrplr/pgzgo"
)

// TestPlaythrough drives the real game loop with a virtual joystick that has the
// R36S's raw button numbers. Run it with "make test", which selects SDL's
// offscreen drivers. Set SHOTS to a directory to save screenshots there.
func TestPlaythrough(t *testing.T) {
	if os.Getenv("SDL_VIDEO_DRIVER") != "offscreen" {
		t.Skip("run with make test")
	}
	// Unlock at the end: a goroutine that ends locked takes its thread with it,
	// which crashes now that SDL has been unloaded.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	no := false
	a, err := pgzgo.New(pgzgo.Config{
		Title: "test", Width: screenWidth, Height: screenHeight,
		Images: imagesFS, Audio: audioFS, OpenGLES: true, QuitOnStart: &no, // not fullscreen: the offscreen display is 1024x768
	})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	id, err := sdl.AttachVirtualJoystick(&sdl.VirtualJoystickDesc{
		Version: 136, // sizeof(SDL_VirtualJoystickDesc) on 64-bit, as SDL_INIT_INTERFACE sets
		Type:    sdl.JOYSTICK_TYPE_UNKNOWN, Naxes: 4, Nbuttons: 17, Name: "R36S test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := id.SetGamepadMapping(r36sMapping); err != nil {
		t.Fatal(err)
	}
	setup(a)
	stick, err := id.OpenJoystick()
	if err != nil {
		t.Fatal(err)
	}
	defer stick.Close()
	button := func(n int32, down bool) {
		if err := stick.SetVirtualButton(n, down); err != nil {
			t.Error(err)
		}
	}
	shoot := func(name string) {
		dir := os.Getenv("SHOTS")
		if dir == "" {
			return
		}
		s, err := a.Renderer().ReadPixels(nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer s.Destroy()
		if err := s.SaveBMP(filepath.Join(dir, name+".bmp")); err != nil {
			t.Error(err)
		}
	}
	check := func(ok bool, what string) {
		if !ok {
			t.Errorf("frame %d: %s", a.Frame, what)
		}
	}

	sounds, err := audioFS.ReadDir("sounds")
	if err != nil {
		t.Fatal(err)
	}
	check(audio.SoundCount() == len(sounds), "some sounds did not load")
	for _, name := range []string{"arena0", "bat00", "ball0", "brick0", "digit0", "title"} {
		check(assets.Texture(name) != nil, "image "+name+" did not load")
	}

	// Every level, with every powerup, played by the computer.
	game = NewGame(aiControls, 3, assets, audio)
	for lvl := range LEVELS {
		game.newLevel(lvl)
		score := game.score
		for _, pu := range []int{PowerupExtendBat, PowerupGun, PowerupMagnet, PowerupSmallBat,
			PowerupMultiBall, PowerupFastBalls, PowerupSlowBalls, PowerupExtraLife} {
			b := NewBarrel(game, game.bat.X, BatTopEdge-5)
			b.btype = pu
			game.barrels = append(game.barrels, b)
			for i := 0; i < 200; i++ {
				aiControls.update()
				game.Update()
			}
		}
		check(game.score > score, "the computer should break bricks in level "+itoa(lvl))
		game.Draw()
		shoot("level" + itoa(lvl))
	}

	const (
		btnB, btnA, btnLeft, btnRight, btnSelect, btnStart = 0, 1, 10, 11, 12, 13
	)
	var y, x float64
	steps := []func(){
		func() { shoot("title"); check(app.Gamepad.Connected(), "no gamepad"); button(btnStart, true) },
		func() {
			check(state == StatePlay && !paused, "Start should begin the game, unpaused")
			check(game.balls[0].stuckToBat, "Start should not launch the ball")
			button(btnStart, false)
			x = game.bat.X
			button(btnLeft, true)
		},
		func() {
			check(game.bat.X < x, "D-pad left should move the bat")
			button(btnLeft, false)
			x = game.bat.X
			button(btnRight, true)
		},
		func() {
			check(game.bat.X > x, "D-pad right should move the bat")
			button(btnRight, false)
			x = game.bat.X
			if err := stick.SetVirtualAxis(0, -32768); err != nil {
				t.Error(err)
			}
		},
		func() {
			check(game.bat.X < x, "the left stick should move the bat")
			if err := stick.SetVirtualAxis(0, 0); err != nil {
				t.Error(err)
			}
			button(btnA, true)
		},
		func() {
			check(!game.balls[0].stuckToBat, "A should launch the ball")
			button(btnA, false)
			game.score = 123450
			game.bat.changeType(BatGun)
			button(btnB, true)
		},
		func() {
			check(len(game.bullets) > 0, "B should fire the gun")
			shoot("play")
			button(btnB, false)
			button(btnStart, true)
		},
		func() {
			check(paused, "Start should pause while held")
			y = game.balls[0].Y
			button(btnStart, false)
		},
		func() {
			check(paused && game.balls[0].Y == y, "the game should stay paused")
			shoot("paused")
			button(btnStart, true)
		},
		func() {
			check(!paused && game.balls[0].Y != y, "Start should resume")
			button(btnStart, false)
			game.activatePortal()
			button(btnRight, true)
		},
		func() { shoot("portal") },
		func() {},
		func() {
			check(game.levelNum == 1, "leaving through the portal should start the next level")
			button(btnRight, false)
			game.lives = 0
		},
		func() {
			check(state == StateGameOver, "no lives should end the game")
			shoot("game_over")
			button(btnA, true)
		},
		func() {
			check(state == StateTitle, "A should return to the title only")
			button(btnA, false)
			button(btnSelect, true)
		},
		func() { button(btnStart, true) }, // reached only if Select alone did not quit
	}
	showTitle()
	const stepFrames = 40
	next, updates := 0, 0
	a.Loop(func(*pgzgo.App) {
		update()
		// Every update twice: pgzgo does this when a frame runs late, and one
		// press must still count once.
		update()
		updates++
	}, func(*pgzgo.App) {
		draw()
		if updates >= (next+1)*stepFrames {
			if next == len(steps) {
				t.Error("Start+Select should quit")
				a.Quit()
				return
			}
			steps[next]()
			next++
		}
	})
	if next != len(steps) {
		t.Errorf("quit after step %d of %d", next, len(steps))
	}
}
