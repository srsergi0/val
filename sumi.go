package main

import (
	"cmp"
	"image"
	"maps"
	"math"
	"slices"
)

// Sumi is drawn with ink (ink.go): black hair as one blot, thick outlines, few flat colours and a wall of a single
// colour, which changes with what she feels, as the signs that come out of her head do.
// Each line is a list of places in the space of actor.go, so she turns the head and leans without being drawn again.

const (
	sumiZoom = 362 // pixels of one unit seen from one unit away: the wide lens on the front of a phone
	sumiFar  = 1.7 // the wall behind her, for the shadow
)

var (
	sumiInk    = ink(0x0b0a0d)
	sumiGrey   = ink(0x4b484f) // the light on the hair
	sumiDeep   = ink(0x2f2c35) // the hair behind the neck
	sumiSkin   = ink(0xfffdfb)
	sumiPink   = ink(0xffc4bf)
	sumiCloth  = ink(0xfffefc)
	sumiShade  = ink(0xe3dcdf)
	sumiShirt  = ink(0x413e48) // black, but her hair has to be seen on it
	sumiShadow = ink(0x2d2b33)
	sumiLight  = ink(0x5f5b68)
	sumiRed    = ink(0xe0262f)
	sumiDark   = ink(0xa8161f)
	sumiTongue = ink(0xff8d86)
)

// sumiFace is what a face changes. Lengths are parts of the size of an eye.
type sumiFace struct {
	open, slant float64 // of the upper lids: how open, and how much the outer side goes up
	low         float64 // how much the lower lids go up
	brow, angry float64 // how high the brows are, and how much their inner ends go down
	pupil       float64
	look        point // where the eyes look
	eyes        string
	mouth       sumiMouth
	wall        uint32
	sign        string
}

// sumiMouth is the shape of the lips. One that is not open is a line.
type sumiMouth struct{ wide, open, lift, skew float64 }

var sumiFaces = map[string]sumiFace{
	"neutral":     {open: .60, pupil: 1, mouth: sumiMouth{.062, 0, .000, .10}, wall: 0xffb516},
	"alegre":      {open: .8, brow: .3, pupil: 1, eyes: "happy", mouth: sumiMouth{.115, .115, .045, 0}, wall: 0xffc21f, sign: "rays"},
	"pensando":    {open: .62, brow: .2, pupil: .95, look: point{-.45, .42}, mouth: sumiMouth{.05, 0, -.008, -.3}, wall: 0x2fa79c, sign: "dots"},
	"sorprendido": {open: 1.25, brow: .75, pupil: .72, mouth: sumiMouth{.036, .062, 0, 0}, wall: 0xff7a21, sign: "bang"},
	"atento":      {open: .86, brow: .25, pupil: 1.08, mouth: sumiMouth{.07, 0, .022, 0}, wall: 0xffb516, sign: "rays"},
	"guino":       {open: .72, brow: .2, pupil: 1.05, eyes: "wink", mouth: sumiMouth{.085, 0, .035, .35}, wall: 0xff8f1f, sign: "star"},
	"aburrido":    {open: .36, slant: -.1, brow: -.1, pupil: .95, look: point{.5, 0}, mouth: sumiMouth{.07, 0, -.016, .1}, wall: 0x9a94a8, sign: "dots"},
	"emocionado":  {open: 1.12, brow: .6, pupil: 1.18, eyes: "star", mouth: sumiMouth{.10, .125, .04, 0}, wall: 0xffc21f, sign: "stars"},
	"confundido":  {open: .78, brow: .35, angry: -.15, pupil: .85, look: point{.2, .1}, mouth: sumiMouth{.06, 0, -.012, .5}, wall: 0x2fa79c, sign: "ask"},
	"picara":      {open: .50, slant: .12, low: .22, brow: .1, angry: .25, pupil: 1, look: point{.25, 0}, mouth: sumiMouth{.095, 0, .034, .45}, wall: 0xc7234f, sign: "star"},
	"triste":      {open: .52, slant: -.22, brow: .15, angry: -.5, pupil: 1.05, look: point{0, -.35}, mouth: sumiMouth{.06, 0, -.026, 0}, wall: 0x4a7bd6, sign: "tear"},
	"preocupada":  {open: .82, slant: -.12, brow: .3, angry: -.5, pupil: .85, mouth: sumiMouth{.065, 0, -.02, .2}, wall: 0x8b7bd0, sign: "sweat"},
	"asustada":    {open: 1.22, brow: .7, angry: -.55, pupil: .5, mouth: sumiMouth{.085, .05, -.03, 0}, wall: 0x57449c, sign: "bang"},
	"avergonzada": {open: .56, slant: -.1, brow: .25, angry: -.4, pupil: 1, look: point{-.55, -.25}, mouth: sumiMouth{.045, 0, -.01, .4}, wall: 0xff9fae, sign: "steam"},
	"enamorada":   {open: .92, brow: .4, angry: -.2, pupil: 1.1, eyes: "heart", mouth: sumiMouth{.075, .04, .03, 0}, wall: 0xff8aa4, sign: "hearts"},
	"orgullosa":   {open: .5, brow: .5, pupil: 1, eyes: "shut", mouth: sumiMouth{.09, 0, .034, .2}, wall: 0xf2a900, sign: "star"},
	"dormida":     {open: .1, brow: -.1, pupil: 1, eyes: "shut", mouth: sumiMouth{.03, .026, 0, 0}, wall: 0x35427c, sign: "zzz"},
	"enojada":     {open: .62, slant: .25, low: .12, brow: -.25, angry: .9, pupil: .85, mouth: sumiMouth{.075, 0, -.028, 0}, wall: 0xcf1720, sign: "anger"},
}

// The lips of each sound; what the mood adds comes in speak.
var sumiSounds = map[string]sumiMouth{
	"M": {.060, 0, 0, 0}, "A": {.082, .095, 0, 0}, "AA": {.098, .140, 0, 0}, "E": {.100, .062, 0, 0}, "I": {.108, .042, 0, 0},
	"O": {.052, .092, 0, 0}, "U": {.036, .054, 0, 0}, "F": {.076, .026, 0, 0}, "S": {.092, .034, 0, 0}, "L": {.078, .066, 0, 0},
}

type sumi struct {
	actor
	*pen
	lips      sumiMouth
	wall, was uint32
	felt      string // the face drawn, and since when
	since     float64
	flat      []point
}

func newSumi() (*sumi, error) {
	// Her hair is wider than Noa's: the hands that go up need more room.
	poses := maps.Clone(actPoses)
	for name, wrist := range map[string]vec{"escucha": {.71, 4.44, .22}, "saluda": {.52, 4.24, .34}, "celebra": {.62, 4.30, .30}, "susto": {.52, 4.20, .38}, "pensativa": {.27, 4.22, .50},
		"explica": {.54, 4.20, .36}, "ambas": {.55, 4.20, .36}, "encoge": {.55, 4.16, .32}, "relajada": {.66, 3.46, .22}, "explica2": {.42, 3.98, .42}, "cruzados": {.06, 3.72, .44}} {
		pose := poses[name]
		pose.wrist = wrist
		poses[name] = pose
	}
	fist := poses["expectante"] // with the thumb in sight
	fist.wrist, fist.elbow, fist.along, fist.palm = vec{.40, 4.14, .40}, vec{.35, -1, .1}, vec{-.15, 1, -.25}, vec{-.3, .3, .9}
	poses["expectante"] = fist
	open := poses["explica"]
	open.index, open.rest = .06, .10 // bent towards the camera they would look like stumps
	poses["explica"] = open
	// The phone is as far as her arm reaches, a little above the eyes and looking down.
	s := &sumi{actor: newActor(poses, actLens{at: vec{.04, 5.19, 2}, tilt: .2}), pen: newPen(360, 640), felt: "neutral", since: -9}
	s.palmLong = .30 // everything of hers is larger than in life but the body
	s.wall, s.lips = sumiFaces["neutral"].wall, sumiFaces["neutral"].mouth
	s.was = s.wall
	return s, nil
}

func (s *sumi) screen() *image.RGBA { return s.frame }

func (s *sumi) advance(face, body string, talking bool, voice mouthSound) error {
	if err := s.actor.advance(face, body, talking, voice); err != nil {
		return err
	}
	f := sumiFaces[s.face]
	if s.felt != s.face {
		s.felt, s.since = s.face, s.t
		if f.wall != s.wall {
			s.was, s.wall = s.wall, f.wall
		}
	}
	goal := f.mouth
	if s.mouth != "" {
		goal = sumiSounds[s.mouth]
		goal.wide, goal.open = 1.12*goal.wide, goal.open*(.85+.45*voice.level) // large enough for the screen of a phone
		goal.lift, goal.skew = .5*f.mouth.lift, .4*f.mouth.skew
	}
	approach(&s.lips.wide, goal.wide, 38)
	approach(&s.lips.open, goal.open, 45)
	approach(&s.lips.lift, goal.lift, 25)
	approach(&s.lips.skew, goal.skew, 25)
	return nil
}

// place is where a line belongs, before the camera sees it.
type place func(p vec) vec

func (s *sumi) onHead(p vec) vec {
	return spun(p, actNeck, s.held[actPitch].now, s.held[actYaw].now, s.held[actRoll].now)
}

// onHair follows the head at the top and is late, and hangs, below.
func (s *sumi) onHair(p vec) vec {
	at := func(i int) float64 { return s.held[actLoose+i].now }
	loose := spun(p, actNeck, .5*at(0), at(1), .45*at(2))
	return s.onHead(p).to(loose, smooth((5.45-p[1])/.95))
}

func still(p vec) vec { return p }

// onFace is a place on the front of the head.
func onFace(x, y float64) vec {
	return vec{x, y, .39 * math.Sqrt(max(.02, 1-math.Pow(x/.52, 2)-math.Pow((y-5.16)/.86, 2)))}
}

// tools are how lines get from her space to the picture.
func (s *sumi) tools(project func(vec) (x, y, far float64)) (func(vec) (point, float64), filler, liner, inkling) {
	see := func(p vec) (point, float64) {
		x, y, far := project(p)
		return point{180 + x*sumiZoom, 320 - y*sumiZoom}, sumiZoom / max(.3, far)
	}
	seen := func(at place, line []vec) []point {
		s.flat = s.flat[:0]
		for _, p := range line {
			q, _ := see(at(p))
			s.flat = append(s.flat, q)
		}
		return s.flat
	}
	return see, func(at place, colour [3]byte, line ...vec) { s.fill(seen(at, line), colour) },
		func(at place, wide, thin float64, colour [3]byte, line ...vec) {
			s.stroke(seen(at, line), false, wide, thin, colour)
		},
		func(at place, colour [3]byte, wide float64, outline ...vec) {
			s.fill(seen(at, outline), colour)
			s.stroke(s.flat, true, wide, 0, sumiInk)
		}
}

func (s *sumi) draw() {
	view := s.view(s.t)
	project := s.project(view)
	body := func(p vec) vec { return s.onBody(p, s.held[actShoulders].now) }
	see, fill, line, both := s.tools(func(p vec) (x, y, far float64) { return project(body(p)) })
	seeHead, fillHead, lineHead, bothHead := s.tools(func(p vec) (x, y, far float64) { return project(s.onBody(p, 0)) })
	seeRoom, _, _, _ := s.tools(project)
	s.begin(float64(s.steps / 20))

	s.drawWall(see, seeHead)

	// The hair behind, with the bun and the brush that holds it.
	bun := func(p vec) vec { return s.onHead(p.add(vec{.25 * s.held[actLoose+2].now, 0, 0})) }
	bothHead(bun, sumiInk, 5, sumiBun...)
	lineHead(bun, 6, .3, sumiInk, vec{.46, 6.12, -.1}, vec{.57, 6.17, -.1})
	lineHead(bun, 5, .3, sumiInk, vec{.13, 6.14, -.1}, vec{.05, 6.23, -.1})
	stick := []vec{{.06, 5.90, -.02}, {.54, 6.27, -.12}}
	lineHead(bun, 17, 0, sumiInk, stick...)
	lineHead(bun, 8, 0, sumiRed, stick...)
	lineHead(bun, 17, 0, sumiInk, vec{.53, 6.262, -.12}, vec{.59, 6.308, -.12})
	lineHead(bun, 8, 0, sumiCloth, vec{.54, 6.27, -.12}, vec{.58, 6.30, -.12})
	fillHead(s.onHair, sumiInk, sumiBack...)
	fillHead(s.onHair, sumiDeep, vec{-.36, 4.9, -.2}, vec{-.38, 4.36, -.2}, vec{-.38, 4.36, -.2}, vec{.36, 4.36, -.2}, vec{.36, 4.36, -.2}, vec{.38, 4.9, -.2})

	neck := func(p vec) vec { return p.to(s.onHead(p), smooth((p[1]-4.35)/.5)) }
	fill(neck, sumiSkin, sumiNeck...)
	fill(neck, sumiPink, vec{-.155, 4.9, .05}, vec{-.155, 4.9, .05}, vec{-.155, 4.60, .06}, vec{-.02, 4.50, .16}, vec{.155, 4.62, .06}, vec{.155, 4.9, .05}, vec{.155, 4.9, .05})
	line(neck, 5, .2, sumiInk, vec{-.155, 4.85, .05}, vec{-.15, 4.62, .05}, vec{-.22, 4.46, .05}, vec{-.34, 4.40, .04})
	line(neck, 5, .2, sumiInk, vec{.155, 4.85, .05}, vec{.15, 4.62, .05}, vec{.22, 4.46, .05}, vec{.34, 4.40, .04})
	s.drawClothes(fill, line, both)

	// The arm that holds the phone ends beside it, so it follows each movement of the picture.
	hold := s.lens.at.add(view.at).add(vec{-.27, -.25, -.06})
	from := body(vec{-.44, 4.24, .06})
	middle, long := from.to(hold, .5), hold.sub(from).length()
	elbow := middle.add(vec{-.35, -.94, 0}.times(math.Sqrt(max(.01, .98*.98-long*long/4))))
	edge := .95 // where it leaves what the lens can see
	for ; edge > .1 && s.lens.at[2]+view.at[2]-elbow.to(hold, edge)[2] < .4; edge -= .05 {
	}
	s.drawArm(seeRoom, from, elbow, elbow.to(hold, edge), nil)

	s.drawHead(fillHead, lineHead, bothHead)
	var wrist vec
	from, elbow, wrist = joints(&s.held)
	s.drawArm(see, from.add(vec{0, -.14, 0}), elbow, wrist, s.drawHand(see))
	s.drawSign(seeHead)
}

var (
	sumiBun  = []vec{{.10, 5.96, -.1}, {.10, 6.13, -.1}, {.21, 6.24, -.1}, {.37, 6.22, -.1}, {.47, 6.08, -.1}, {.44, 5.90, -.1}, {.28, 5.84, -.1}}
	sumiBack = []vec{{0, 6.13, -.1}, {-.34, 6.05, -.1}, {-.57, 5.76, -.1}, {-.65, 5.35, -.1}, {-.66, 4.9, -.08}, {-.69, 4.44, 0}, {-.69, 4.44, 0}, {-.52, 4.36, .02}, {-.36, 4.37, 0}, {-.36, 4.37, 0},
		{.36, 4.37, 0}, {.36, 4.37, 0}, {.54, 4.35, .02}, {.70, 4.42, 0}, {.70, 4.42, 0}, {.66, 4.9, -.08}, {.65, 5.35, -.1}, {.57, 5.76, -.1}, {.34, 6.05, -.1}}
	sumiNeck = []vec{{-.155, 4.95, 0}, {-.155, 4.95, 0}, {-.15, 4.62, 0}, {-.22, 4.46, .04}, {-.36, 4.38, .04}, {-.36, 4.38, .04}, {-.2, 4.2, .1}, {.2, 4.2, .1}, {.36, 4.38, .04}, {.36, 4.38, .04}, {.22, 4.46, .04}, {.15, 4.62, 0}, {.155, 4.95, 0}, {.155, 4.95, 0}}

	sumiShirtShape = []vec{{-.27, 4.42, .05}, {-.27, 4.42, .05}, {-.16, 4.31, .16}, {0, 4.27, .20}, {.16, 4.31, .16}, {.27, 4.42, .05}, {.27, 4.42, .05}, {.52, 4.35, .02}, {.58, 4.18, 0}, {.53, 3.9, .02}, {.58, 3.4, .04}, {.72, 2.2, .04}, {.72, 2.2, .04},
		{-.72, 2.2, .04}, {-.72, 2.2, .04}, {-.58, 3.4, .04}, {-.53, 3.9, .02}, {-.58, 4.18, 0}, {-.52, 4.35, .02}}
	sumiThorns = []vec{ // half of the print; the other one is its reflection
		{0, 4.10, .27}, {.025, 4.04, .27}, {.09, 4.085, .27}, {.115, 4.17, .26}, {.14, 4.09, .26}, {.20, 4.10, .25}, {.265, 4.18, .22}, {.24, 4.075, .23}, {.36, 4.075, .19}, {.25, 4.03, .24},
		{.30, 3.92, .23}, {.21, 3.985, .26}, {.185, 3.74, .28}, {.165, 3.975, .27}, {.11, 3.97, .28}, {.085, 3.86, .29}, {.065, 3.98, .28}, {.02, 4.0, .28}, {0, 3.92, .29}}

	sumiSkull  = []vec{{-.49, 5.02, .10}, {-.52, 5.3, .06}, {-.46, 5.6, .1}, {0, 5.75, .3}, {.46, 5.6, .1}, {.52, 5.3, .06}, {.47, 5.02, .10}, {.38, 4.86, .17}, {.22, 4.72, .27}, {.05, 4.655, .33}, {-.05, 4.655, .33}, {-.24, 4.72, .27}, {-.41, 4.86, .17}}
	sumiCrown  = []vec{{-.58, 5.22, .10}, {-.58, 5.22, .10}, {-.60, 5.55, .06}, {-.46, 5.92, .02}, {-.2, 6.10, 0}, {.05, 6.14, 0}, {.3, 6.06, 0}, {.52, 5.82, .02}, {.60, 5.45, .04}, {.58, 5.18, .06}, {.58, 5.18, .06}, {.49, 5.30, .18}, {.46, 5.52, .30}, {.46, 5.52, .30}, {0, 5.60, .44}, {-.42, 5.52, .30}, {-.42, 5.52, .30}, {-.47, 5.28, .22}}
	sumiFringe = [][]vec{ // the locks, from the left of the picture; what is left between them is skin
		{{-.50, 5.56, .22}, {-.50, 5.56, .22}, {-.49, 5.20, .20}, {-.49, 5.20, .20}, {-.31, 5.27, .36}, {-.31, 5.27, .36}, {-.29, 5.62, .36}, {-.29, 5.62, .36}},
		{{-.32, 5.66, .36}, {-.32, 5.66, .36}, {-.285, 5.285, .38}, {-.285, 5.285, .38}, {-.02, 5.325, .45}, {-.02, 5.325, .45}, {.0, 5.66, .44}, {.0, 5.66, .44}},
		{{-.04, 5.66, .44}, {-.04, 5.66, .44}, {.035, 5.33, .45}, {.035, 5.33, .45}, {.27, 5.29, .39}, {.27, 5.29, .39}, {.26, 5.66, .38}, {.26, 5.66, .38}},
		{{.20, 5.66, .38}, {.20, 5.66, .38}, {.31, 5.27, .37}, {.31, 5.27, .37}, {.50, 5.16, .20}, {.50, 5.16, .20}, {.52, 5.56, .20}, {.52, 5.56, .20}},
	}
	sumiLock = []vec{{-.44, 5.5, .2}, {-.60, 5.4, .02}, {-.625, 4.95, .06}, {-.655, 4.30, .16}, {-.655, 4.30, .16}, {-.57, 4.20, .2}, {-.57, 4.20, .2}, {-.545, 4.36, .2}, {-.545, 4.36, .2}, {-.47, 4.24, .22}, {-.47, 4.24, .22}, {-.43, 4.7, .22}, {-.42, 5.1, .24}}
	sumiThin = []vec{{.44, 5.5, .28}, {.52, 5.2, .22}, {.505, 4.86, .22}, {.45, 4.52, .24}, {.45, 4.52, .24}, {.44, 4.86, .26}, {.42, 5.2, .30}}
	sumiSide = []vec{{.56, 5.5, 0}, {.65, 5.1, 0}, {.67, 4.7, .04}, {.71, 4.26, .1}, {.71, 4.26, .1}, {.60, 4.20, .12}, {.53, 4.24, .14}, {.53, 4.24, .14}, {.56, 4.7, .06}, {.56, 5.0, .02}}
	sumiEar  = []vec{{.47, 5.16, .04}, {.55, 5.21, .0}, {.61, 5.13, -.02}, {.585, 4.98, .0}, {.52, 4.89, .03}, {.46, 4.92, .06}}
)

type (
	filler  func(at place, colour [3]byte, line ...vec)
	liner   func(at place, wide, thin float64, colour [3]byte, line ...vec)
	inkling func(at place, colour [3]byte, wide float64, outline ...vec)
)

func (s *sumi) drawHead(fill filler, line liner, both inkling) {
	face := sumiFaces[s.face]
	both(s.onHair, sumiInk, 3, sumiSide...)
	both(s.onHead, sumiSkin, 5, sumiEar...)
	line(s.onHead, 3, .5, sumiPink, vec{.52, 5.13, .02}, vec{.56, 5.08, .02}, vec{.53, 4.99, .03})
	both(s.onHead, sumiSkin, 7, sumiSkull...)

	// The nose is a touch of pink, and so are the cheeks.
	line(s.onHead, 9, .2, sumiPink, onFace(-.012, 4.955), onFace(.018, 4.95))
	blush := 3.0
	if s.face == "avergonzada" || s.face == "enamorada" {
		blush = 5
	}
	for side := -1.0; side <= 1; side += 2 {
		for k := range 3 {
			x := side*.29 + .042*float64(k-1)
			line(s.onHead, blush, .2, sumiRed, onFace(x+.014, 4.945), onFace(x-.014, 4.90))
		}
	}
	for side := -1.0; side <= 1; side += 2 {
		s.drawEye(side, face, fill, line)
	}
	s.drawMouth(fill, line)

	// The hair in front, in one blot.
	fill(s.onHead, sumiInk, sumiCrown...)
	for i, lock := range sumiFringe {
		swing := .10 * (s.held[actLoose+1].now - s.held[actYaw].now) * float64(1+i%2)
		fill(func(p vec) vec { p[0] += swing * max(0, 5.6-p[1]) / .3; return s.onHead(p) }, sumiInk, lock...)
	}
	both(s.onHair, sumiInk, 3, sumiLock...)
	both(s.onHair, sumiInk, 2, sumiThin...)
	swing := 1.2 * (s.held[actLoose+2].now - s.held[actRoll].now)
	var hoop []vec
	for i := range 13 {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / 12)
		hoop = append(hoop, vec{.575 + .10*sin + swing*.1*(1-cos), 4.775 + .13*cos, .06})
	}
	line(s.onHead, 10, 0, sumiInk, hoop...)
	line(s.onHead, 5, 0, sumiShade, hoop...)
	line(s.onHair, 3, .8, sumiInk, vec{-.62, 5.0, .1}, vec{-.70, 4.6, .14}, vec{-.72, 4.30, .16})
	line(s.onHair, 3, .8, sumiInk, vec{.68, 4.9, .04}, vec{.755, 4.5, .1}, vec{.745, 4.27, .1})
	// Its light: strokes of an almost dry brush.
	for _, l := range [][]vec{{{-.46, 5.70, .06}, {-.42, 5.82, .05}}, {{-.40, 5.68, .10}, {-.35, 5.84, .08}}, {{-.335, 5.72, .12}, {-.30, 5.81, .11}}, {{.40, 5.78, .06}, {.44, 5.67, .08}}, {{.34, 5.82, .08}, {.38, 5.70, .1}}} {
		line(s.onHead, 6, .4, sumiGrey, l...)
	}
	line(s.onHead, 6, 0, sumiGrey, vec{-.265, 5.745, .13}, vec{-.262, 5.748, .13})
}

func (s *sumi) drawEye(side float64, f sumiFace, fill filler, line liner) {
	const middle, high, half, tall = .215, 5.085, .118, .115
	// dx goes outwards, so both eyes are the same drawing.
	at := func(dx, dy float64) vec { return onFace(side*(middle+dx*half), high+dy*tall) }
	brow := func() {
		y := 1.42 + .42*f.brow
		line(s.onHead, 4, .5, sumiInk, at(-.62, y-.45*f.angry), at(.1, y+.12), at(.78, y+.22*f.angry-.06))
	}
	open, kind := f.open, f.eyes
	switch s.shut {
	case 1:
		open = min(open, .35)
	case 2:
		kind = "shut"
	}
	if kind == "wink" && side < 0 {
		kind = ""
	}
	switch kind {
	case "happy", "wink":
		line(s.onHead, 6, .45, sumiInk, at(-.95, -.22), at(-.5, .28), at(0, .45), at(.55, .28), at(1.02, -.28))
		brow()
		return
	case "shut":
		line(s.onHead, 6, .4, sumiInk, at(-.92, .0), at(-.4, -.30), at(.2, -.38), at(.72, -.2), at(1.02, .08))
		line(s.onHead, 3, .5, sumiInk, at(.62, -.30), at(.80, -.62))
		line(s.onHead, 3, .5, sumiInk, at(.92, -.12), at(1.18, -.36))
		brow()
		return
	}
	// The iris is a blot cut by the lids.
	lid := func(dx float64) float64 { return open*(1-.55*dx*dx) + (f.slant*dx+.05*dx)*1.1 - .1 }
	under := func(dx float64) float64 { return -.98 + .25*dx*dx + f.low }
	centre := point{side*f.look[0]*.32 - .04, f.look[1]*.4 - .06}
	disc := func(wide, tall float64) (round []vec) {
		for i := range 14 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / 14)
			dx := centre[0] + wide*cos
			round = append(round, at(dx, max(under(dx), min(lid(dx), centre[1]+tall*sin))))
		}
		return round
	}
	if open > 1.1 { // all the eye is seen
		line(s.onHead, 3, .3, sumiInk, at(-.80, -.4), at(-.45, -.92), at(.1, -1.06), at(.62, -.88), at(.92, -.35))
	}
	if kind == "heart" {
		x, y := centre[0], centre[1]
		fill(s.onHead, sumiRed, at(x, y-.85), at(x, y-.85), at(x-.66, y+.08), at(x-.46, y+.62), at(x-.1, y+.55), at(x, y+.32), at(x, y+.32), at(x+.1, y+.55), at(x+.46, y+.62), at(x+.66, y+.08))
		line(s.onHead, 5, 0, sumiSkin, at(x-.32, y+.26), at(x-.31, y+.27))
	} else {
		fill(s.onHead, sumiInk, disc(.62*f.pupil, .92*f.pupil)...)
		if kind == "star" {
			var star []vec
			for i := range 8 {
				sin, cos := math.Sincos(math.Pi * float64(i) / 4)
				r := .52
				if i%2 == 1 {
					r = .18
				}
				p := at(centre[0]+r*cos, centre[1]+.05+1.2*r*sin)
				star = append(star, p, p)
			}
			fill(s.onHead, ink(0xffd23e), star...)
		} else if y := min(centre[1]+.24, lid(centre[0])-.34); open > .3 { // the light comes from the same side in both
			x := centre[0] - side*.16
			line(s.onHead, 7*f.pupil, 0, sumiSkin, at(x, y), at(x+.02, y))
		}
	}
	line(s.onHead, 6.5, .45, sumiInk, at(-.92, lid(-.92)-.05), at(-.45, lid(-.45)), at(.1, lid(.1)), at(.62, lid(.62)), at(1.0, lid(1.0)-.05), at(1.24, lid(1.24)+.02))
	line(s.onHead, 3, .5, sumiInk, at(.35, under(.35)-.05), at(.78, under(.78)+.04))
	line(s.onHead, 2.5, .3, sumiInk, at(.96, -.46), at(1.16, -.66))
	brow()
}

func (s *sumi) drawMouth(fill filler, line liner) {
	const high = 4.80
	m := s.lips
	at := func(k, y float64) vec { // k goes from one corner, -1, to the other
		return onFace(k*m.wide, high+m.lift*(k*k-.4)+m.skew*k*m.wide*.4+y)
	}
	if m.open < .012 {
		line(s.onHead, 4.5, .35, sumiInk, at(-1, 0), at(-.5, 0), at(0, 0), at(.5, 0), at(1, 0))
		return
	}
	var upper, lower, teeth, tongue []vec
	for i := range 9 {
		k := math.Sin(math.Pi / 2 * (float64(i)/4 - 1))
		tall := m.open * math.Sqrt(max(0, 1-math.Pow(math.Abs(k), 2.4)))
		top, bottom := .32*tall, -.68*tall
		upper, lower = append(upper, at(k, top)), append(lower, at(k, bottom))
		teeth = append(teeth, at(k, max(bottom, top-.024)))
		tongue = append(tongue, at(k, min(top, bottom+max(0, .42*m.open*(1-1.5*k*k)))))
	}
	between := func(a, b []vec) []vec {
		b = slices.Clone(b)
		slices.Reverse(b)
		return append(slices.Clone(a), b...)
	}
	whole := between(upper, lower)
	fill(s.onHead, sumiDark, whole...)
	if m.open > .05 {
		fill(s.onHead, sumiTongue, between(tongue, lower)...)
	}
	if m.wide > .07 {
		fill(s.onHead, sumiSkin, between(upper, teeth)...)
	}
	line(s.onHead, 4.5, 0, sumiInk, append(whole, whole[0])...)
}

// drawClothes: a wide shirt with a print. The phone is too near to see more.
func (s *sumi) drawClothes(fill filler, line liner, both inkling) {
	both(still, sumiShirt, 7, sumiShirtShape...)
	fill(still, sumiShadow, vec{.40, 4.2, .12}, vec{.44, 3.95, .14}, vec{.30, 3.72, .22}, vec{.34, 3.3, .21}, vec{.28, 2.2, .2}, vec{.28, 2.2, .2}, vec{.70, 2.2, .05}, vec{.70, 2.2, .05}, vec{.56, 3.4, .05}, vec{.52, 3.9, .03}, vec{.56, 4.15, .02})
	line(still, 9, 0, sumiInk, vec{-.27, 4.42, .05}, vec{-.16, 4.31, .16}, vec{0, 4.27, .2}, vec{.16, 4.31, .16}, vec{.27, 4.42, .05})
	line(still, 3, .2, sumiLight, vec{-.29, 4.37, .06}, vec{-.17, 4.265, .17}, vec{0, 4.225, .21}, vec{.17, 4.265, .17}, vec{.29, 4.37, .06})
	line(still, 5, .7, sumiInk, vec{-.47, 4.02, .08}, vec{-.38, 3.90, .18}, vec{-.36, 3.76, .22})
	line(still, 5, .7, sumiInk, vec{-.42, 3.55, .15}, vec{-.33, 3.40, .22}, vec{-.31, 3.2, .24})
	line(still, 5, .7, sumiInk, vec{.20, 3.62, .27}, vec{.13, 3.42, .29}, vec{.15, 3.15, .29})

	var thorns []vec
	for i := range sumiThorns {
		p := sumiThorns[i]
		thorns = append(thorns, p, p)
	}
	for i := len(sumiThorns) - 1; i >= 0; i-- {
		p := sumiThorns[i]
		p[0] = -p[0]
		if i%2 == 0 { // by hand, no two thorns are the same
			p[1] -= .02
		}
		thorns = append(thorns, p, p)
	}
	fill(still, sumiCloth, thorns...)
	for side := -1.0; side <= 1; side += 2 { // two eyes that look
		fill(still, sumiShirt, vec{side * .07, 4.02, .27}, vec{side * .07, 4.02, .27}, vec{side * .13, 4.055, .27}, vec{side * .215, 4.055, .25}, vec{side * .215, 4.055, .25}, vec{side * .15, 4.0, .27})
	}
}

// sleeve covers the top of an arm. Its end is a wide ring, which is seen from inside when it looks at the camera.
func (s *sumi) sleeve(see func(vec) (point, float64), from, to vec, end float64, facing bool, arm func()) {
	const top = .15
	a, sizeA := see(from)
	b, sizeB := see(to)
	dx, dy := b[0]-a[0], b[1]-a[1]
	long := max(1, math.Hypot(dx, dy))
	dx, dy = dx/long, dy/long
	way := to.sub(from).unit(vec{0, -1, 0})
	deep := max(.12, math.Abs(way[2])) // how round the ring looks
	ring := func(angle float64) point {
		sin, cos := math.Sincos(angle)
		u, v := end*sizeB*cos, end*sizeB*deep*sin
		return point{b[0] - dy*u + dx*v, b[1] + dx*u + dy*v}
	}
	ra := top * sizeA
	shape := []point{{a[0] - dx*ra*.8, a[1] - dy*ra*.8}, {a[0] - dy*ra, a[1] + dx*ra}, ring(0), ring(0)}
	for i := 1; i < 8; i++ {
		shape = append(shape, ring(math.Pi*float64(i)/8))
	}
	shape = append(shape, ring(math.Pi), ring(math.Pi), point{a[0] + dy*ra, a[1] - dx*ra})
	s.fill(shape, sumiShirt)
	// The shade is on the right or below, whichever way the arm goes.
	dark := 1.0
	if -dy+dx < 0 {
		dark = -1
	}
	edge := func(t, k float64) point {
		w := (ra + (end*sizeB-ra)*t) * k * dark
		return point{a[0] + dx*long*t - dy*w, a[1] + dy*long*t + dx*w}
	}
	s.fill([]point{edge(.1, .9), edge(.1, .9), edge(1, 1), edge(1, 1), edge(1, .45), edge(1, .45), edge(.6, .6)}, sumiShadow)
	// The seam with the shirt is not drawn: the outer side starts at the shoulder, and the inner one in the armpit.
	outer, inner := 0.0, math.Pi
	if -dy*(b[0]-180)+dx*(b[1]-320) < 0 {
		outer, inner = inner, outer
	}
	k := math.Cos(outer)
	s.stroke([]point{{a[0] - dx*ra*.7 - dy*ra*.75*k, a[1] - dy*ra*.7 + dx*ra*.75*k}, {a[0] - dy*ra*k, a[1] + dx*ra*k}, ring(outer)}, false, 7, 0, sumiInk)
	s.stroke([]point{{a[0] + .45*dx*long + dy*ra*k*1.1, a[1] + .45*dy*long - dx*ra*k*1.1}, ring(inner)}, false, 7, .2, sumiInk)
	var rim [9]point
	for i := range rim {
		rim[i] = ring(math.Pi * float64(i) / 8)
	}
	s.stroke(rim[:], false, 7, 0, sumiInk)
	if facing {
		var hole [14]point
		for i := range hole {
			hole[i] = ring(2 * math.Pi * float64(i) / float64(len(hole)))
		}
		s.fill(hole[:], sumiShadow)
		s.stroke(hole[:], true, 6, 0, sumiInk)
		arm()
		// The arm comes out of the dark.
		var dark []point
		for i := range 9 {
			dark = append(dark, ring(math.Pi*(1+float64(i)/8)))
		}
		dark = append(dark, dark[8])
		for i := range 5 {
			p := ring(math.Pi * float64(i+1) / 6)
			dark = append(dark, point{b[0] + .35*(p[0]-b[0]) - dy*end*sizeB*.6*math.Cos(math.Pi*float64(i+1)/6), b[1] + .35*(p[1]-b[1]) + dx*end*sizeB*.6*math.Cos(math.Pi*float64(i+1)/6)})
		}
		dark = append(dark, dark[0])
		s.fill(dark, sumiShadow)
		s.stroke(dark[:9], false, 6, 0, sumiInk)
	} else {
		var hem [7]point
		for i := range hem {
			p := ring(math.Pi * (.06 + .88*float64(i)/6))
			hem[i] = point{p[0] - dx*8, p[1] - dy*8}
		}
		s.stroke(hem[:], false, 3, .2, sumiLight)
	}
}

// drawArm draws a bare arm with its sleeve. The hand comes in two parts: what surrounds it, and the hand.
func (s *sumi) drawArm(see func(vec) (point, float64), from, elbow, wrist vec, hand *sumiHand) {
	thick := func(line []vec, radius []float64, more float64) {
		var at [5]point
		var size [5]float64
		for i := range line {
			at[i], size[i] = see(line[i])
			size[i] = size[i]*radius[i] + more
		}
		s.limb(at[:len(line)], func(i int) float64 { return size[i] })
	}
	hem, open := from.to(elbow, .74), .25
	if hand == nil { // stretched, the cloth goes back
		hem, open = from.to(elbow, .42), .19
	}
	facing := hem.sub(from).unit(vec{})[2] > .68
	start := .3
	if facing {
		start = .72
		if hand == nil {
			start = .40
		}
	}
	upper, wide := []vec{from.to(elbow, start), from.to(elbow, .75), elbow}, []float64{.120, .116, .104}
	if hand == nil { // nothing of it is folded: one piece, up to where it leaves the picture
		upper, wide = append(upper, elbow.to(wrist, .5), wrist), append(wide, .104, .090)
	}
	arm := func() {
		thick(upper, wide, 4)
		s.paint(s.frame, sumiInk)
		thick(upper, wide, 0)
		s.paint(s.frame, sumiSkin)
	}
	if !facing {
		arm()
		thick([]vec{hem, from.to(elbow, .84)}, []float64{.098, .09}, 0) // the shade of the sleeve
		s.paint(s.frame, sumiPink)
	}
	s.sleeve(see, from, hem, open, facing, arm)
	if hand == nil {
		return
	}
	fore, thin := []vec{elbow, elbow.to(wrist, .3), elbow.to(wrist, .7), wrist}, []float64{.104, .114, .094, sumiWrist}
	thick([]vec{elbow.to(wrist, .16), fore[1], fore[2], wrist}, []float64{.108, .114, .094, sumiWrist}, 4)
	hand.around()
	s.paint(s.frame, sumiInk)
	thick(fore, thin, 0)
	s.paint(s.frame, sumiSkin)
	hand.draw()
}

// sumiHand is the free hand ready to be drawn: its outline goes together with the one of the arm.
type sumiHand struct{ around, draw func() }

const sumiWrist = .080 // half of its thickness

func (s *sumi) drawHand(see func(vec) (point, float64)) *sumiHand {
	h, fingers := s.freeHand()
	type bone struct {
		line  [7]point // one more between each two joints
		thick [7]float64
		far   float64
	}
	var bones [5]bone
	for i, f := range fingers {
		b := &bones[i]
		for k := range b.line {
			p, thick := f.line[k/2], f.thick[k/2]
			if k%2 == 1 {
				p, thick = p.to(f.line[k/2+1], .5), (thick+f.thick[k/2+1])/2
			}
			q, size := see(p)
			b.line[k], b.thick[k] = q, thick*size
			b.far += size
		}
	}
	at := func(along, side, out float64) point { q, _ := see(h.at(along, side, out)); return q }
	_, size := see(h.at(.5, 0, 0))
	size *= h.long
	_, elbow, wrist := joints(&s.held)
	facing := s.lens.at.sub(h.at(.5, 0, 0)).unit(vec{}).dot(h.palm) // more than 0 if the palm is seen

	// The palm is one flat shape, from the wrist to the knuckles, and its outline is what surrounds it from any side.
	rings := [6]struct{ along, side, half float64 }{{.02, 0, .27}, {.20, .02, .33}, {.45, .01, .385}, {.70, 0, .40}, {.88, .01, .385}, {.97, .03, .30}}
	palm := func(more float64) {
		var points []point
		for _, ring := range rings {
			for k := range 10 {
				sin, cos := math.Sincos(2 * math.Pi * float64(k) / 10)
				points = append(points, at(ring.along, ring.side+ring.half*cos, .15*sin))
			}
		}
		points = hull(points)
		s.shape(points)
		if more > 0 {
			s.limb(append(points, points[0]), func(int) float64 { return more })
		}
		for i := range 4 {
			s.round(bones[i].line[0], bones[i].thick[0]+more)
		}
		a, _ := see(elbow.to(wrist, .9))
		s.limb([]point{a, at(0, 0, 0), at(.3, 0, 0)}, func(k int) float64 { return [3]float64{sumiWrist * size / h.long, .26 * size, .30 * size}[k] + more })
		s.limb([]point{at(.16, .14, .03), bones[4].line[1], bones[4].line[2]}, func(k int) float64 { return (.19-.029*float64(k))*size + more })
	}
	web := func() { // the skin between the thumb and the hand
		s.shape([]point{at(.15, .2, .02), bones[4].line[2], at(.68, .42, .02), at(.85, .33, 0), at(.5, .1, 0)})
	}
	around := func() {
		palm(4)
		for i := range bones {
			b := &bones[i]
			s.limb(b.line[:], func(k int) float64 { return b.thick[k] + 4 })
		}
	}
	return &sumiHand{around, func() {
		away := fingers[1].folded // of the palm, what is seen
		order := []int{0, 1, 2, 3, 4}
		slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(bones[a].far, bones[b].far) })
		// A folded finger is on the side of the palm: behind the hand when its back is what is seen.
		behind := func(i int) bool { return facing < 0 && (fingers[i].folded > .5 || i == 4 && away > .5) }
		for _, i := range order {
			if behind(i) {
				b := &bones[i]
				s.limb(b.line[:], func(k int) float64 { return b.thick[k] + 1.7 })
				s.paint(s.frame, sumiInk)
				s.limb(b.line[:], func(k int) float64 { return b.thick[k] })
				s.paint(s.frame, sumiSkin)
			}
		}
		palm(0)
		s.paint(s.frame, sumiSkin)
		web()
		s.paint(s.frame, sumiSkin)
		if facing > .35 && away < .5 {
			s.stroke([]point{at(.86, .30, .12), at(.60, .16, .12), at(.34, .10, .12), at(.12, .13, .12)}, false, 3, .5, sumiPink)
			s.stroke([]point{at(.70, -.36, .12), at(.66, -.10, .12), at(.76, .12, .12)}, false, 3, .5, sumiPink)
		}
		if facing > 0 && away > .5 { // the thumb closes over the others
			order = []int{3, 2, 1, 0, 4}
		}
		for _, i := range order {
			if behind(i) {
				continue
			}
			b, f := &bones[i], fingers[i]
			first := 1 // the line that tells it from the others starts where it leaves the palm
			if i == 4 {
				first = 3
				if f.line[2].sub(h.at(0, 0, 0)).dot(h.palm) > .3*h.long { // closed over the fingers
					first = 2
				}
			}
			s.limb(b.line[first:], func(k int) float64 { return b.thick[k+first] + 1.7 })
			s.paint(s.frame, sumiInk)
			s.limb(b.line[max(0, first-1):], func(k int) float64 { return b.thick[k+max(0, first-1)] })
			s.paint(s.frame, sumiSkin)
			// The nail lies on the back of the finger, with skin around it.
			way := f.line[3].sub(f.line[2]).unit(h.along)
			back := h.back(way)
			if i == 4 {
				back = h.palm.times(-.7).to(h.palm, max(0, 2*away-1)).add(h.side.times(.7))
				back = back.sub(way.times(back.dot(way))).unit(h.side)
			}
			if back[2] < .25 {
				continue
			}
			var nail [2]point
			for k, t := range [2]float64{.55, .98} {
				nail[k], _ = see(f.line[2].to(f.line[3], t).add(back.times(.45 * f.thick[3])))
			}
			s.limb(nail[:], func(int) float64 { return .58 * b.thick[6] })
			s.paint(s.frame, sumiRed)
		}
	}}
}

// drawWall paints the colour of the moment. A new one opens from behind her, like a drop that falls on the paper.
func (s *sumi) drawWall(see, seeHead func(vec) (point, float64)) {
	age := s.t - s.since
	colour := s.wall
	if age < .4 {
		colour = s.was
	}
	c := ink(colour)
	for i := 0; i < len(s.frame.Pix); i += 4 {
		if i < s.frame.Stride {
			s.frame.Pix[i], s.frame.Pix[i+1], s.frame.Pix[i+2], s.frame.Pix[i+3] = c[0], c[1], c[2], 255
		} else {
			copy(s.frame.Pix[i:], s.frame.Pix[:i])
			i += i - 4
		}
	}
	if age < .4 && s.was != s.wall {
		at, _ := see(vec{0, 5.3, 0})
		r := 640 * math.Pow(age/.4, 1.4)
		var drop [28]point
		for i := range drop {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(len(drop)))
			k := r * (1 + .07*math.Sin(float64(i*i)*2.3))
			drop[i] = point{at[0] + k*cos, at[1] + k*sin}
		}
		s.fill(drop[:], ink(s.wall))
	}
	// Her shadow, hard as in a poster.
	shadow := func(see func(vec) (point, float64), line []vec, at place) {
		s.flat = s.flat[:0]
		for _, p := range line {
			q, _ := see(at(p).add(vec{.24, -.12, -sumiFar * .35}))
			s.flat = append(s.flat, q)
		}
		s.shape(s.smooth(s.flat, true))
	}
	shadow(seeHead, sumiBack, s.onHair)
	shadow(seeHead, sumiBun, s.onHead)
	shadow(see, sumiShirtShape, still)
	if age > .2 { // the drop already covers it
		colour = s.wall
	}
	dark := ink(colour)
	for i := range dark {
		dark[i] = byte(float64(dark[i]) * .80)
	}
	s.paint(s.frame, dark)
}
