package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

// scriptEvent is one fake keystroke for the README animation.
type scriptEvent struct {
	T   float64 `json:"t"`
	X   float32 `json:"x"`
	Y   float32 `json:"y"`
	Big bool    `json:"big"`
}

type script struct {
	W    int           `json:"w"`
	H    int           `json:"h"`
	FPS  int           `json:"fps"`
	Secs float64       `json:"secs"`
	Keys []scriptEvent `json:"keys"`
}

// renderFrames plays a keystroke script through the particle system and writes
// transparent PNG frames. It is how the README animation is made.
func renderFrames(dir, scriptPath string, mode Mode, size float32) error {
	if scriptPath == "" {
		return fmt.Errorf("-frames needs -script")
	}
	raw, err := os.ReadFile(scriptPath)
	if err != nil {
		return err
	}
	var sc script
	if err := json.Unmarshal(raw, &sc); err != nil {
		return err
	}
	if sc.W <= 0 || sc.H <= 0 || sc.FPS <= 0 || sc.Secs <= 0 {
		return fmt.Errorf("script needs w, h, fps and secs")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sys := NewSystem(7, size)
	dt := float32(1) / float32(sc.FPS)
	n := int(sc.Secs * float64(sc.FPS))
	next := 0
	buf := make([]byte, sc.W*sc.H*4)
	for f := 0; f < n; f++ {
		t := float64(f) / float64(sc.FPS)
		for next < len(sc.Keys) && sc.Keys[next].T <= t {
			k := sc.Keys[next]
			kind := BurstKey
			if k.Big {
				kind = BurstBig
			}
			sys.Emit(k.X, k.Y, mode, kind)
			next++
		}
		sys.Step(dt)
		for i := range buf {
			buf[i] = 0
		}
		sys.Render(buf, sc.W*4, sc.W, sc.H, 0, 0)
		img := image.NewNRGBA(image.Rect(0, 0, sc.W, sc.H))
		for i := 0; i < sc.W*sc.H; i++ {
			b, g, r, a := buf[i*4], buf[i*4+1], buf[i*4+2], buf[i*4+3]
			if a > 0 { // un-premultiply
				r = byte(min(255, int(r)*255/int(a)))
				g = byte(min(255, int(g)*255/int(a)))
				b = byte(min(255, int(b)*255/int(a)))
			}
			img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = r, g, b, a
		}
		out, err := os.Create(filepath.Join(dir, fmt.Sprintf("frame_%04d.png", f)))
		if err != nil {
			return err
		}
		if err := png.Encode(out, img); err != nil {
			out.Close()
			return err
		}
		out.Close()
	}
	return nil
}
