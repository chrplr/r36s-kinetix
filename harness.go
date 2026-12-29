// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

// This file is the only glue between the game and the pgzgo harness. It owns the
// embedded assets (the //go:embed directives must live in this package, since
// embed can only reach files under the importing package's directory), names the
// harness types the way the game code refers to them, and adapts the game's
// input helpers onto the harness keyboard/gamepad.

import (
	"embed"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/chrplr/pgzgo"
)

// Assets and Audio are the game's names for the harness drawing surface and
// mixer, so the rest of the game code reads naturally (assets.Blit, audio.Play…).
type Assets = pgzgo.Screen
type Audio = pgzgo.Audio

//go:embed images
var imagesFS embed.FS

//go:embed sounds music
var audioFS embed.FS

// app is the running harness; the input wrappers below read from its per-frame
// keyboard and gamepad snapshots.
var app *pgzgo.App

// Keyboard bindings used by KeyboardControls.
func keyLeft() bool  { return app.Keyboard.Held(sdl.SCANCODE_LEFT) }
func keyRight() bool { return app.Keyboard.Held(sdl.SCANCODE_RIGHT) }
func keySpace() bool { return app.Keyboard.Held(sdl.SCANCODE_SPACE) }
func keyEnter() bool {
	return app.Keyboard.Held(sdl.SCANCODE_RETURN) || app.Keyboard.Held(sdl.SCANCODE_KP_ENTER)
}
func keyP() bool { return app.Keyboard.Held(sdl.SCANCODE_P) }

// Gamepad bindings used by JoystickControls.
func padLeft() bool     { return app.Gamepad.Left() }
func padRight() bool    { return app.Gamepad.Right() }
func padAxisX() float64 { return app.Gamepad.AxisX() }
func padButton0() bool  { return app.Gamepad.Button0() }
func padButton1() bool  { return app.Gamepad.Button1() }

// r36sMapping names the raw buttons and axes of the R36S's built-in controls.
// The GUID is a placeholder: pgzgo applies the mapping to whatever joystick is
// present. The numbers are those of ArkOS's "GO-Super Gamepad". The game does not
// use x, y, the shoulder buttons, the triggers or the right stick.
const r36sMapping = "00000000000000000000000000000000,R36S," +
	"a:b1,b:b0,x:b2,y:b3," +
	"leftshoulder:b4,rightshoulder:b5,lefttrigger:b6,righttrigger:b7," +
	"dpup:b8,dpdown:b9,dpleft:b10,dpright:b11," +
	"back:b12,start:b13,leftstick:b14,rightstick:b15," +
	"leftx:a0,lefty:a1,rightx:a2,righty:a3,"
