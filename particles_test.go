package main

import (
	"math"
	"testing"
)

func TestParseMode(t *testing.T) {
	for _, m := range Modes {
		got, ok := ParseMode(string(m))
		if !ok || got != m {
			t.Fatalf("ParseMode(%q) = %q, %v", m, got, ok)
		}
	}
	if _, ok := ParseMode("nope"); ok {
		t.Fatal("unknown mode accepted")
	}
}

func TestEmitCountsAndCap(t *testing.T) {
	s := NewSystem(1, 1)
	s.Emit(100, 100, ModeMixed, BurstKey)
	if n := len(s.P); n < 3 || n > 5 {
		t.Fatalf("small burst made %d particles", n)
	}
	s = NewSystem(1, 1)
	s.Emit(100, 100, ModeMixed, BurstBig)
	if n := len(s.P); n < 12 || n > 16 {
		t.Fatalf("big burst made %d particles", n)
	}
	s = NewSystem(1, 1)
	for i := 0; i < 1000; i++ {
		s.Emit(0, 0, ModeMixed, BurstBig)
	}
	if len(s.P) > s.Max {
		t.Fatalf("cap broken: %d > %d", len(s.P), s.Max)
	}
}

func TestModesPickShapes(t *testing.T) {
	cases := map[Mode]Shape{ModeHearts: Heart, ModeStars: Star, ModeSparkles: Sparkle}
	for m, want := range cases {
		s := NewSystem(2, 1)
		s.Emit(0, 0, m, BurstBig)
		for _, p := range s.P {
			if p.Shape != want {
				t.Fatalf("mode %s produced shape %d", m, p.Shape)
			}
		}
	}
	s := NewSystem(3, 1)
	seen := map[Shape]bool{}
	for i := 0; i < 30; i++ {
		s.Emit(0, 0, ModeMixed, BurstBig)
		for _, p := range s.P {
			seen[p.Shape] = true
		}
		s.P = s.P[:0]
	}
	if len(seen) != int(numShapes) {
		t.Fatalf("mixed mode only produced %d shapes", len(seen))
	}
}

func TestParticlesDieAndRise(t *testing.T) {
	s := NewSystem(4, 1)
	s.Emit(500, 500, ModeMixed, BurstBig)
	if !s.Alive() {
		t.Fatal("nothing emitted")
	}
	minY := float32(math.MaxFloat32)
	for i := 0; i < 400 && s.Alive(); i++ {
		s.Step(1.0 / 60)
		for _, p := range s.P {
			if p.Y < minY {
				minY = p.Y
			}
		}
	}
	if s.Alive() {
		t.Fatal("particles never expired")
	}
	if minY >= 500 {
		t.Fatal("particles never rose above the emit point")
	}
}

func TestStepClampsHugeDelta(t *testing.T) {
	s := NewSystem(5, 1)
	s.Emit(0, 0, ModeMixed, BurstKey)
	s.Step(30) // e.g. the PC woke from sleep
	for _, p := range s.P {
		if math.IsNaN(float64(p.X)) || math.Abs(float64(p.X)) > 1000 {
			t.Fatal("huge dt threw particles away")
		}
	}
}

func TestShapesInsideAndOutside(t *testing.T) {
	for sh := Shape(0); sh < numShapes; sh++ {
		if d := sdf(sh, 0, 0.05); d >= 0 {
			t.Errorf("shape %d: centre not inside (d=%v)", sh, d)
		}
		if d := sdf(sh, 3, 3); d <= 0 {
			t.Errorf("shape %d: far point not outside (d=%v)", sh, d)
		}
		for _, v := range shapeTex[sh] {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Fatalf("shape %d has a bad distance value", sh)
			}
		}
	}
}

func TestRenderPremultipliedAndInBounds(t *testing.T) {
	s := NewSystem(6, 1.5)
	for i := 0; i < 5; i++ {
		s.Emit(300, 300, ModeMixed, BurstBig)
		s.Step(0.05)
	}
	x0, y0, x1, y1, ok := s.Bounds()
	if !ok {
		t.Fatal("no bounds")
	}
	w, h := x1-x0, y1-y0
	buf := make([]byte, w*h*4)
	s.Render(buf, w*4, w, h, x0, y0)
	lit := 0
	for i := 0; i < w*h; i++ {
		b, g, r, a := buf[i*4], buf[i*4+1], buf[i*4+2], buf[i*4+3]
		if r > a || g > a || b > a {
			t.Fatalf("pixel %d is not premultiplied: %d %d %d a=%d", i, r, g, b, a)
		}
		if a > 0 {
			lit++
		}
	}
	if lit < 100 {
		t.Fatalf("only %d lit pixels", lit)
	}
	// nothing may be drawn on the outermost ring of the bounds: the window is big enough
	for x := 0; x < w; x++ {
		if buf[x*4+3] != 0 || buf[((h-1)*w+x)*4+3] != 0 {
			t.Fatal("particles touch the top or bottom edge of Bounds()")
		}
	}
	for y := 0; y < h; y++ {
		if buf[y*w*4+3] != 0 || buf[(y*w+w-1)*4+3] != 0 {
			t.Fatal("particles touch the left or right edge of Bounds()")
		}
	}
}

func TestRenderClipsToBuffer(t *testing.T) {
	s := NewSystem(8, 3)
	s.P = append(s.P, Particle{X: -5, Y: -5, Size: 20, Age: 0.5, Life: 2, Shape: Star, Color: palette[0]})
	buf := make([]byte, 64*64*4)
	s.Render(buf, 64*4, 64, 64, 0, 0) // must not panic
	s.P[0].X, s.P[0].Y = 70, 70
	s.Render(buf, 64*4, 64, 64, 0, 0)
}

func TestSameSeedSameOutput(t *testing.T) {
	run := func() []byte {
		s := NewSystem(9, 1)
		s.Emit(100, 100, ModeMixed, BurstBig)
		s.Step(0.1)
		buf := make([]byte, 200*200*4)
		s.Render(buf, 800, 200, 200, 0, 0)
		return buf
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("output differs between runs with the same seed")
		}
	}
}

func BenchmarkFullBurstFrame(b *testing.B) {
	s := NewSystem(1, 1)
	for i := 0; i < 20; i++ {
		s.Emit(400, 300, ModeMixed, BurstBig)
	}
	s.Step(0.15)
	buf := make([]byte, 900*700*4)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Render(buf, 900*4, 900, 700, 0, 0)
	}
}
