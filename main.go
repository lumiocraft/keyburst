// Lumio Keyburst: every key you press lets off a little burst of hearts,
// stars and sparkles on your screen. Tiny, click-through, Windows 10/11.
package main

import (
	"flag"
	"fmt"
	"os"
)

// Version is set at build time with -ldflags "-X main.Version=...".
var Version = "dev"

// Config holds the command line options.
type Config struct {
	Mode     Mode
	Size     float32
	At       string // auto, caret or mouse
	Selftest bool
}

func main() {
	var (
		modeS    = flag.String("mode", "mixed", "mixed, hearts, stars or sparkles")
		size     = flag.Float64("size", 1.0, "particle size multiplier (0.5 to 3)")
		at       = flag.String("at", "auto", "where bursts appear: auto, caret or mouse")
		selftest = flag.Bool("selftest", false, "open the overlay, draw a few frames and exit (for CI)")
		frames   = flag.String("frames", "", "developer tool: render a script of keystrokes to PNG frames in this directory")
		script   = flag.String("script", "", "developer tool: keystroke script (JSON) for -frames")
		version  = flag.Bool("version", false, "print the version and exit")
	)
	flag.Parse()

	if *version {
		fmt.Println("Lumio Keyburst", Version)
		return
	}
	mode, ok := ParseMode(*modeS)
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown mode %q (use mixed, hearts, stars or sparkles)\n", *modeS)
		os.Exit(2)
	}
	if *size < 0.5 || *size > 3 {
		fmt.Fprintln(os.Stderr, "size must be between 0.5 and 3")
		os.Exit(2)
	}
	if *at != "auto" && *at != "caret" && *at != "mouse" {
		fmt.Fprintln(os.Stderr, "at must be auto, caret or mouse")
		os.Exit(2)
	}
	if *frames != "" {
		if err := renderFrames(*frames, *script, mode, float32(*size)); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	cfg := Config{Mode: mode, Size: float32(*size), At: *at, Selftest: *selftest}
	os.Exit(runOverlay(cfg))
}
