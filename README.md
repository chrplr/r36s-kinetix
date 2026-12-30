# Kinetix for the R36S

A version of [kinetix-go](https://github.com/chrplr/kinetix-go) for the R36S handheld
running ArkOS. It is a brick-breaker in the style of Breakout and Arkanoid.

SDL, images and sounds are all inside the program, so nothing needs to be installed
on the device.

## Status

Works on an R36S running ArkOS. One session on 2026-12-29, measured from the game's own
log: 2.6 s to load, then 59.4 to 59.9 frames per second (eleven 10-second averages).

## Controls

| Action | R36S | Keyboard (PC testing) |
|--------|------|-----------------------|
| Move the bat | D-pad or left stick | Left / Right |
| Launch the ball, fire the gun | A or B | Space or Enter |
| Begin a game | A, B or Start | Space, Enter or P |
| Pause / resume | Start | P |
| Quit | Start + Select | Esc |

## How to play

Bounce the ball off the bat to break the bricks, then leave through the exit that opens
at the bottom right to reach the next level. Losing the last ball in play costs a life.

Some bricks drop capsules. Catch them for a wider bat, a gun, a magnet, three balls for
one, slower balls, an extra life or an early exit. Two are traps: a smaller bat and
faster balls.

## Install

1. Download `kinetix-r36s.zip` from the
   [latest release](https://github.com/chrplr/r36s-kinetix/releases/latest).
2. Insert the SD card in a PC and unzip the file into the `ports` folder of the
   EASYROMS partition.

The card should then contain:

```
ports/Kinetix.sh
ports/kinetix/kinetix
```

Eject the card properly, put it back in the R36S and look for Kinetix under "Ports".

## Troubleshooting

Each run writes `ports/kinetix/log.txt`: display, sound and joystick found, loading
time, and frames per second every 10 seconds.

- **Buttons do the wrong thing, or nothing.** Run
  [r36s-go-sdl3-demo-app](https://github.com/chrplr/r36s-go-sdl3-demo-app), which shows
  the number of each button you press, and compare with `r36sMapping` in `harness.go`.
  To try other numbers without rebuilding, add `-mapping '...'` after `-r36s` in
  `Kinetix.sh`.
- **No picture.** Try `SDL_KMSDRM_DEVICE_INDEX=1` in `Kinetix.sh`.

## Development

Building needs Go 1.26.5 or later, `make` and `zip`.

- `make package` builds `dist/kinetix-r36s.zip`.
- `make install EASYROMS=/media/you/EASYROMS` builds and copies to the SD card.
- `go run .` opens a 640×480 window on a PC.
- `make test` plays through the game offscreen with a simulated R36S joystick. Set
  `SHOTS=/some/folder` to save screenshots.

Differences from kinetix-go: the 640×640 arena is scaled to 480×480 and centred on the
640×480 screen, Start pauses instead of quitting, B also fires, and images are loaded
before play starts. The rules, physics and levels are unchanged.

## Provenance and licence

Ported to Go from the Python original in *Code the Classics Volume 2*; see Raspberry Pi
Press's [Code the Classics — Volume 2](https://github.com/raspberrypipress/Code-the-Classics-Vol2)
repository.

Copyright (C) 2026 Christophe Pallier. The Go source code is licensed under the
[Apache License, Version 2.0](LICENSE). That licence covers the Go source only: the
game design and original assets remain © their respective authors / Raspberry Pi Press.

The licences of SDL and of the other software inside the program are in
[LICENSES-third-party](LICENSES-third-party).
