package main

import (
	"math"
	"slices"
)

// Vera is a secretary in flat design. What makes it: large plain shapes, a cloud of hair more than twice as wide as the
// face, features so small that they are almost dots, red cheeks, and one straight cut of light that crosses the hair
// and the face. The proportions are those of an adult: shoulders almost twice as wide as the face, and a short neck.

const veraZoom = 585

var (
	veraWall   = rgb(0xfffdfb)
	veraSkin   = rgb(0xcd604a)
	veraLit    = rgb(0xdd7a5d) // where the light comes
	veraShade  = rgb(0xa9463b)
	veraCheek  = rgb(0xc93e4b)
	veraHair   = rgb(0x45202f)
	veraBright = rgb(0x5d2b42)
	veraInk    = ink(0x35141f)
	veraMouthy = ink(0x5a1622)
	veraTongue = ink(0xe2606a)
	veraTeeth  = ink(0xfff3e2)
	veraRim    = ink(0xffe6cb)
	veraGold   = rgb(0xf8ad4f)
	veraWool   = rgb(0xf5e1bd)
	veraPink   = rgb(0xf5c5ba)
	veraPeach  = rgb(0xf5d5bd)
	veraSeam   = rgb(0xd9917c)
	veraChain  = ink(0x8a2f2f)
	veraSkirt  = rgb(0x4b2133)

	veraPalm = handInk{line: veraShade.bytes(), skin: veraSkin.bytes(), crease: veraSkin.bytes(), nail: veraCheek.bytes()}
	veraArm  = dressed{cloth: veraWool, fold: veraSeam, hand: veraPalm, thick: [2]float64{.128, .082}, puff: .098}
	veraFar  = dressed{cloth: veraPeach, fold: veraSeam, thick: [2]float64{.128, .082}, puff: .085}
)

// Her faces say the same as those of Sumi, without a wall or a sign.
var veraFaces = map[string]sumiFace{
	"neutral":     {open: .74, low: .08, pupil: 1, mouth: sumiMouth{.092, 0, .028, .08}},
	"alegre":      {open: .8, brow: .35, eyes: "happy", mouth: sumiMouth{.125, .105, .035, 0}},
	"pensando":    {open: .80, brow: .4, angry: -.1, pupil: .95, look: point{.45, .55}, mouth: sumiMouth{.066, 0, -.004, -.4}},
	"sorprendido": {open: 1.18, brow: 1, pupil: .76, mouth: sumiMouth{.050, .072, 0, 0}},
	"atento":      {open: .84, low: .05, brow: .35, pupil: 1.06, mouth: sumiMouth{.098, 0, .032, 0}},
	"guino":       {open: .88, brow: .4, pupil: 1.05, eyes: "wink", mouth: sumiMouth{.112, .05, .036, .3}},
	"aburrido":    {open: .46, brow: -.1, pupil: .95, look: point{-.55, .1}, mouth: sumiMouth{.082, 0, -.010, .1}},
	"emocionado":  {open: 1.1, brow: .8, pupil: 1.16, mouth: sumiMouth{.128, .125, .03, 0}},
	"confundido":  {open: .84, brow: .5, angry: -.35, pupil: .92, look: point{.15, .1}, mouth: sumiMouth{.076, 0, -.008, .55}},
	"picara":      {open: .60, slant: .10, low: .25, brow: .3, angry: .25, pupil: 1, look: point{.25, 0}, mouth: sumiMouth{.108, 0, .034, .5}},
	"triste":      {open: .66, slant: -.16, brow: .3, angry: -.75, pupil: 1.05, look: point{0, -.35}, mouth: sumiMouth{.076, 0, -.024, 0}},
	"preocupada":  {open: .92, slant: -.08, brow: .5, angry: -.65, pupil: .92, mouth: sumiMouth{.080, 0, -.016, .2}},
	"asustada":    {open: 1.2, brow: 1, angry: -.6, pupil: .60, mouth: sumiMouth{.092, .055, -.026, 0}},
	"avergonzada": {open: .62, slant: -.06, brow: .4, angry: -.45, pupil: 1, look: point{-.5, -.4}, mouth: sumiMouth{.062, 0, .006, .4}},
	"enamorada":   {open: .9, brow: .6, angry: -.2, pupil: 1.12, eyes: "heart", mouth: sumiMouth{.108, .045, .034, 0}},
	"orgullosa":   {open: .5, brow: .65, eyes: "shut", mouth: sumiMouth{.106, 0, .036, .15}},
	"dormida":     {open: .1, eyes: "shut", mouth: sumiMouth{.056, .022, 0, 0}},
	"enojada":     {open: .58, slant: .2, low: .1, brow: -.1, angry: .8, pupil: .92, mouth: sumiMouth{.080, 0, -.020, 0}},
}

// veraRed is how red each face makes her.
var veraRed = map[string]float64{"alegre": .6, "guino": .5, "emocionado": .7, "picara": .4, "avergonzada": 1, "enamorada": .9, "enojada": .4}

type vera struct {
	actor
	*flat
	lips              sumiMouth
	turn, red         spring
	heldTurn, heldRed float64
	onto              func(vec) vec // where the last thing painted with line or fill is
	places            []point
	lashes            bool
}

func newVera() (*vera, error) {
	poses := nearPoses()
	for name, pose := range poses { // her hands are not nearer to the lens than her face, or they would look huge
		if pose.wrist[1] > 3.4 {
			pose.wrist[2] = max(.26, pose.wrist[2]-.13)
			pose.wrist[0] = min(.44, pose.wrist[0])
			poses[name] = pose
		}
	}
	for name, wrist := range map[string]vec{"escucha": {.50, 4.60, .16}, "celebra": {.43, 4.16, .30}, "pensativa": {.23, 4.30, .46}, "relajada": {.45, 3.66, .24}} {
		pose := poses[name]
		pose.wrist = wrist
		poses[name] = pose
	}
	v := &vera{actor: newActor(poses, actLens{at: vec{.03, 5.10, 2.4}, tilt: .15, zoom: veraZoom, desk: [3]float64{4.66, 2.6, 5.08}}), flat: newFlatIn(roomVera), lips: veraFaces["neutral"].mouth, lashes: true}
	v.beat, v.palmLong, v.build = 5, .27, &handSlim
	v.upper, v.forearm = .80, .72 // with the hand, as far from tip to tip as she is tall
	v.place = v.flat.room
	v.turnHand()
	v.held, v.heldHand = v.now, v.actor.hand
	v.turn.now, v.heldTurn = -1, -1
	return v, nil
}

func (v *vera) advance(face, body string, talking bool, voice mouthSound) error {
	if err := v.actor.advance(face, body, talking, voice); err != nil {
		return err
	}
	f, side := veraFaces[v.face], -1.0
	if slices.Contains([]string{"pensando", "confundido", "asustada", "avergonzada"}, v.face) {
		side = .5
	}
	v.turn.follow(side, 1.0, .8)
	v.red.follow(veraRed[v.face], .8, 1)
	if v.steps%v.beat == 0 {
		v.heldTurn, v.heldRed = v.turn.now, v.red.now
	}
	goal := f.mouth
	if v.mouth != "" {
		goal = sumiSounds[v.mouth]
		goal.open *= .72 + .4*voice.level
		goal.wide *= 1.08
		goal.lift, goal.skew = .6*f.mouth.lift, .4*f.mouth.skew
	}
	approach(&v.lips.wide, goal.wide, 38)
	approach(&v.lips.open, goal.open, 45)
	approach(&v.lips.lift, goal.lift, 25)
	approach(&v.lips.skew, goal.skew, 25)
	return nil
}

// rings gives, at a height, what goes between the numbers of two rows. The first number of a row is its height, and they go down.
func rings(rows [][5]float64, y float64) (of [5]float64) {
	i := 1
	for i < len(rows)-1 && y < rows[i][0] {
		i++
	}
	a, b := rows[i-1], rows[i]
	t := max(0, min(1, (a[0]-y)/(a[0]-b[0])))
	for k := range of {
		// Hermite's curve, with the slope of the neighbours, so that no ring is seen
		before, after := rows[max(0, i-2)], rows[min(len(rows)-1, i+1)]
		in, out := (b[k]-before[k])/max(1e-9, before[0]-b[0])*(a[0]-b[0]), (after[k]-a[k])/max(1e-9, a[0]-after[0])*(a[0]-b[0])
		of[k] = a[k] + t*(in+t*(3*(b[k]-a[k])-2*in-out+t*(in+out-2*(b[k]-a[k]))))
	}
	return of
}

const (
	veraSkull = 5.20
	veraCrown = 5.55
	veraChin  = 4.785
	veraEyes  = 5.125
	veraMouth = 4.955
	veraApart = .142 // from the middle to each eye
)

// Height, half of the width, the front, the back and the middle, from the widest part of the skull to the chin, which is round.
var veraJaw = [][5]float64{{veraSkull, .270, .290, -.35, 0}, {5.12, .271, .292, -.33, 0}, {5.03, .264, .292, -.27, .02}, {4.94, .236, .290, -.18, .04}, {4.87, .188, .286, -.08, .08},
	{4.82, .127, .278, .04, .14}, {4.795, .070, .265, .12, .18}, {veraChin, 0, .225, .225, .225}}

func veraHead(angle, y float64) vec {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	wide, front, back, middle := .270, .290, -.35, 0.0
	if y > veraSkull {
		k := math.Sqrt(max(0, 1-math.Pow((y-veraSkull)/(veraCrown-veraSkull), 2)))
		wide, front, back = wide*k, front*k, back*k
	} else {
		r := rings(veraJaw, y)
		wide, front, back, middle = max(0, r[1]), r[2], r[3], r[4]
	}
	if cos < 0 {
		front = back
		cos = -cos
	}
	return vec{wide * sin, y, middle + (front-middle)*cos}
}

func veraOn(x, y float64) vec {
	return veraHead(math.Asin(max(-1, min(1, x/max(1e-6, veraHead(90, y)[0]))))*180/math.Pi, y)
}

// veraOver is a place of the hair that is before the face.
func veraOver(x, y float64) vec {
	return vec{x, y, .06 + .27*math.Sqrt(max(0, 1-math.Pow(x/.46, 2)))}
}

// The outline of the hair, from where the light cuts it above, clockwise, to where it does below, and back by the other
// side. A place given twice is a corner.
var (
	veraCloud = [][2]float64{{-.225, 5.585}, {-.225, 5.585}, {-.06, 5.665}, {.10, 5.665}, {.26, 5.585}, {.37, 5.44}, {.405, 5.345}, {.53, 5.29}, {.62, 5.17}, {.575, 5.02}, {.60, 4.90}, {.655, 4.76}, {.585, 4.665}, {.47, 4.685}, {.385, 4.625}, {.385, 4.625},
		{.20, 4.66}, {0, 4.70}, {-.20, 4.70}, {-.33, 4.725}, {-.45, 4.70}, {-.525, 4.79}, {-.60, 4.87}, {-.635, 4.98}, {-.55, 5.09}, {-.585, 5.22}, {-.515, 5.33}, {-.40, 5.38}, {-.345, 5.48}}
	veraCut = 16 // how many of them have light

	// The lock that crosses the forehead from the parting, and what the other side has before the face.
	veraLockRight = [][2]float64{{-.150, 5.475}, {-.150, 5.475}, {-.055, 5.405}, {.020, 5.375}, {.050, 5.290}, {.120, 5.235}, {.195, 5.215}, {.265, 5.175}, {.335, 5.150}, {.335, 5.150}, {.395, 5.30}, {.330, 5.46}, {.20, 5.58}, {.02, 5.62}, {-.15, 5.56}}
	veraLockLeft  = [][2]float64{{-.150, 5.475}, {-.150, 5.475}, {-.190, 5.36}, {-.235, 5.27}, {-.262, 5.175}, {-.262, 5.175}, {-.345, 5.20}, {-.36, 5.36}, {-.29, 5.49}, {-.15, 5.56}, {-.15, 5.56}}
)

// Height, half of the width, half of the depth, the middle in z, and nothing.
var veraTrunk = [][5]float64{{4.71, .135, .130, -.03, 0}, {4.66, .160, .150, -.03, 0}, {4.61, .235, .165, -.02, 0}, {4.55, .340, .185, -.01, 0}, {4.47, .420, .200, 0, 0}, {4.36, .460, .215, .01, 0}, {4.2, .460, .240, .02, 0},
	{4.0, .440, .265, .03, 0}, {3.8, .425, .265, .03, 0}, {3.66, .410, .25, .02, 0}, {3.61, .395, .24, .02, 0}, {3.5, .415, .25, .02, 0}, {3.2, .515, .30, .02, 0}, {2.95, .575, .33, .01, 0}, {2.7, .600, .34, .01, 0}, {2.4, .605, .34, .01, 0}}

func veraTorso(angle, y, more float64) vec {
	r := rings(veraTrunk, y)
	sin, cos := math.Sincos(angle * math.Pi / 180)
	return vec{(r[1] + more) * sin, y, r[3] + (r[2]+more)*cos}
}

var (
	veraFace = newSheet(30, 41, func(row, col int) vec {
		y := veraChin + (5.50-veraChin)*(1-math.Cos(math.Pi/2*float64(row)/29))
		return veraHead(104-208*float64(col)/40, y)
	})
	// The part of the face in the light: beyond a straight line from the parting to the jaw.
	veraLight = newSheet(24, 9, func(row, col int) vec {
		y := 4.93 + .54*float64(row)/23
		x := -.150 + (5.47-y)*.68
		from := math.Asin(max(-1, min(1, x/max(.01, veraHead(90, y)[0])))) * 180 / math.Pi
		return veraHead(104-(104-from)*float64(col)/8, y)
	})
	veraNeck = newSheet(8, 17, func(row, col int) vec {
		sin, cos := math.Sincos(2 * math.Pi * float64(col) / 16)
		return vec{.122 * sin, 5.0 - .055*float64(row), -.04 + .122*cos}
	})
	veraNeckShade = newSheet(6, 15, func(row, col int) vec {
		sin, cos := math.Sincos(math.Pi * (float64(col)/14 - .5))
		return vec{.124 * sin, 5.0 - (.27+.07*sin)*float64(row)/5, -.04 + .124*cos}
	})
	veraSweater = newSheet(24, 33, func(row, col int) vec {
		return veraTorso(360*float64(col)/32, 4.71-1.09*float64(row)/23, 0)
	})
	// Its shadow has a wavy border, and goes up along the side without light.
	veraDusk = newSheet(8, 33, func(row, col int) vec {
		angle := -94 + 188*float64(col)/32
		top := 3.925 + .028*math.Sin(angle/15) + .50*smooth((-angle-42)/46)
		return veraTorso(angle, top+(3.615-top)*float64(row)/7, .004)
	})
	veraWaist = newSheet(12, 25, func(row, col int) vec { return veraTorso(15*float64(col), 3.64-1.24*float64(row)/11, .006) })
)

func (v *vera) onHead(p vec) vec {
	at := func(i int) float64 { return v.held[i].now }
	return spun(p, actNeck, 1.1*at(actPitch), max(-.36, min(.36, .11*v.heldTurn+1.1*at(actYaw))), max(-.24, min(.24, 1.2*at(actRoll)-.07*v.heldTurn)))
}

// onLoose is for the hair: with the head at the top, and late below. It is a cloud, so it does not get narrow as it turns.
func (v *vera) onLoose(p vec) vec {
	at := func(i int) float64 { return v.held[i].now }
	late := smooth((5.30 - p[1]) / .7)
	p[0] += late * .35 * (at(actRoll) - at(actLoose+2))
	p[1] += .05 * math.Abs(p[0]) * math.Sin(6*p[0]) * (at(actPitch) - at(actLoose))
	return v.onHead(spun(p, vec{}, 0, late*.8*(at(actLoose+1)-at(actYaw)), 0))
}

// line and fill paint on what onto says.
func (v *vera) flatten(points []vec) (flat []point, size float64) {
	v.places = v.places[:0]
	for _, p := range points {
		q, s := v.see(v.onto(p))
		v.places, size = append(v.places, q), s
	}
	return v.places, size
}

func (v *vera) line(wide, thin float64, colour [3]byte, points ...vec) {
	flat, size := v.flatten(points)
	v.stroke(flat, false, wide*size, thin, colour)
}

func (v *vera) fill(colour [3]byte, points ...vec) {
	flat, _ := v.flatten(points)
	v.shape(flat)
	v.paint(v.frame, colour)
}

// curve is fill with a curve through the points.
func (v *vera) curve(colour [3]byte, points ...vec) {
	flat, _ := v.flatten(points)
	v.pen.fill(flat, colour)
}

func (v *vera) draw() {
	view := v.view(v.t)
	v.flat.begin(v.project(view), veraZoom, veraWall, view)
	v.dress(func(body func(vec) vec) {
		v.holding(v.flat, veraFar, body(vec{-.45, 4.30, .0}), view)
	})
	if o := v.other; o != nil {
		o.arm(v.flat, veraArm, func(p vec) vec { return v.body(mirrored(p)) }, veraReach(o), 0, true)
	}
	v.arm(v.flat, veraArm, v.body, v.reach(), 0, true)
}

func (v *vera) body(p vec) vec { return v.onBody(p, v.held[actShoulders].now) }

// reach is the free arm, from where the sleeve starts.
func (v *vera) reach() []vec { return veraReach(&v.actor) }

func veraReach(n *actor) []vec {
	from, elbow, wrist := n.joints(&n.held)
	return []vec{from.add(vec{.03, -.07, 0}), elbow, wrist}
}

// dress draws all of her but the free arm. other is the arm that goes before the hair.
func (v *vera) dress(other func(body func(vec) vec)) {
	body := v.body
	head := func(p vec) vec { return v.onBody(v.onHead(p), 0) }
	loose := func(p vec) vec { return v.onBody(v.onLoose(p), 0) }
	shape := func(c tint, places [][2]float64, at func(x, y float64) vec) {
		var points []vec
		for _, p := range places {
			points = append(points, at(p[0], p[1]))
		}
		v.curve(c.bytes(), points...)
	}

	v.onto = loose
	behind := func(x, y float64) vec { return vec{x, y, -.10} }
	shape(veraHair, veraCloud, behind)
	shape(veraBright, veraCloud[:veraCut], behind)
	v.ball(head(vec{-.065, 5.29, -.02}), .362, veraHair) // the skull, or there would be holes when she turns

	neck := func(p vec) vec { return body(p).to(head(p), smooth((p[1]-4.68)/.27)) }
	v.solid(veraNeck, neck, veraSkin, false)
	v.solid(veraNeckShade, neck, veraShade, false)
	v.clothes(body)
	other(body)

	v.onto = head
	for side := -1.0; side <= 1; side += 2 {
		c := veraSkin
		if side > 0 {
			c = veraLit
		}
		at := func(x, y float64) vec { return vec{side * (.262 + x), 5.09 + y, .0} }
		v.curve(c.bytes(), at(-.03, .07), at(.03, .085), at(.075, .055), at(.075, 0), at(.035, -.055), at(-.03, -.07))
		v.line(.009, .5, veraShade.bytes(), at(.018, .045), at(.048, .035), at(.045, .0), at(.022, -.015))
		v.ball(head(at(.028, -.085)), .032, veraGold)
	}
	v.solid(veraFace, head, veraSkin, false)
	v.solid(veraLight, head, veraLit, false)
	v.drawFace()
	shape(veraHair, veraLockLeft, veraOver)
	shape(veraBright, veraLockRight, veraOver)
	v.glasses(head)
}

func (v *vera) clothes(body func(vec) vec) {
	v.solid(veraWaist, body, veraSkirt, false)
	v.solid(veraSweater, body, veraWool, false)
	v.solid(veraDusk, body, veraPink, false)
	v.onto = body
	on := func(angle, y float64) vec { return veraTorso(angle, y, .008) }
	v.line(.009, .4, veraSeam.bytes(), on(-62, 4.665), on(-35, 4.625), on(0, 4.605), on(35, 4.625), on(62, 4.665))
	pendant := on(0, 4.07)
	v.line(.009, 0, veraChain, on(-72, 4.632), pendant.to(on(-72, 4.632), .5).add(vec{0, 0, .05}), pendant)
	v.line(.009, 0, veraChain, on(72, 4.632), pendant.to(on(72, 4.632), .5).add(vec{0, 0, .05}), pendant)
	v.ball(body(pendant), .060, veraGold)
}

// glasses are flat above and round below.
func (v *vera) glasses(head func(vec) vec) {
	v.onto = head
	frame := func(side, angle float64) vec {
		sin, cos := math.Sincos(angle)
		x, y := math.Copysign(math.Pow(math.Abs(cos), .62), cos), -.112*math.Pow(math.Abs(sin), .85)
		if sin > 0 {
			x, y = math.Copysign(math.Pow(math.Abs(cos), .22), cos), .054*math.Pow(sin, .22)
		}
		x = veraApart + .002 + .110*x
		return vec{side * x, veraEyes + .008 + y, .345 - .65*x*x}
	}
	for side := -1.0; side <= 1; side += 2 {
		if v.onHead(vec{side * .27, 5.2, 0})[2] > -.05 { // the other one is behind the face
			v.line(.015, 0, veraRim, frame(side, .5), vec{side * .285, veraEyes + .050, .10})
		}
		var ring []point
		size := 0.0
		for i := range 40 {
			q, s := v.see(head(frame(side, 2*math.Pi*float64(i)/40)))
			ring, size = append(ring, q), s
		}
		v.stroke(ring, true, .0145*size, 0, veraRim)
	}
	v.line(.0145, 0, veraRim, vec{-.036, veraEyes + .030, .345}, vec{.036, veraEyes + .030, .345})
}

func (v *vera) drawFace() {
	f := veraFaces[v.face]
	for side := -1.0; side <= 1; side += 2 {
		c := veraSkin.mix(veraCheek, .85)
		if side > 0 {
			c = veraLit.mix(veraCheek, .75)
		}
		r := .070 + .010*v.heldRed
		var cheek []vec
		for k := range 24 {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / 24)
			cheek = append(cheek, veraOn(side*.176+r*cos, 5.015+r*sin))
		}
		v.fill(c.bytes(), cheek...)
	}
	// The nose is a corner of the light.
	tip := func(x, y, out float64) vec { p := veraOn(x, y); p[2] += out; return p }
	v.fill(veraShade.bytes(), tip(.002, 5.105, .03), tip(-.022, 5.040, .05), tip(.010, 5.036, .05))

	for side := -1.0; side <= 1; side += 2 {
		v.eye(f, side)
	}
	v.drawLips()
}

func (v *vera) eye(f sumiFace, side float64) {
	const half, tall = .034, .038 // of an open eye
	at := func(x, y float64) vec {
		return veraOn(side*(veraApart+x*half)+.022*f.look[0]-.006*v.heldTurn, veraEyes+y*tall+.016*f.look[1])
	}
	brow := func(x, y float64) vec { return veraOn(side*(veraApart+x*half), veraEyes+y*tall) }

	y := 2.55 + .55*f.brow
	v.line(.020, .8, veraInk, brow(-1.5, y-.25-.75*f.angry), brow(-.5, y+.20-.15*f.angry), brow(.6, y+.25+.15*f.angry), brow(1.8, y-.25+.3*f.angry))

	kind := f.eyes
	if kind == "wink" {
		kind = ""
		if side < 0 {
			kind = "happy"
		}
	}
	if v.shut == 2 && kind != "happy" {
		kind = "shut"
	}
	switch kind {
	case "happy":
		v.line(.015, .2, veraInk, at(-1.35, -.45), at(-.75, .35), at(0, .62), at(.75, .35), at(1.35, -.45))
		return
	case "shut":
		v.line(.015, .2, veraInk, at(-1.35, .15), at(-.7, -.35), at(0, -.50), at(.7, -.35), at(1.45, .20))
		return
	case "heart":
		var heart []vec
		for k := range 28 {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / 28)
			_, two := math.Sincos(4 * math.Pi * float64(k) / 28)
			_, three := math.Sincos(6 * math.Pi * float64(k) / 28)
			_, four := math.Sincos(8 * math.Pi * float64(k) / 28)
			heart = append(heart, at(1.45*sin*sin*sin, .085*(13*cos-5*two-2*three-four)))
		}
		v.fill(veraInk, heart...)
		return
	}
	open := f.open
	if v.shut == 1 {
		open = min(open, .45)
	}
	// A dark oval that the lid cuts, with the lashes at its outer corner.
	size := max(1, .55+.6*open) * math.Sqrt(f.pupil)
	most := 1.1
	if !v.lashes && f.low < .1 {
		most = 1.5 // a whole oval
	}
	top := func(x float64) float64 { return min(most, 2.9*open-1.0) + (.05+1.6*f.slant)*x }
	var oval []vec
	for k := range 28 {
		sin, cos := math.Sincos(2 * math.Pi * float64(k) / 28)
		oval = append(oval, at(.82*size*cos, max(.1-most+2.2*f.low, min(top(cos), size*sin))))
	}
	v.fill(veraInk, oval...)
	lid := min(.75, top(.6))
	if top(0) < .8 {
		v.line(.012, .3, veraInk, at(-1.15, top(-1.1)), at(0, top(0)), at(1.1, top(1.1)))
		lid = top(1)
	}
	if !v.lashes {
		return
	}
	v.line(.011, .6, veraInk, at(.45*size, lid-.05), at(1.15*size, lid-.02), at(1.75*size, lid+.40))
	v.line(.009, .7, veraInk, at(.70*size, lid-.50), at(1.25*size, lid-.48), at(1.70*size, lid-.25))
}

func (v *vera) drawLips() {
	m := v.lips // measured for a larger face
	m.wide, m.open, m.lift, m.skew = .60*m.wide, .62*m.open, .55*m.lift, .8*m.skew
	at := func(k, y float64) vec {
		p := veraOn(k*m.wide, veraMouth+m.lift*(1.3*k*k-.45)+m.skew*k*m.wide*.5+y)
		p[2] += .012
		return p
	}
	if m.open < .008 {
		v.line(.0125, .35, veraInk, at(-1, 0), at(-.5, 0), at(0, 0), at(.5, 0), at(1, 0))
		return
	}
	const n = 15
	edge := func(height func(k, tall float64) float64) (line []vec) {
		for i := range n {
			k := math.Sin(math.Pi / 2 * (2*float64(i)/(n-1) - 1))
			line = append(line, at(k, height(k, math.Pow(max(0, 1-math.Pow(math.Abs(k), 2.6)), .55))))
		}
		return line
	}
	back := func(line []vec) []vec { slices.Reverse(line); return line }
	top := func(k, tall float64) float64 { return .28 * m.open * tall }
	bottom := func(k, tall float64) float64 { return -.72 * m.open * tall }
	v.fill(veraMouthy, slices.Concat(edge(top), back(edge(bottom)))...)
	if m.open > .024 {
		v.fill(veraTongue, slices.Concat(edge(func(k, tall float64) float64 {
			return min(top(k, tall), bottom(k, tall)+max(0, .40*m.open*(1-1.5*k*k)))
		}), back(edge(bottom)))...)
		v.fill(veraTeeth, slices.Concat(edge(top), back(edge(func(k, tall float64) float64 {
			return max(bottom(k, tall), top(k, tall)-min(.016, .35*m.open))
		})))...)
	}
}
