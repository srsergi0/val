package main

import "math"

// The signs of comics: what she feels and her face does not say. They come out with a jump when the face changes.
func (s *sumi) drawSign(see func(vec) (point, float64)) {
	kind := sumiFaces[s.face].sign
	age := s.t - s.since
	if kind == "" || age < .12 {
		return
	}
	pop := 1 + math.Exp(-7*(age-.12))*(-math.Cos(16*(age-.12))) // from nothing, a little too big, and still
	beat := float64(s.steps/actHold) * actHold * avatarStep     // they move with the drawings of the body
	near := func(x, y float64) func(dx, dy float64) point {
		at, size := see(s.onHead(vec{x, y, .1}))
		at[0], at[1] = max(50, min(float64(s.w)-50, at[0])), max(66, at[1]) // the whole sign has to fit
		return func(dx, dy float64) point { return point{at[0] + dx*size*pop, at[1] - dy*size*pop} }
	}
	both := func(colour [3]byte, wide float64, points ...point) {
		s.fill(points, colour)
		s.stroke(points, true, wide, 0, sumiInk)
	}
	line := func(wide float64, colour [3]byte, points ...point) { s.stroke(points, false, wide, .1, colour) }
	white, yellow, blue := sumiCloth, ink(0xffe14a), ink(0x9ad4ff)
	star := func(x, y, r, turn float64, colour [3]byte) {
		at := near(x, y)
		var points []point
		for i := range 10 {
			k := r
			if i%2 == 1 {
				k = .48 * r
			}
			sin, cos := math.Sincos(turn + math.Pi/2 + math.Pi*float64(i)/5)
			points = append(points, at(k*cos, k*sin), at(k*cos, k*sin))
		}
		both(colour, 5.5, points...)
	}
	heart := func(x, y, r float64) {
		at := near(x, y)
		both(sumiRed, 5.5, at(0, -r), at(0, -r), at(-r, .1*r), at(-.75*r, .8*r), at(-.2*r, .75*r), at(0, .4*r), at(0, .4*r), at(.2*r, .75*r), at(.75*r, .8*r), at(r, .1*r))
	}
	drop := func(x, y, r float64) {
		at := near(x, y)
		both(blue, 5, at(0, 1.5*r), at(0, 1.5*r), at(-.8*r, 0), at(-.6*r, -.8*r), at(.0, -r), at(.6*r, -.8*r), at(.8*r, 0))
	}
	sway := .06 * math.Sin(3*beat)
	switch kind {
	case "rays":
		at := near(-.70, 5.72)
		for _, a := range []float64{2.0, 2.5, 3.0} {
			sin, cos := math.Sincos(a + sway)
			line(8, white, at(.06*cos, .06*sin), at(.20*cos, .20*sin))
		}
	case "dots":
		at := near(-.70, 5.95)
		for i := range 3 {
			up := .03 * max(0, math.Sin(4*beat-float64(i)))
			q := at(-.12+.12*float64(i), up)
			s.limb([]point{q}, func(int) float64 { return 10 * pop })
			s.paint(s.frame, sumiInk)
			s.limb([]point{q}, func(int) float64 { return 5.5 * pop })
			s.paint(s.frame, white)
		}
	case "bang":
		at := near(-.68, 5.82)
		both(yellow, 5.5, at(-.12, .28), at(-.12, .28), at(.03, .27), at(.03, .27), at(.05, .02), at(.05, .02), at(-.03, .03), at(-.03, .03))
		both(yellow, 5.5, at(-.03, -.09), at(.02, -.045), at(.07, -.09), at(.02, -.135))
	case "ask":
		at := near(-.70, 5.90)
		for _, pen := range []struct {
			wide   float64
			colour [3]byte
		}{{18, sumiInk}, {8, white}} {
			line(pen.wide, pen.colour, at(-.11, .10), at(-.09, .20), at(.01, .22), at(.07, .13), at(0, .04), at(-.01, -.05))
			line(pen.wide, pen.colour, at(-.005, -.155), at(0, -.16))
		}
	case "star":
		star(-.70, 5.90, .13, sway*3, yellow)
	case "stars":
		star(-.70, 5.98, .15, sway*3, yellow)
		star(-.78, 5.56, .085, -sway*4, white)
		star(.80, 5.86, .11, -sway*3, white)
	case "hearts":
		heart(-.70, 5.90+.3*sway, .13)
		heart(-.79, 5.58-.3*sway, .08)
	case "tear":
		drop(-.735, 5.55-.10*math.Mod(beat, 1.2), .075)
	case "sweat":
		drop(-.72, 5.78-.03*math.Sin(3*beat), .085)
	case "steam":
		at := near(-.70, 5.98)
		for _, x := range []float64{-.09, .07} {
			line(7, white, at(x, 0), at(x+.05, .07), at(x-.02, .14), at(x+.03, .21+.02*math.Sin(5*beat)))
		}
	case "anger":
		at := near(-.68, 5.88)
		for i := range 4 {
			sin, cos := math.Sincos(math.Pi/2*float64(i) + .2 + sway)
			turn := func(x, y float64) point { return at(x*cos-y*sin, x*sin+y*cos) }
			line(18, white, turn(.045, .15), turn(.05, .05), turn(.15, .045))
			line(9, sumiInk, turn(.045, .15), turn(.05, .05), turn(.15, .045))
		}
	case "zzz":
		for i := range 3 {
			k := math.Mod(beat*.45+float64(i)/3, 1)
			at, r := near(-.58-.20*k, 5.72+.62*k), .04+.05*k
			for _, pen := range []struct {
				wide   float64
				colour [3]byte
			}{{13, sumiInk}, {5, white}} {
				line(pen.wide, pen.colour, at(-r, r), at(r, r), at(r, r), at(-r, -r), at(-r, -r), at(r, -r))
			}
		}
	}
}
