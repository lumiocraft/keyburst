package main

import (
	"math"
	"math/rand"
)

// Shape is the kind of sprite a particle is drawn as.
type Shape uint8

const (
	Heart Shape = iota
	Star
	Sparkle
	Dot
	numShapes
)

// Mode decides which shapes a keystroke can produce.
type Mode string

const (
	ModeMixed    Mode = "mixed"
	ModeHearts   Mode = "hearts"
	ModeStars    Mode = "stars"
	ModeSparkles Mode = "sparkles"
)

// Modes lists every mode in tray-menu order.
var Modes = []Mode{ModeMixed, ModeHearts, ModeStars, ModeSparkles}

// ParseMode returns the mode for a name, and false if the name is unknown.
func ParseMode(s string) (Mode, bool) {
	for _, m := range Modes {
		if string(m) == s {
			return m, true
		}
	}
	return ModeMixed, false
}

// Burst sizes.
const (
	BurstKey   = 1
	BurstBig   = 2
	maxPartDef = 400
)

var palette = [][3]float32{
	{1.00, 0.55, 0.75}, // pink
	{0.75, 0.62, 1.00}, // lavender
	{0.55, 0.95, 0.85}, // mint
	{1.00, 0.90, 0.50}, // butter
	{0.55, 0.80, 1.00}, // sky
	{1.00, 0.70, 0.55}, // peach
}

// Particle is one live sprite.
type Particle struct {
	X, Y, VX, VY float32
	Rot, VRot    float32
	Size         float32
	Age, Life    float32
	Shape        Shape
	Color        [3]float32
}

// System owns every live particle.
type System struct {
	P    []Particle
	Max  int
	Size float32 // global size multiplier
	rng  *rand.Rand
}

// NewSystem makes a particle system. A fixed seed gives repeatable output.
func NewSystem(seed int64, size float32) *System {
	if size <= 0 {
		size = 1
	}
	return &System{Max: maxPartDef, Size: size, rng: rand.New(rand.NewSource(seed))}
}

func (s *System) pickShape(m Mode) Shape {
	switch m {
	case ModeHearts:
		return Heart
	case ModeStars:
		return Star
	case ModeSparkles:
		return Sparkle
	}
	r := s.rng.Intn(10)
	switch {
	case r < 4:
		return Heart
	case r < 7:
		return Star
	case r < 9:
		return Sparkle
	}
	return Dot
}

// Emit adds a burst at (x, y). size is BurstKey or BurstBig.
func (s *System) Emit(x, y float32, mode Mode, size int) {
	n := 3 + s.rng.Intn(3)
	spread := float32(1.0)
	speed := float32(1.0)
	if size >= BurstBig {
		n = 12 + s.rng.Intn(5)
		spread = 1.6
		speed = 1.25
	}
	for i := 0; i < n; i++ {
		if len(s.P) >= s.Max {
			return
		}
		ang := -math.Pi/2 + (s.rng.Float64()*2-1)*1.05*float64(spread)
		sp := (130 + s.rng.Float64()*190) * float64(speed) * float64(s.Size)
		p := Particle{
			X:     x + float32(s.rng.Float64()*8-4),
			Y:     y + float32(s.rng.Float64()*6-3),
			VX:    float32(math.Cos(ang) * sp),
			VY:    float32(math.Sin(ang) * sp),
			Rot:   float32(s.rng.Float64() * math.Pi * 2),
			VRot:  float32((s.rng.Float64()*2 - 1) * 5),
			Size:  (6.5 + float32(s.rng.Float64())*7) * s.Size,
			Life:  0.7 + float32(s.rng.Float64())*0.6,
			Shape: s.pickShape(mode),
			Color: palette[s.rng.Intn(len(palette))],
		}
		s.P = append(s.P, p)
	}
}

// Step advances every particle by dt seconds and drops the dead ones.
func (s *System) Step(dt float32) {
	if dt > 0.1 {
		dt = 0.1
	}
	g := 330 * s.Size
	drag := float32(math.Exp(float64(-1.8 * dt)))
	out := s.P[:0]
	for _, p := range s.P {
		p.Age += dt
		if p.Age >= p.Life {
			continue
		}
		p.VY += g * dt
		p.VX *= drag
		p.VY *= drag
		p.X += p.VX * dt
		p.Y += p.VY * dt
		p.Rot += p.VRot * dt
		out = append(out, p)
	}
	s.P = out
}

// Alive reports whether anything is left to draw.
func (s *System) Alive() bool { return len(s.P) > 0 }

// curSize and curAlpha give the animated look of a particle.
func (p *Particle) curSize() float32 {
	t := p.Age / 0.14
	scale := float32(1)
	if t < 1 {
		// ease out back: pops in a little past full size
		c1 := float32(1.70158)
		c3 := c1 + 1
		u := t - 1
		scale = 1 + c3*u*u*u + c1*u*u
	}
	if p.Shape == Sparkle {
		scale *= 0.85 + 0.15*float32(math.Sin(float64(p.Age*22)+float64(p.Rot)))
	}
	return p.Size * scale
}

func (p *Particle) curAlpha() float32 {
	rest := p.Life - p.Age
	if rest < 0.35 {
		return rest / 0.35
	}
	return 1
}

// Bounds returns the pixel rectangle that covers every particle.
func (s *System) Bounds() (x0, y0, x1, y1 int, ok bool) {
	if len(s.P) == 0 {
		return 0, 0, 0, 0, false
	}
	minX, minY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	maxX, maxY := float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	for i := range s.P {
		p := &s.P[i]
		h := p.Size*1.6*1.45 + 3 // pop-in overshoot + glow margin
		minX = min32(minX, p.X-h)
		minY = min32(minY, p.Y-h)
		maxX = max32(maxX, p.X+h)
		maxY = max32(maxY, p.Y+h)
	}
	return int(math.Floor(float64(minX))), int(math.Floor(float64(minY))),
		int(math.Ceil(float64(maxX))), int(math.Ceil(float64(maxY))), true
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
func max32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// ---- distance textures -------------------------------------------------

const (
	texN    = 96
	texSpan = 1.8 // texture covers [-texSpan, texSpan] in unit space
)

var shapeTex [numShapes][]float32

func init() {
	for s := Shape(0); s < numShapes; s++ {
		t := make([]float32, texN*texN)
		for y := 0; y < texN; y++ {
			for x := 0; x < texN; x++ {
				u := (float64(x)+0.5)/texN*2*texSpan - texSpan
				v := (float64(y)+0.5)/texN*2*texSpan - texSpan
				t[y*texN+x] = float32(sdf(s, u, v))
			}
		}
		shapeTex[s] = t
	}
}

// sdf is the signed distance to a shape of radius about 1 (negative inside).
func sdf(s Shape, u, v float64) float64 {
	switch s {
	case Heart:
		const k = 0.66
		return sdHeart(u*k, 0.56-v*k) / k
	case Star:
		return sdStar(u, v, 1.0, 5, 3.0)
	case Sparkle:
		return sdStar(u, v, 1.15, 4, 2.7)
	}
	return math.Hypot(u, v) - 0.8
}

func dot2(x, y float64) float64 { return x*x + y*y }

func sdHeart(px, py float64) float64 {
	px = math.Abs(px)
	if py+px > 1 {
		return math.Sqrt(dot2(px-0.25, py-0.75)) - math.Sqrt2/4
	}
	a := dot2(px, py-1)
	m := 0.5 * math.Max(px+py, 0)
	b := dot2(px-m, py-m)
	d := math.Sqrt(math.Min(a, b))
	if px-py < 0 {
		return -d
	}
	return d
}

func sdStar(px, py, r float64, n int, m float64) float64 {
	an := math.Pi / float64(n)
	en := math.Pi / m
	acsx, acsy := math.Cos(an), math.Sin(an)
	ecsx, ecsy := math.Cos(en), math.Sin(en)
	// atan2(x, y) folded into one wedge
	bn := math.Mod(math.Atan2(px, py), 2*an)
	if bn < 0 {
		bn += 2 * an
	}
	bn -= an
	l := math.Hypot(px, py)
	px, py = l*math.Cos(bn), l*math.Abs(math.Sin(bn))
	px -= r * acsx
	py -= r * acsy
	d := -(px*ecsx + py*ecsy)
	d = math.Max(0, math.Min(d, r*acsy/ecsy))
	px += ecsx * d
	py += ecsy * d
	res := math.Hypot(px, py)
	if px < 0 {
		return -res
	}
	return res
}

func sampleTex(t []float32, u, v float32) float32 {
	fx := (u+texSpan)/(2*texSpan)*texN - 0.5
	fy := (v+texSpan)/(2*texSpan)*texN - 0.5
	if fx < 0 || fy < 0 || fx >= texN-1 || fy >= texN-1 {
		return 2
	}
	x0, y0 := int(fx), int(fy)
	tx, ty := fx-float32(x0), fy-float32(y0)
	a := t[y0*texN+x0]
	b := t[y0*texN+x0+1]
	c := t[(y0+1)*texN+x0]
	d := t[(y0+1)*texN+x0+1]
	top := a + (b-a)*tx
	bot := c + (d-c)*tx
	return top + (bot-top)*ty
}

// Render draws every particle into buf, which holds premultiplied BGRA pixels
// (stride bytes per row, w by h pixels). The buffer's top-left pixel is at
// screen position (ox, oy). The caller clears buf first.
func (s *System) Render(buf []byte, stride, w, h, ox, oy int) {
	for i := range s.P {
		p := &s.P[i]
		r := p.curSize()
		if r <= 0.2 {
			continue
		}
		alpha := p.curAlpha()
		half := int(r*texSpan) + 1
		cx, cy := int(p.X), int(p.Y)
		x0, x1 := cx-half-ox, cx+half-ox
		y0, y1 := cy-half-oy, cy+half-oy
		if x0 < 0 {
			x0 = 0
		}
		if y0 < 0 {
			y0 = 0
		}
		if x1 > w-1 {
			x1 = w - 1
		}
		if y1 > h-1 {
			y1 = h - 1
		}
		sn, cs := math.Sincos(float64(p.Rot))
		sin, cos := float32(sn), float32(cs)
		tex := shapeTex[p.Shape]
		inv := 1 / r
		col := p.Color
		for y := y0; y <= y1; y++ {
			dy := float32(y+oy) + 0.5 - p.Y
			row := y * stride
			for x := x0; x <= x1; x++ {
				dx := float32(x+ox) + 0.5 - p.X
				u := (dx*cos + dy*sin) * inv
				v := (-dx*sin + dy*cos) * inv
				d := sampleTex(tex, u, v)
				if d > 0.75 {
					continue
				}
				core := 0.5 - d*r
				if core < 0 {
					core = 0
				} else if core > 1 {
					core = 1
				}
				glow := float32(0)
				if d > 0 {
					g := 1 - d/0.75
					glow = g * g * 0.30
				} else {
					glow = 0.30
				}
				a := core + glow*(1-core)
				a *= alpha
				if a <= 0.003 {
					continue
				}
				// brighter centre: mix toward white a little inside the shape
				mix := core * 0.25
				rr := col[0] + (1-col[0])*mix
				gg := col[1] + (1-col[1])*mix
				bb := col[2] + (1-col[2])*mix
				o := row + x*4
				ia := 1 - a
				buf[o+0] = to8(bb*a + float32(buf[o+0])/255*ia)
				buf[o+1] = to8(gg*a + float32(buf[o+1])/255*ia)
				buf[o+2] = to8(rr*a + float32(buf[o+2])/255*ia)
				buf[o+3] = to8(a + float32(buf[o+3])/255*ia)
			}
		}
	}
}

func to8(f float32) byte {
	if f <= 0 {
		return 0
	}
	if f >= 1 {
		return 255
	}
	return byte(f*255 + 0.5)
}
