package main

import "math"

// Drawing for the native in-game overlay (a control-centre bar at the bottom
// of the screen). Layout and pixels are computed here in plain Go; the
// Windows side only renders text into a grey mask and shows the result.

type OverlayItem struct {
	ID     string
	Label  string
	Icon   string // play | camera | record | gauge | chat | home | close
	On     bool   // shows a status dot (recording, FPS counter on)
	Danger bool   // close: red when armed
}

type OverlayState struct {
	Title, Subtitle, Hint string
	Items                 []OverlayItem
	Focus                 int
	Armed                 bool // "Close game" waiting for a second press
}

type ovText struct {
	X, Y   float64 // X is the anchor for Align (0 left, 1 centre, 2 right); Y is the top
	Text   string
	Size   float64
	Bold   bool
	Gray   int // mask brightness: 255 bright, lower = dimmer
	Align  int
	Button int // index of the button it sits on, or -1
}

type ovRect struct{ X, Y, W, H float64 }

func (r ovRect) has(x, y float64) bool { return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H }

type ovLayout struct {
	W, H    int // window size
	Panel   ovRect
	Buttons []ovRect
	Texts   []ovText
	U       float64
	Margin  float64
}

// layoutOverlay places everything for a screen of sh pixels height and sw width.
func layoutOverlay(st OverlayState, sw, sh int) ovLayout {
	u := float64(sh) / 100
	m := 3 * u
	pw := math.Min(float64(sw)-8*u, 136*u)
	ph := 22 * u
	L := ovLayout{U: u, Margin: m, W: int(pw + 2*m), H: int(ph + 2*m)}
	L.Panel = ovRect{m, m, pw, ph}
	p := 2.6 * u
	L.Texts = append(L.Texts,
		ovText{X: m + p, Y: m + p - 0.3*u, Text: st.Title, Size: 2.5 * u, Bold: true, Gray: 255, Button: -1},
		ovText{X: m + p, Y: m + p + 3.1*u, Text: st.Subtitle, Size: 1.6 * u, Gray: 165, Button: -1},
		ovText{X: m + pw - p, Y: m + p + 0.4*u, Text: st.Hint, Size: 1.5 * u, Gray: 140, Align: 2, Button: -1},
	)
	n := len(st.Items)
	if n == 0 {
		return L
	}
	gap := 1.4 * u
	top := m + p + 6.6*u
	bh := m + ph - p - top
	bw := (pw - 2*p - float64(n-1)*gap) / float64(n)
	for i, it := range st.Items {
		r := ovRect{m + p + float64(i)*(bw+gap), top, bw, bh}
		L.Buttons = append(L.Buttons, r)
		L.Texts = append(L.Texts, ovText{X: r.X + r.W/2, Y: r.Y + r.H*0.7 - 0.95*u, Text: it.Label, Size: 1.55 * u, Bold: i == st.Focus, Gray: 235, Align: 1, Button: i})
	}
	return L
}

// --------------------------------------------------------- distance helpers

func sdRoundBox(px, py float64, r ovRect, rad float64) float64 {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	qx := math.Abs(px-cx) - (r.W/2 - rad)
	qy := math.Abs(py-cy) - (r.H/2 - rad)
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - rad
}

func sdSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := clamp01(((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy))
	return math.Hypot(px-ax-t*dx, py-ay-t*dy)
}

func sdTriangle(px, py float64, pts [3][2]float64) float64 {
	d := math.Inf(1)
	inside := true
	for i := 0; i < 3; i++ {
		a, b := pts[i], pts[(i+1)%3]
		d = math.Min(d, sdSegment(px, py, a[0], a[1], b[0], b[1]))
		cross := (b[0]-a[0])*(py-a[1]) - (b[1]-a[1])*(px-a[0])
		if cross < 0 {
			inside = false
		}
	}
	if inside {
		return -d
	}
	return d
}

// iconCoverage returns how much of pixel (px,py) an icon of size s at (cx,cy) covers.
func iconCoverage(kind string, px, py, cx, cy, s float64) float64 {
	x, y := (px-cx)/s, (py-cy)/s // unit space, icon spans about -0.5..0.5
	w := 0.085                   // stroke width
	stroke := func(d float64) float64 { return clamp01(0.5 - (math.Abs(d)-w/2)*s) }
	fill := func(d float64) float64 { return clamp01(0.5 - d*s) }
	switch kind {
	case "play":
		return fill(sdTriangle(x, y, [3][2]float64{{-0.28, -0.38}, {0.42, 0}, {-0.28, 0.38}}) - 0.03)
	case "camera":
		body := stroke(sdRoundBox(x, y, ovRect{-0.46, -0.24, 0.92, 0.66}, 0.12))
		lens := stroke(math.Hypot(x, y-0.09) - 0.17)
		bump := stroke(sdRoundBox(x, y, ovRect{-0.17, -0.38, 0.34, 0.16}, 0.05))
		if y > -0.25 {
			bump = 0
		}
		return math.Max(body, math.Max(lens, bump))
	case "record":
		return math.Max(stroke(math.Hypot(x, y)-0.42), fill(math.Hypot(x, y)-0.2))
	case "gauge":
		d := math.Hypot(x, y-0.12) - 0.42
		arc := stroke(d)
		if y > 0.18 {
			arc = 0
		}
		needle := clamp01(0.5 - (sdSegment(x, y, 0, 0.12, 0.22, -0.14)-w/2)*s)
		hub := fill(math.Hypot(x, y-0.12) - 0.07)
		return math.Max(arc, math.Max(needle, hub))
	case "chat":
		bubble := stroke(sdRoundBox(x, y, ovRect{-0.44, -0.36, 0.88, 0.6}, 0.16))
		tail := clamp01(0.5 - (sdSegment(x, y, -0.2, 0.24, -0.3, 0.42)-w/2)*s)
		line1 := clamp01(0.5 - (sdSegment(x, y, -0.2, -0.12, 0.2, -0.12)-w/2)*s)
		line2 := clamp01(0.5 - (sdSegment(x, y, -0.2, 0.04, 0.08, 0.04)-w/2)*s)
		return math.Max(math.Max(bubble, tail), math.Max(line1, line2))
	case "home":
		c := 0.0
		for _, o := range [][2]float64{{-0.4, -0.4}, {0.06, -0.4}, {-0.4, 0.06}, {0.06, 0.06}} {
			c = math.Max(c, stroke(sdRoundBox(x, y, ovRect{o[0], o[1], 0.34, 0.34}, 0.07)))
		}
		return c
	case "close":
		a := clamp01(0.5 - (sdSegment(x, y, -0.3, -0.3, 0.3, 0.3)-w*0.6)*s)
		b := clamp01(0.5 - (sdSegment(x, y, -0.3, 0.3, 0.3, -0.3)-w*0.6)*s)
		return math.Max(a, b)
	}
	return 0
}

// composeOverlay draws the panel, buttons and icons, then lays the text mask
// (BGRA, text drawn white on black) on top, in place, as premultiplied BGRA.
func composeOverlay(px []byte, L ovLayout, st OverlayState) {
	u := L.U
	focus := ovRect{-1, -1, 0, 0}
	if st.Focus >= 0 && st.Focus < len(L.Buttons) {
		focus = L.Buttons[st.Focus]
	}
	for y := 0; y < L.H; y++ {
		for x := 0; x < L.W; x++ {
			i := (y*L.W + x) * 4
			fx, fy := float64(x)+0.5, float64(y)+0.5
			mask := (float64(px[i]) + float64(px[i+1]) + float64(px[i+2])) / 765
			var R, G, B, A float64
			over := func(cr, cg, cb, a float64) {
				R, G, B, A = cr*a+R*(1-a), cg*a+G*(1-a), cb*a+B*(1-a), a+A*(1-a)
			}
			d := sdRoundBox(fx, fy, L.Panel, 2.4*u)
			if d > 0 { // soft shadow outside the panel
				t := clamp01(1 - d/(L.Margin*0.95))
				over(0, 0, 0, 0.42*t*t)
			}
			cov := clamp01(0.5 - d)
			over(17, 19, 28, 0.9*cov)
			over(255, 255, 255, 0.14*(cov-clamp01(0.5-(d+1.2))))
			onDark := true
			for bi, r := range L.Buttons {
				bd := sdRoundBox(fx, fy, r, 1.6*u)
				if bd > 1 {
					continue
				}
				bc := clamp01(0.5 - bd)
				it := st.Items[bi]
				switch {
				case bi == st.Focus && it.Danger && st.Armed:
					over(239, 68, 68, bc)
				case bi == st.Focus:
					over(255, 255, 255, bc)
					if bd < 0 {
						onDark = false
					}
				default:
					over(255, 255, 255, 0.075*bc)
				}
				ic := 255.0
				if bi == st.Focus && !(it.Danger && st.Armed) {
					ic = 18
				}
				icov := iconCoverage(it.Icon, fx, fy, r.X+r.W/2, r.Y+r.H*0.38, 3.3*u) * bc
				over(ic, ic, ic, icov)
				if it.On { // status dot in the corner
					dr, dg, db := 52.0, 211.0, 153.0
					if it.Icon == "record" {
						dr, dg, db = 255, 69, 88
					}
					over(dr, dg, db, clamp01(0.5-(math.Hypot(fx-(r.X+r.W-1.5*u), fy-(r.Y+1.5*u))-0.55*u)))
				}
			}
			if mask > 0 {
				tc := 255.0
				if !onDark && focus.has(fx, fy) {
					tc = 18
				}
				over(tc, tc, tc, mask)
			}
			px[i], px[i+1], px[i+2], px[i+3] = byte(B), byte(G), byte(R), byte(A*255)
		}
	}
}
