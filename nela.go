package main

import (
	"math"
	"slices"
)

// Nela is a flat drawing made of solids (painter.go): a ball for the skull, a jaw under it, two round ears that are as
// expressive as the face, and hair of a single piece. She has no outlines and no lights: only what covers what.
// The acting is the one of actor.go. Her face looks to one side, so that one ear is always in front and the other behind.

const nelaZoom = 470 // pixels of one unit seen from one unit away

var (
	nelaNavy   = rgb(0x262834)
	nelaBehind = rgb(0x191b25) // the hair behind the neck
	nelaFold   = rgb(0x454b63) // what tells an arm from the body
	nelaSkin   = rgb(0xfed6ca)
	nelaShade  = rgb(0xfec6b5) // the neck, and the ear behind
	nelaBlush  = rgb(0xff9d8f)
	nelaInk    = ink(0x14151c)
	nelaTongue = ink(0xf27a6d)
	nelaTeeth  = ink(0xfffaf5)
	nelaWall   = rgb(0xf1f2f4)
	nelaHand   = handInk{line: ink(0xf0a493), skin: ink(0xfed6ca), crease: ink(0xfec6b5), nail: ink(0xf27a6d)}
)

var nelaSleeve = dressed{cloth: nelaNavy, fold: nelaFold, hand: nelaHand, thick: [2]float64{.156, .124}, puff: .040}

// nelaFace is what a face changes. Lengths are parts of the size of an eye.
type nelaFace struct {
	eyes         string // "" are two dots
	size, lid    float64
	slant        float64 // of the lids: more than 0 is angry
	look         point
	brow, angry  float64 // no brows at 0; how much their inner ends go down
	mouth        sumiMouth
	ears, blush  float64 // how much the ears go up or down, and how red she is
	side         float64 // where the face looks: -1 is the left of the picture
	pitch, tilts float64 // of the head, besides what the acting does
}

var nelaFaces = map[string]nelaFace{
	"neutral":     {size: 1, mouth: sumiMouth{.072, 0, .012, .25}, side: -1},
	"alegre":      {eyes: "happy", size: 1.1, mouth: sumiMouth{.105, .115, .02, 0}, ears: .5, blush: .5, side: -1},
	"pensando":    {size: .95, look: point{.5, .7}, brow: .5, mouth: sumiMouth{.045, 0, -.004, -.5}, ears: .1, side: 1},
	"sorprendido": {size: 1.3, brow: 1.1, mouth: sumiMouth{.036, .075, 0, 0}, ears: 1, side: -1},
	"atento":      {size: 1.12, mouth: sumiMouth{.075, 0, .024, 0}, ears: .7, side: -1, tilts: .05},
	"guino":       {eyes: "wink", size: 1.08, mouth: sumiMouth{.09, .055, .025, .35}, ears: .4, blush: .4, side: -1},
	"aburrido":    {size: 1, lid: .5, look: point{-.5, -.1}, mouth: sumiMouth{.07, 0, -.006, .1}, ears: -.6, side: -1},
	"emocionado":  {size: 1.32, brow: .9, mouth: sumiMouth{.12, .14, .02, 0}, ears: 1, blush: .7, side: -1},
	"confundido":  {size: 1, look: point{.2, .2}, brow: .7, angry: -.3, mouth: sumiMouth{.06, 0, -.008, .7}, ears: -.2, side: 1, tilts: -.08},
	"picara":      {size: 1.05, lid: .38, slant: .25, look: point{.3, 0}, brow: .35, angry: .3, mouth: sumiMouth{.1, 0, .03, .45}, ears: .3, blush: .3, side: -1},
	"triste":      {size: 1, lid: .2, slant: -.5, look: point{0, -.4}, brow: .35, angry: -.8, mouth: sumiMouth{.06, 0, -.026, 0}, ears: -1, side: -1},
	"preocupada":  {size: 1, brow: .5, angry: -.7, mouth: sumiMouth{.065, 0, -.018, .25}, ears: -.5, side: -1},
	"asustada":    {size: .72, brow: 1.1, angry: -.7, mouth: sumiMouth{.085, .05, -.03, 0}, ears: -.8, side: 1},
	"avergonzada": {size: .92, lid: .25, look: point{-.6, -.5}, brow: .4, angry: -.5, mouth: sumiMouth{.045, 0, -.008, .4}, ears: -.4, blush: 1, side: 1},
	"enamorada":   {eyes: "heart", size: 1.15, mouth: sumiMouth{.08, .045, .025, 0}, ears: .6, blush: .9, side: -1},
	"orgullosa":   {eyes: "shut", size: 1.05, brow: .8, mouth: sumiMouth{.09, 0, .03, .15}, ears: .3, side: -1, pitch: -.08},
	"dormida":     {eyes: "shut", size: 1, mouth: sumiMouth{.028, .03, 0, 0}, ears: -.7, side: -1},
	"enojada":     {size: 1.05, lid: .3, slant: .42, brow: .45, angry: .8, mouth: sumiMouth{.07, 0, -.022, 0}, ears: -.3, blush: .35, side: -1},
}

type nela struct {
	actor
	canvas
	lips                      sumiMouth
	turn, ears, blush         spring
	heldTurn, heldEar, heldRd float64
}

// newNela draws her in a style, with a new pose every some steps.
func newNela(style canvas, beat int) (*nela, error) {
	n := &nela{actor: newActor(nearPoses(), nearLens), canvas: style}
	n.beat, n.build, n.palmLong = beat, &handSlim, .285
	n.upper, n.forearm = .80, .72 // her head is large: with longer arms her hands would leave the picture
	n.lips = nelaFaces["neutral"].mouth
	n.turn.now, n.heldTurn = -1, -1
	if f, ok := style.(*flat); ok {
		n.place = f.room
	}
	return n, nil
}

func (n *nela) advance(face, body string, talking bool, voice mouthSound) error {
	if err := n.actor.advance(face, body, talking, voice); err != nil {
		return err
	}
	f := nelaFaces[n.face]
	n.turn.follow(f.side, 1.0, .8)
	n.ears.follow(f.ears+.35*(voice.level-.4)*n.speaks, 2.6, .35) // they bounce
	n.blush.follow(f.blush, .8, 1)
	if n.steps%n.beat == 0 {
		n.heldTurn, n.heldEar, n.heldRd = n.turn.now, n.ears.now, n.blush.now
	}
	goal := f.mouth
	if n.mouth != "" {
		goal = sumiSounds[n.mouth]
		goal.open *= .85 + .45*voice.level
		goal.lift, goal.skew = .5*f.mouth.lift, .4*f.mouth.skew
	}
	approach(&n.lips.wide, goal.wide, 38)
	approach(&n.lips.open, goal.open, 45)
	approach(&n.lips.lift, goal.lift, 25)
	approach(&n.lips.skew, goal.skew, 25)
	return nil
}

// The head: a ball around nelaSkull, and from there to the chin a jaw that gets narrow and goes forward.
var nelaSkull = vec{0, 5.37, 0}

const nelaChin = 4.665

func nelaHead(angle, y float64) vec {
	wide, front, back, middle := .53, .53, .58, 0.0
	if y > nelaSkull[1] {
		k := math.Sqrt(max(0, 1-math.Pow((y-nelaSkull[1])/.49, 2)))
		wide, front, back = wide*k, front*k, back*k
	} else {
		t := min(1, (nelaSkull[1]-y)/(nelaSkull[1]-nelaChin))
		k := math.Pow(1-math.Pow(t, 2.5), .62)
		middle = .27 * t * t
		wide, front, back = wide*k, (front-.27*t*t)*math.Pow(1-math.Pow(t, 4), .5), (back+middle)*(1-math.Pow(t, 1.6))
	}
	sin, cos := math.Sincos(angle * math.Pi / 180)
	deep := front
	if cos < 0 {
		deep = back
	}
	return vec{wide * sin, y, middle + deep*cos}
}

// nelaOn is a place on the front of the face.
func nelaOn(x, y float64) vec {
	return nelaHead(math.Asin(max(-1, min(1, x/nelaHead(90, y)[0])))*180/math.Pi, y)
}

// nelaHair is the hair: around the head at the top, and below it opens in a straight line, as a bell does.
func nelaHair(angle, y float64) vec {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	wide, deep := .605, .65
	if t := (y - nelaSkull[1]) / .57; t > 0 {
		k := math.Sqrt(max(0, 1-t*t))
		wide, deep = wide*k, deep*k
	} else {
		wide, deep = wide-.15*t, deep-.24*t
	}
	return vec{wide * sin, y, deep * cos}
}

var (
	// The face is what the hair leaves free: from a parting on one side, the fringe goes down to each ear.
	nelaFront = newSheet(37, 41, func(row, col int) vec {
		const parting, top, ear = -32.0, 5.70, 5.30
		if row <= 16 {
			y := nelaChin + (ear-nelaChin)*(1-math.Cos(math.Pi/2*float64(row)/16))
			return nelaHead(100-200*float64(col)/40, y)
		}
		// Each row of the forehead takes the same piece of the fringe.
		u := float64(row-16) / 20
		s := math.Pow(u, 2.4)
		y, left, right := ear+(top-ear)*s, parting+(-100-parting)*math.Pow(1-s, .8), parting+(100-parting)*(1-u)
		return nelaHead(right+(left-right)*float64(col)/40, y)
	})
	nelaNose = newSheet(7, 9, func(row, col int) vec {
		sin, cos := math.Sincos(math.Pi * float64(row) / 6)
		s, c := math.Sincos(2 * math.Pi * float64(col) / 8)
		return vec{.055 * sin * s, 5.09 + .06*cos, .50 + .085*sin*c}
	})
	nelaBob = func() *sheet {
		// Its ends are cut straight, but for a small wedge on each side.
		angles := []float64{0, 8, 16, 24, 30, 36, 39, 48, 54, 60, 66, 73, 80, 90, 105, 120, 135, 150, 165, 180}
		for i := len(angles) - 2; i >= 0; i-- {
			angles = append(angles, 360-angles[i])
		}
		return newSheet(26, len(angles), func(row, col int) vec {
			angle := angles[col]
			side := min(angle, 360-angle)
			hem := 4.70 + .02*side/180
			if side == 36 {
				hem += .075
			}
			const crown = 5.94
			t := float64(row) / 25
			y := crown - (crown-hem)*(1-math.Cos(math.Pi/2*t))
			if t > .5 { // evenly from the middle
				half := crown - (crown-hem)*(1-math.Cos(math.Pi/4))
				y = half + (hem-half)*(2*t-1)
			}
			open := 47*smooth((5.38-y)/.3) - 20*smooth((5.2-y)/.5) // where it stops in front
			side = open + (180-open)*side/180
			if angle > 180 {
				side = -side
			}
			return nelaHair(side, y)
		})
	}()
	// Most of the hair is behind the face, but on each side a lock falls over the jaw, from under the ear to the neck.
	nelaLocks = func() (locks [2]*sheet) {
		for i := range locks {
			locks[i] = newSheet(12, 7, func(row, col int) vec {
				t := float64(row) / 11
				front, back := 78-49*math.Pow(t, 1.3), 135-82*math.Pow(t, 3)
				if i == 0 {
					front, back = -back, -front
				}
				return nelaHair(front+(back-front)*float64(col)/6, 5.27-.55*t)
			})
		}
		return locks
	}()
	// Height, half of the width and half of the depth of her sweater, from the neck.
	nelaRings = [][3]float64{{4.535, .165, .155}, {4.53, .183, .17}, {4.47, .188, .172}, {4.41, .205, .176}, {4.37, .25, .185}, {4.33, .33, .20}, {4.295, .43, .21}, {4.25, .53, .22},
		{4.19, .595, .23}, {4.10, .62, .24}, {3.98, .605, .25}, {3.85, .585, .25}, {3.5, .56, .27}, {3, .56, .28}, {2, .62, .30}}
	nelaBody = newSheet(len(nelaRings), 25, func(row, col int) vec {
		r := nelaRings[row]
		sin, cos := math.Sincos(2 * math.Pi * float64(col) / 24)
		return vec{r[1] * sin, r[0], .02 + r[2]*cos}
	})
	nelaNeck = newSheet(6, 17, func(row, col int) vec {
		sin, cos := math.Sincos(2 * math.Pi * float64(col) / 16)
		return vec{.145 * sin, 5.0 - .11*float64(row), -.02 + .145*cos}
	})
	nelaEar = [2]vec{{-.545, 5.235, -.05}, {.545, 5.235, -.05}}
)

// onHead puts something of the head in its place. The head looks to one side and moves more than the acting says.
func (n *nela) onHead(p vec) vec {
	f := nelaFaces[n.face]
	at := func(i int) float64 { return n.held[i].now }
	return spun(p, actNeck, at(actPitch)+f.pitch, max(-.50, min(.50, .42*n.heldTurn+1.3*at(actYaw))), max(-.2, min(.2, 1.2*at(actRoll)+f.tilts-.13*n.heldTurn)))
}

// onHair follows the head at the top, and is late below.
func (n *nela) onHair(p vec) vec {
	at := func(i int) float64 { return n.held[i].now }
	late := smooth((5.45 - p[1]) / .8)
	p[0] += late * .55 * (at(actRoll) - at(actLoose+2))
	p[2] += late * .4 * (at(actPitch) - at(actLoose))
	p = spun(p, vec{}, 0, late*.9*(at(actLoose+1)-at(actYaw)), 0)
	return n.onHead(p)
}

func (n *nela) draw() {
	t := n.t
	if n.beat > actHold { // where the poses jump, the camera does too
		t -= float64(n.steps%n.beat) * avatarStep
	}
	view := n.view(t)
	n.begin(n.project(view), nelaZoom, nelaWall, view)
	body := func(p vec) vec { return n.onBody(p, n.held[actShoulders].now) }
	head := func(p vec) vec { return n.onBody(n.onHead(p), 0) }
	hair := func(p vec) vec { return n.onBody(n.onHair(p), 0) }

	n.solid(nelaBob, hair, nelaBehind, true)
	n.solid(nelaBody, body, nelaNavy, true)
	n.solid(nelaNeck, func(p vec) vec { return body(p).to(head(p), smooth((p[1]-4.45)/.5)) }, nelaShade, false)
	n.solid(nelaBody, body, nelaNavy, false)
	n.holding(n.canvas, nelaSleeve, body(vec{-.47, 4.11, .04}), view)
	n.hem(nelaBob, 4, hair, nelaFold) // for when its ends are over the clothes
	n.solid(nelaBob, hair, nelaNavy, false)

	// The ear behind goes under the face, and the one in front over it.
	middle := n.onHead(vec{0, nelaEar[0][1], nelaEar[0][2]})[2]
	ear := func(i int) {
		p := nelaEar[i]
		p[1] += .055 * n.heldEar
		p[0] *= 1 + .03*n.heldEar
		near := smooth(.5 + (n.onHead(p)[2]-middle)/.5)
		p[0] *= .35 + .65*min(1, 2*near) // once she turns, the hair of that side covers it
		n.ball(head(p), .165, nelaShade.mix(nelaSkin, 2*near).mix(nelaBlush, .5*n.heldRd))
	}
	first := 0
	if n.onHead(nelaEar[0])[2] > n.onHead(nelaEar[1])[2] {
		first = 1
	}
	ear(first)
	n.head(drawnHead{nelaFront, nelaNose, head, nelaSkin.mix(nelaBlush, .25*n.heldRd), n.drawFace, n.dotFace})
	for _, lock := range nelaLocks {
		n.solid(lock, hair, nelaNavy, false)
	}
	ear(1 - first)

	arm := func(a *actor, at func(vec) vec) {
		from, elbow, wrist := a.joints(&a.held)
		a.arm(n.canvas, nelaSleeve, at, []vec{from.add(vec{.04, -.29, 0}), elbow, wrist}, 0, true)
	}
	if n.other != nil {
		arm(n.other, func(p vec) vec { return body(mirrored(p)) })
	}
	arm(&n.actor, body)
	n.end()
}

// drawFace: two dots and a line, which is all she needs.
func (n *nela) drawFace(pen *pen, see func(vec) (point, float64)) {
	f := nelaFaces[n.face]
	line := func(wide float64, colour [3]byte, points ...vec) {
		var flat []point
		size := 0.0
		for _, p := range points {
			q, s := see(p)
			flat, size = append(flat, q), s
		}
		pen.stroke(flat, false, wide*size, 0, colour)
	}
	fill := func(colour [3]byte, points ...vec) {
		var flat []point
		for _, p := range points {
			q, _ := see(p)
			flat = append(flat, q)
		}
		pen.shape(flat)
		pen.paint(pen.frame, colour)
	}

	const high, apart, half, tall = 5.205, .135, .037, .062
	for side := -1.0; side <= 1; side += 2 {
		if n.heldRd > .05 {
			c := nelaSkin.mix(nelaBlush, .25*n.heldRd).mix(nelaBlush, .6*n.heldRd)
			var cheek []vec
			for k := range 20 {
				sin, cos := math.Sincos(2 * math.Pi * float64(k) / 20)
				cheek = append(cheek, nelaOn(side*.285+.075*cos, 5.025+.045*sin))
			}
			fill([3]byte{byte(c[0]), byte(c[1]), byte(c[2])}, cheek...)
		}
		// x goes outwards, so both eyes are the same drawing.
		at := func(x, y float64) vec {
			return nelaOn(side*(apart+x*half*f.size)+.03*f.look[0], high+y*tall*f.size+.03*f.look[1])
		}
		kind := f.eyes
		if n.shut == 2 && kind != "happy" || kind == "wink" && side < 0 {
			kind = "shut"
		} else if kind == "wink" {
			kind = ""
		}
		switch kind {
		case "happy":
			line(.026, nelaInk, at(-1.35, -.35), at(-.75, .4), at(0, .65), at(.75, .4), at(1.35, -.35))
		case "shut":
			line(.026, nelaInk, at(-1.35, .2), at(-.7, -.25), at(0, -.4), at(.7, -.25), at(1.35, .2))
		case "heart":
			var heart []vec
			for k := range 28 {
				sin, cos := math.Sincos(2 * math.Pi * float64(k) / 28)
				_, two := math.Sincos(4 * math.Pi * float64(k) / 28)
				_, three := math.Sincos(6 * math.Pi * float64(k) / 28)
				_, four := math.Sincos(8 * math.Pi * float64(k) / 28)
				heart = append(heart, at(1.5*sin*sin*sin, .075*(13*cos-5*two-2*three-four)))
			}
			fill(nelaTongue, heart...)
		default:
			lid := f.lid
			if n.shut == 1 {
				lid = max(lid, .55)
			}
			top := func(x float64) float64 { return 1 - 2*lid + f.slant*x }
			var eye []vec
			for k := range 24 {
				sin, cos := math.Sincos(2 * math.Pi * float64(k) / 24)
				if lid > 0 {
					sin = min(sin, max(-.9, top(cos)))
				}
				eye = append(eye, at(cos, sin))
			}
			fill(nelaInk, eye...)
			if lid > 0 {
				line(.017, nelaInk, at(-1.3, top(-1.1)), at(0, top(0)), at(1.3, top(1.1)))
			}
		}
		if f.brow != 0 {
			y := 1.75 + .55*f.brow
			line(.021, nelaInk, at(-1.1, y-.75*f.angry), at(.1, y+.15), at(1.3, y+.3*f.angry-.1))
		}
	}

	m := n.lips
	const under = 4.975
	at := func(k, y float64) vec { return nelaOn(k*m.wide, under+m.lift*(k*k-.4)+m.skew*k*m.wide*.4+y) }
	if m.open < .012 {
		line(.024, nelaInk, at(-1, 0), at(-.5, 0), at(0, 0), at(.5, 0), at(1, 0))
		return
	}
	var upper, lower, teeth, tongue []vec
	for i := range 13 {
		k := math.Sin(math.Pi / 2 * (float64(i)/6 - 1))
		tall := m.open * math.Sqrt(max(0, 1-math.Pow(math.Abs(k), 2.6)))
		top, bottom := .28*tall, -.72*tall
		upper, lower = append(upper, at(k, top)), append(lower, at(k, bottom))
		teeth = append(teeth, at(k, max(bottom, top-.024)))
		tongue = append(tongue, at(k, min(top, bottom+max(0, .45*m.open*(1-1.4*k*k)))))
	}
	slices.Reverse(lower)
	fill(nelaInk, slices.Concat(upper, lower)...)
	if m.open > .045 {
		fill(nelaTongue, slices.Concat(tongue, lower)...)
	}
	if m.wide > .075 && m.open > .07 {
		slices.Reverse(teeth)
		fill(nelaTeeth, slices.Concat(upper, teeth)...)
	}
}

// Her eyes with a few pixels each, for a side; those of the other side are mirrored where they are not even.
var nelaDots = map[string][]string{
	"small": {"##", "##", "##"},
	"":      {".#.", "###", "###", "###", "###", ".#."},
	"big":   {".##.", "#w##", "####", "####", "####", "####", ".##."},
	"lid":   {"#####", ".###.", ".###.", "..#.."},
	"sad":   {"##...", "..###", ".###.", ".###.", "..#.."},
	"angry": {"...##", "###..", ".###.", ".###.", "..#.."},
	"happy": {".###.", "#...#", "#...#"},
	"shut":  {"#...#", ".###."},
	"heart": {"rr.rr", "rrrrr", "rrrrr", ".rrr.", "..r.."},
}

// dotFace is drawFace for a style where an eye is four pixels: it is drawn again, not made smaller.
func (n *nela) dotFace(d *dots) {
	f := nelaFaces[n.face]
	colours := map[byte][3]byte{'#': nelaInk, 'r': nelaTongue, 'w': nelaTeeth}
	x0, _ := d.place(nelaOn(-.05, 5.1))
	x1, _ := d.place(nelaOn(.05, 5.1))
	unit := (x1 - x0) / .1 // of the face, in pixels
	for side := -1.0; side <= 1; side += 2 {
		if n.heldRd > .2 {
			x, y := d.place(nelaOn(side*.285, 5.025))
			for i := range 10 {
				if (i%5+i/5)%2 == 0 {
					d.put(int(x)-2+i%5, int(y)+i/5, nelaBlush.bytes())
				}
			}
		}
		at := nelaOn(side*.145+.05*f.look[0], 5.205+.05*f.look[1])
		x, y := d.place(at)
		a, _ := d.place(at.add(vec{-.02}))
		b, _ := d.place(at.add(vec{.02}))
		narrow := b-a < .8*.04*nelaZoom/2.6/4
		kind := f.eyes
		switch {
		case n.shut > 0 && kind != "happy" || kind == "wink" && side < 0:
			kind = "shut"
		case kind == "wink":
			kind = ""
		case kind != "":
		case f.slant > 0:
			kind = "angry"
		case f.slant < 0:
			kind = "sad"
		case f.lid > .1:
			kind = "lid"
		case f.size < .8:
			kind = "small"
		case f.size > 1.2:
			kind = "big"
		}
		d.stamp(x, y, nelaDots[kind], side < 0, narrow, colours)
		if f.brow != 0 {
			tilt := 0
			if f.angry > .2 {
				tilt = 1
			} else if f.angry < -.2 {
				tilt = -1
			}
			for i := range 4 { // from the nose outwards
				up := 0
				if i < 2 {
					up = tilt
				}
				d.put(int(math.Round(x))+int(side)*(i-1), int(math.Round(y-5-1.5*f.brow))+up, nelaInk)
			}
		}
	}

	m := n.lips
	half := max(1, int(math.Round(m.wide*unit)))
	open := int(math.Round(m.open * unit))
	x, y := d.place(nelaOn(0, 4.975))
	for i := -half; i <= half; i++ {
		k := float64(i) / float64(half)
		curve := 2.0
		if open > 0 {
			curve = 3.5
		}
		top := int(math.Round(y - unit*(curve*m.lift*(k*k-.4)+m.skew*k*m.wide*.4)))
		if open == 0 {
			d.put(int(math.Round(x))+i, top, nelaInk)
			continue
		}
		tall := int(math.Round(float64(open) * math.Sqrt(max(0, 1.02-k*k))))
		for j := 0; j <= tall; j++ {
			c := nelaInk
			if j == 0 && open >= 4 && half >= 3 && i != -half && i != half {
				c = nelaTeeth
			} else if j >= 2 && j == tall && i != -half && i != half {
				c = nelaTongue
			}
			d.put(int(math.Round(x))+i, top-open/3+j, c)
		}
	}
}

// What an 8-bit console could show at once: few colours for all of her.
var nelaPalette = []tint{nelaInkTint, rgb(0x262834), rgb(0x343a56), rgb(0x434a70), rgb(0x6670a0), rgb(0xfed6ca), rgb(0xffeee2), rgb(0xe89c8c), rgb(0xff9d8f), rgb(0xf27a6d), rgb(0xc8d2e6)}

var nelaInkTint = rgb(0x14151c)
