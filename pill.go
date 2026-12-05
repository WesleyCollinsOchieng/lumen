package main

import "math"

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// composePill turns a grey text mask (BGRA, text drawn white on black) into the
// finished FPS pill: a translucent capsule with a hairline rim, a status dot
// (green, amber or red by frame rate) and the text. The result is BGRA with
// premultiplied alpha, ready for a layered window.
// bx0..bx1 is the horizontal extent of an optional badge capsule (0, 0 = none).
func composePill(px []byte, W, H, pad, dot int, text string, bx0, bx1 int) {
	fps := 0
	for _, c := range text {
		if c >= '0' && c <= '9' {
			fps = fps*10 + int(c-'0')
		}
	}
	dr, dg, db := 52.0, 211.0, 153.0 // green: smooth
	if fps < 30 {
		dr, dg, db = 248, 113, 113 // red
	} else if fps < 55 {
		dr, dg, db = 251, 191, 36 // amber
	}
	r := float64(H)/2 - 0.75
	cy := float64(H) / 2
	dcx, dR := float64(pad)+float64(dot)/2, float64(dot)/2
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			i := (y*W + x) * 4
			fx, fy := float64(x)+0.5, float64(y)+0.5
			mask := (float64(px[i]) + float64(px[i+1]) + float64(px[i+2])) / 765
			// distance to the capsule outline (negative inside)
			cx := math.Max(r+0.75, math.Min(fx, float64(W)-r-0.75))
			d := math.Hypot(fx-cx, fy-cy) - r
			cov := clamp01(0.5 - d)
			var R, G, B, A float64
			over := func(cr, cg, cb, a float64) {
				R, G, B, A = cr*a+R*(1-a), cg*a+G*(1-a), cb*a+B*(1-a), a+A*(1-a)
			}
			over(14, 16, 24, 0.64*cov)
			over(255, 255, 255, 0.2*(cov-clamp01(0.5-(d+1.1)))) // hairline rim
			over(dr, dg, db, clamp01(0.5-(math.Hypot(fx-dcx, fy-cy)-dR)))
			if bx1 > bx0 { // frame generation badge: a violet capsule
				br := float64(H) * 0.31
				bcx := math.Max(float64(bx0)+br, math.Min(fx, float64(bx1)-br))
				bd := math.Hypot(fx-bcx, fy-cy) - br
				over(124, 92, 255, 0.92*clamp01(0.5-bd))
			}
			over(255, 255, 255, mask*cov)
			px[i], px[i+1], px[i+2], px[i+3] = byte(B), byte(G), byte(R), byte(A*255)
		}
	}
}
