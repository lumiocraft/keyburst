//go:build !windows

package main

import (
	"fmt"
	"os"
)

func runOverlay(cfg Config) int {
	fmt.Fprintln(os.Stderr, "Lumio Keyburst's overlay runs on Windows 10 and 11 only.")
	return 1
}
