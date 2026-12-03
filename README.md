<div align="center">

# keyburst

**Every key you press lets off a tiny burst of hearts, stars and sparkles.**

A little desktop toy by [lumiocraft](https://github.com/lumiocraft). About 2.5 MB, no install, light on memory, and it never gets in the way of your clicks.

![keyburst: before typing, nothing is drawn](docs/1-idle.png)
![keyburst: a small burst per key press](docs/2-typing.png)
![keyburst: a bigger burst on Space or Enter](docs/3-burst.png)

*Particles are drawn by the app's own renderer (`-frames` mode) and placed over a mock editor window, because a live Windows capture is not possible from the build machine.*

[![CI](https://github.com/lumiocraft/keyburst/actions/workflows/ci.yml/badge.svg)](https://github.com/lumiocraft/keyburst/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-ff8fc0.svg)](LICENSE)
![Platform: Windows 10/11](https://img.shields.io/badge/platform-Windows%2010%2F11-555555.svg)

</div>

## Start here

1. Download the zip for your PC from the [latest release](https://github.com/lumiocraft/keyburst/releases/latest): `windows-amd64` for most PCs, `windows-arm64` for Windows on ARM.

2. Unzip it anywhere and double-click `keyburst.exe`. Nothing to install.

3. Start typing. A small heart appears in the system tray, and the effect plays as you type.

## Why

Typing is better when the screen cheers you on. keyburst draws small, colorful pastel particles next to your text cursor while you type. Hit **Space** or **Enter** for a bigger burst. That's the whole app.

- **Tiny.** One file of about 2.5 MB. No runtime, no installer, no dependencies.
- **Light.** It draws only the small patch of screen where particles are, and goes fully idle (window hidden) when you stop typing.
- **Click-through.** The overlay never takes focus or mouse clicks. You can't tell it's there until you type.
- **Private.** It only checks *whether* a key is down. It never reads which character you typed, never stores anything, and never touches the network. The code is short, read it.
- **Cute.** Hearts, stars, sparkles and dots in a pastel palette, with a pop-in and a soft fade.

## Install

1. Download the latest zip for your PC from the [Releases page](https://github.com/lumiocraft/keyburst/releases/latest) (`windows-amd64` for most PCs, `windows-arm64` for Windows on ARM).
2. Unzip it anywhere and double-click `keyburst.exe`.

   Older downloads shipped as `lumio-keyburst.exe`. It is the same program under its old name; new releases use `keyburst.exe`.
3. Start typing. A small heart appears in your system tray.

Windows SmartScreen may say the app is unrecognized, because the file is new and not code-signed. Click **More info**, then **Run anyway**. If you'd rather not trust a binary, [build it yourself](#build-from-source), it takes one command.

To start it with Windows, press `Win + R`, type `shell:startup`, and drop a shortcut to `keyburst.exe` in that folder.

## Use

Right-click (or click) the heart in the system tray:

| Item | What it does |
| --- | --- |
| Pause / Resume bursts | Turns the effect off and on |
| Mixed, Hearts, Stars, Sparkles | Picks which shapes appear |
| Quit | Closes the app |

Can't find the tray icon? Press **Ctrl + Shift + Alt + Q** to quit.

Command line options (run from a terminal, or put them in a shortcut's target):

```text
keyburst.exe [-mode mixed|hearts|stars|sparkles] [-size 1.0] [-at auto|caret|mouse]

  -mode   which shapes appear (default mixed)
  -size   particle size multiplier, 0.5 to 3 (default 1.0)
  -at     where bursts appear: the text cursor (caret), the mouse pointer, or
          auto = caret when the app exposes one, mouse pointer otherwise (default)
  -version
```

Some apps (many browsers and Electron apps) don't tell Windows where their text cursor is. In those, `auto` puts the burst at your mouse pointer.

## Uninstall

Keyburst is a portable app and saves no settings file. Quit it from its tray menu (or press **Ctrl + Shift + Alt + Q**), then delete the folder you unzipped. Keyburst never adds itself to startup. Only if you added a startup shortcut yourself: press `Win + R`, type `shell:startup`, and delete the shortcut you made there.

## Build from source

You need [Go](https://go.dev/dl/) 1.21 or newer. No other dependencies.

```bash
git clone https://github.com/lumiocraft/keyburst.git
cd keyburst
go test ./...
# on Windows:
go build -ldflags "-s -w -H windowsgui" -o keyburst.exe .
# from Linux or macOS, cross-compile:
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H windowsgui" -o keyburst.exe .
```

The particle engine (`particles.go`) is plain Go and its tests run on any OS. The Windows window, tray and keyboard code lives in `overlay_windows.go`. GitHub Actions builds the app on a real Windows machine and runs `keyburst -selftest` (opens the overlay, draws 40 frames, exits) on every push.

The README animation is a plain SVG. For a pixel-exact capture of the real renderer, `keyburst -frames out -script script.json` renders a scripted keystroke sequence to transparent PNG frames.

## How it works

- Keys are detected by polling `GetAsyncKeyState` dozens of times a second. It only reports up/down, so there is no keyboard hook and nothing to log.
- The overlay is a layered, topmost, click-through window (`WS_EX_LAYERED | WS_EX_TRANSPARENT | WS_EX_NOACTIVATE`). Each frame is drawn in software into a premultiplied-alpha bitmap and handed to `UpdateLayeredWindow`.
- Shapes are signed distance fields sampled from tiny pre-computed tables, which gives smooth edges at a very low cost.
- The window is resized every frame to the box around the live particles, so idle cost is close to zero.

## Roadmap

- macOS and Linux overlays
- Custom colors and sounds
- A tiny settings window

Ideas and pull requests are welcome. Open an issue first for anything big.

## License

[MIT](LICENSE). Created by Lumiocraft ([lumiocraft](https://github.com/lumiocraft)).

---

Made by Lumiocraft - https://github.com/lumiocraft
