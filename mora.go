package main

import (
	"math"
	"slices"
)

// Mora draws for a living, and it shows: a round head with a bun, round red glasses and a warm light that gets in from one side
// in soft steps. She wears the sweater of Nela, in one colour and its shadow. She acts and speaks as Vera does (vera.go); what is here is her drawing.

var (
	moraSkin   = rgb(0xffb3a7)
	moraLit    = rgb(0xffd193)
	moraShade  = rgb(0xee8791)
	moraCheek  = rgb(0xf0609f)
	moraHair   = rgb(0xa53c93)
	moraDeep   = rgb(0x852d80)
	moraPlum   = rgb(0xc352a3)
	moraTan    = rgb(0xdb8f94) // the hair in the light
	moraTie    = rgb(0xffdc7c)
	moraRim    = rgb(0xe8344f)
	moraRimLit = rgb(0xf4704f)
	moraWool   = rgb(0xbfe3e1)
	moraDusk   = rgb(0x8fc2cd) // its shadow
	moraFold   = rgb(0x74abbb)
	moraTeal   = ink(0x27b3a4)

	moraPalm = handInk{line: moraShade.bytes(), skin: moraSkin.bytes(), crease: moraSkin.bytes(), nail: moraCheek.bytes()}
	moraArm  = dressed{cloth: moraWool, shade: moraDusk, fold: moraFold, hand: moraPalm, thick: [2]float64{.132, .106}, puff: .038}
	moraFar  = dressed{cloth: moraDusk, fold: moraFold, hand: moraPalm, thick: [2]float64{.132, .106}, puff: .038}
)

type mora struct{ vera }

func newMora() (*mora, error) {
	v, err := newVera()
	if err != nil {
		return nil, err
	}
	v.flat, v.lashes = newFlatIn(roomMora), false
	v.place = v.flat.room
	return &mora{*v}, nil
}

const (
	moraChin  = 4.79
	moraWidth = 5.20 // where the head is widest
	moraCrown = 5.60
	moraEyes  = 5.115
	moraMouth = 4.925
	moraApart = .158
	moraLens  = .122
)

// moraHead is a round head, a little squarer at the jaw. more is how far from the skin.
func moraHead(angle, y, more float64) vec {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	round, tall, middle := 2.1, moraCrown-moraWidth+more, 0.0
	if y < moraWidth {
		round, tall = 2.35, moraWidth-moraChin+more
		middle = .07 * smooth((moraWidth-y)/tall)
	}
	k := math.Pow(max(0, 1-math.Pow(math.Abs(y-moraWidth)/tall, round)), 1/round)
	deep := .345
	if cos < 0 {
		deep = .38
	}
	return vec{(.362 + more) * k * sin, y, middle + ((deep+more)*k-middle*k)*cos}
}

func moraOn(x, y float64) vec {
	return moraHead(math.Asin(max(-1, min(1, x/max(1e-6, moraHead(90, y, 0)[0]))))*180/math.Pi, y, 0)
}

// The lower border of the hair, from one ear to the other: degrees and height. The fringe has two cuts.
var moraHem = [][2]float64{{-106, 5.18}, {-92, 5.17}, {-85, 5.14}, {-79, 5.035}, {-74, 5.15}, {-69, 5.285}, {-60, 5.315}, {-45, 5.325}, {-34, 5.320}, {-29, 5.395}, {-22, 5.318}, {-10, 5.325}, {2, 5.330}, {12, 5.325},
	{17, 5.385}, {25, 5.320}, {36, 5.325}, {48, 5.320}, {60, 5.310}, {69, 5.285}, {74, 5.15}, {79, 5.035}, {85, 5.14}, {92, 5.17}, {106, 5.18}}

// moraFringe is the hair before the face, from some degrees to the ear on the right.
func moraFringe(from float64) *sheet {
	var at [][2]float64
	for i, h := range moraHem {
		if h[0] > from {
			if i > 0 && len(at) == 0 {
				last := moraHem[i-1]
				at = append(at, [2]float64{from, last[1] + (h[1]-last[1])*(from-last[0])/(h[0]-last[0])})
			}
			at = append(at, h)
		}
	}
	slices.Reverse(at)
	return newSheet(16, len(at), func(row, col int) vec {
		top := moraCrown + .035
		y := at[col][1] + (top-at[col][1])*math.Sin(math.Pi/2*float64(row)/15)
		return moraHead(at[col][0], y, .035)
	})
}

const moraSteps = 5 // of the light, from the first one to the brightest

// moraGlow is what the light reaches: each piece starts nearer to the side than the one before.
func moraGlow(from, each, lean float64, at func(angle, t float64) vec) (lit [moraSteps]*sheet) {
	for i := range lit {
		lit[i] = newSheet(20, 9, func(row, col int) vec {
			t := float64(row) / 19
			first := from + each*float64(i) + lean*t
			return at(104-(104-first)*float64(col)/8, t)
		})
	}
	return lit
}

// moraTrunk is the sweater of Nela, for a body that is smaller beside its head.
var moraTrunk = func() (rows [][5]float64) {
	for _, r := range nelaRings {
		rows = append(rows, [5]float64{4.725 + .85*(r[0]-nelaRings[0][0]), .80 * r[1], .80 * r[2], -.01})
	}
	return rows
}()

func moraTorso(angle, y, more float64) vec {
	r := rings(moraTrunk, y)
	sin, cos := math.Sincos(angle * math.Pi / 180)
	return vec{(r[1] + more) * sin, y, r[3] + (r[2]+more)*cos}
}

var (
	moraFace = newSheet(30, 41, func(row, col int) vec {
		return moraHead(104-208*float64(col)/40, moraChin+(5.52-moraChin)*(1-math.Cos(math.Pi/2*float64(row)/29)), 0)
	})
	moraFaceLit = moraGlow(8, 13, 26, func(angle, t float64) vec {
		return moraHead(angle, moraChin+.004+(5.45-moraChin)*(1-math.Cos(math.Pi/2*t)), 0)
	})
	moraFront = moraFringe(-106)
	moraShine = func() (lit [moraSteps]*sheet) {
		for i := range lit {
			lit[i] = moraFringe(30 + 11*float64(i))
		}
		return lit
	}()
	moraBack = newSheet(18, 25, func(row, col int) vec { // only what is behind the ears
		return moraHead(282-204*float64(col)/24, 4.955+(moraCrown-4.955)*math.Sin(math.Pi/2*float64(row)/17), .045)
	})
	moraSweater = newSheet(40, 33, func(row, col int) vec { return moraTorso(360*float64(col)/32, 4.725-2.1*float64(row)/39, 0) })
	moraSide    = newSheet(40, 13, func(row, col int) vec { // the side without light, with a fold at the waist
		y := 4.725 - 2.1*float64(row)/39
		last := -30 + 10*math.Sin(5.5*y+.6) + 7*math.Exp(-math.Pow((y-3.72)/.18, 2))
		return moraTorso(-104+(last+104)*float64(col)/12, y, .003)
	})
	moraUnder = newSheet(6, 25, func(row, col int) vec { // what the head leaves on the neck of the sweater
		angle := -100 + 200*float64(col)/24
		return moraTorso(angle, 4.725-(.045+.030*math.Cos((angle+35)*math.Pi/180))*float64(row)/5, .004)
	})
	moraRoll = newSheet(6, 25, func(row, col int) vec { // and what the neck leaves on the shoulders
		t := float64(col)/24*2 - 1
		return moraTorso(-14+84*t, 4.612-.062*(1-t*t)*float64(row)/5, .004)
	})
	moraNeckLit = moraGlow(20, 11, 0, func(angle, t float64) vec {
		sin, cos := math.Sincos(angle * math.Pi / 180)
		return vec{.123 * sin, 4.60 + .18*t, -.04 + .123*cos}
	})
)

func (m *mora) draw() {
	view := m.view(m.t)
	m.flat.begin(m.project(view), veraZoom, moraSkin, view)
	body := m.body
	head := func(p vec) vec { return m.onBody(m.onHead(p), 0) }

	m.bun(head)
	m.solid(moraBack, head, moraDeep, false)
	m.solid(moraBack, head, moraDeep, true)

	neck := func(p vec) vec { return body(p).to(head(p), smooth((p[1]-4.68)/.27)) }
	m.solid(veraNeck, neck, moraSkin, false)
	m.lit(moraNeckLit, neck, moraSkin, moraLit)
	m.solid(veraNeckShade, neck, moraShade, false)
	m.clothes(body)
	m.holding(m.flat, moraFar, body(vec{-.39, 4.33, 0}), view)

	m.ears(head)
	m.solid(moraFace, head, moraSkin, false)
	m.lit(moraFaceLit, head, moraSkin, moraLit)
	m.drawFace(head)
	m.solid(moraFront, head, moraHair, false)
	m.lit(moraShine, head, moraHair, moraTan)
	m.onto = head
	for _, a := range [][3]float64{{-62, 5.36, 30}, {-40, 5.40, 26}, {-8, 5.37, 20}, {6, 5.42, 14}, {40, 5.37, -4}} { // hair pulled to the bun
		at := func(t float64) vec { return moraHead(a[0]+a[2]*t*t, a[1]+(5.60-a[1])*t, .037) }
		m.line(.0075, 1, moraPlum.bytes(), at(0), at(.3), at(.6), at(.85))
	}
	m.glasses(head)

	if o := m.other; o != nil {
		o.arm(m.flat, moraFar, func(p vec) vec { return m.body(mirrored(p)) }, moraReach(o), 0, true)
	}
	m.arm(m.flat, moraArm, m.body, moraReach(&m.actor), 0, true)
}

func moraReach(n *actor) []vec {
	from, elbow, wrist := n.joints(&n.held)
	return []vec{from.add(vec{-.04, -.07, 0}), elbow, wrist}
}

// lit paints the steps of the light, from a colour to another.
func (m *mora) lit(steps [moraSteps]*sheet, at func(vec) vec, from, to tint) {
	for i, s := range steps {
		m.solid(s, at, from.mix(to, float64(i+1)/moraSteps), false)
	}
}

// bun swings late on the hair that holds it.
func (m *mora) bun(head func(vec) vec) {
	at := func(i int) float64 { return m.held[i].now }
	base := vec{.175, 5.575, -.12}
	loose := func(p vec) vec {
		return head(spun(p, base, 1.2*(at(actLoose)-at(actPitch)), 0, 1.6*(at(actLoose+2)-at(actRoll))))
	}
	middle := vec{.250, 5.722, -.13}
	m.ball(head(base.add(vec{0, -.02, 0})), .10, moraDeep) // no wall is seen when it swings away
	m.ball(loose(middle), .148, moraHair)
	m.ball(loose(middle.add(vec{.016, .010, 0})), .126, moraPlum)
	m.ball(loose(middle.add(vec{.046, .026, 0})), .088, moraPlum.mix(moraTan, .5))
	m.ball(loose(middle.add(vec{.068, .038, 0})), .054, moraTan)
	m.onto = loose
	m.line(.007, 1, moraDeep.bytes(), middle.add(vec{-.09, -.07, .1}), middle.add(vec{-.095, .02, .1}), middle.add(vec{-.04, .09, .1}), middle.add(vec{.03, .105, .1}))
	m.line(.007, 1, moraDeep.bytes(), middle.add(vec{-.045, -.09, .1}), middle.add(vec{-.05, -.01, .1}), middle.add(vec{0, .05, .1}))
	m.line(.034, 0, moraTie.bytes(), vec{.095, 5.640, -.06}, vec{.185, 5.625, -.02}, vec{.268, 5.560, -.06})
}

func (m *mora) ears(head func(vec) vec) {
	m.onto = head
	for side := -1.0; side <= 1; side += 2 {
		c, in := moraSkin, moraShade
		if side > 0 {
			c, in = moraLit.mix(moraSkin, .3), rgb(0xf59a72)
		}
		at := func(x, y float64) vec { return vec{side * (.350 + x), 5.075 + y, 0} }
		m.curve(c.bytes(), at(-.03, .07), at(.03, .080), at(.072, .050), at(.072, 0), at(.035, -.055), at(-.03, -.07))
		m.line(.010, .5, in.bytes(), at(.016, .040), at(.046, .030), at(.043, -.002), at(.020, -.016))
		m.fill(moraTeal, at(.026, -.052), at(.050, -.082), at(.026, -.112), at(.002, -.082))
	}
}

func (m *mora) drawFace(head func(vec) vec) {
	for side := -1.0; side <= 1; side += 2 {
		skin := moraSkin
		if side > 0 {
			skin = skin.mix(moraLit, .45)
		}
		m.onto = head
		var lens, cheek []vec
		r := .064 + .012*m.heldRed
		for k := range 32 {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / 32)
			lens = append(lens, moraRing(side, moraLens*cos, moraLens*sin))
			cheek = append(cheek, moraOn(side*.226+r*cos, 4.975+r*sin))
		}
		m.fill(skin.mix(moraCheek, .82).bytes(), cheek...)
		m.fill(skin.mix(rgb(0xffffff), .38).bytes(), lens...)

		// What Vera paints on her face goes to its place on this one. The brows are over the rims.
		m.onto = func(p vec) vec {
			up := p[1] - veraEyes
			return head(moraOn(side*moraApart+1.08*(p[0]-side*veraApart), moraEyes+1.08*up+.036*smooth((up-.045)/.03)))
		}
		m.eye(veraFaces[m.face], side)
	}
	m.onto = head
	m.line(.013, .5, moraShade.bytes(), moraOn(-.012, 5.045), moraOn(-.034, 5.012), moraOn(-.026, 4.997), moraOn(-.002, 4.996))
	m.onto = func(p vec) vec { return head(moraOn(1.2*p[0], moraMouth+1.2*(p[1]-veraMouth))) }
	m.drawLips()
}

// moraRing is a place of the plane of one lens, from its centre.
func moraRing(side, x, y float64) vec {
	x += side * moraApart
	return vec{x, moraEyes + y, .385 - .75*x*x}
}

func (m *mora) glasses(head func(vec) vec) {
	m.onto = head
	for side := -1.0; side <= 1; side += 2 {
		c := moraRim
		if side > 0 {
			c = moraRimLit
		}
		if m.onHead(vec{side * .36, 5.2, 0})[2] > -.05 { // the other one is behind the face
			m.line(.022, 0, c.bytes(), moraRing(side, side*moraLens, .02), vec{side * .372, moraEyes + .04, .06})
		}
		m.ring(func(x, y float64) vec { return moraRing(side, x, y) }, moraLens+.0125, moraLens-.0125, c.bytes())
		m.line(.010, .8, ink(0xffffff), moraRing(side, -.088, .030), moraRing(side, -.072, .058), moraRing(side, -.046, .080))
	}
	m.line(.024, 0, moraRim.bytes(), vec{-.040, moraEyes + .018, .386}, vec{0, moraEyes + .034, .392}, vec{.040, moraEyes + .018, .386})
}

// ring is what is between two circles.
func (m *mora) ring(at func(x, y float64) vec, outer, inner float64, c [3]byte) {
	const n = 40
	for _, r := range [2]float64{outer, inner} {
		var line []vec
		for i := range n {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / n)
			line = append(line, at(r*cos, r*sin))
		}
		if r == inner { // the other way around, it takes away
			slices.Reverse(line)
		}
		flat, _ := m.flatten(line)
		m.shape(flat)
	}
	m.paint(m.frame, c)
}

func (m *mora) clothes(body func(vec) vec) {
	m.solid(moraSweater, body, moraWool, false)
	m.solid(moraSide, body, moraDusk, false)
	m.solid(moraRoll, body, moraDusk, false)
	m.solid(moraUnder, body, moraDusk, false)
}
