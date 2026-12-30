package main

import (
	"cmp"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
)

// actor is the acting, without a drawing: where the head, the body and the free arm are, which lips the voice asks for
// and how the phone in the other hand moves. A character embeds one and only has to say how it is drawn (noa.go, sumi.go, nela.go, vera.go, mora.go).
// Units: a shoulder is .42 from the middle; up is y, she looks at +z, and -x is the left of the picture.

const (
	actHold          = 10       // steps that a pose lasts if nobody says otherwise: twelve in a second
	actUpper, actFor = .90, .80 // the arm and the forearm of who does not say otherwise
)

var (
	actNeck     = vec{0, 4.8, -.06}
	actWaist    = vec{0, 3.2, 0}
	actShoulder = [2]vec{{-.42, 4.4, 0}, {.43, 4.40, -.02}}
)

// actMood is what a face does to the rest of her.
type actMood struct {
	mouths              int     // which lips she speaks with: 0 sad, 1 calm, 2 glad
	pitch, yaw, roll    float64 // of the head: down, to her left and towards the left of the picture
	shoulders, lively   float64 // how much they rise, and how much she moves
	resting, restingToo string  // what the free arm does if nobody asks for anything
}

var actMoods = map[string]actMood{
	"neutral": {1, .02, .04, .05, 0, 1, "", ""}, "alegre": {2, -.08, 0, .06, .03, 1.5, "relajada", "expectante"},
	"pensando": {1, -.08, .16, -.08, 0, .6, "pensativa", ""}, "sorprendido": {1, -.06, 0, 0, .08, 1, "susto", ""},
	"atento": {2, .04, 0, .09, 0, .9, "escucha", "relajada"}, "guino": {2, .02, -.06, .13, .02, 1.1, "relajada", ""},
	"aburrido": {1, .06, -.12, .14, -.03, .5, "apatica", ""}, "emocionado": {2, -.09, 0, 0, .07, 1.9, "celebra", "expectante"},
	"confundido": {1, .02, .10, -.15, .02, .8, "encoge", "pensativa"}, "picara": {2, .10, -.10, .10, 0, .9, "relajada", ""},
	"triste": {0, .16, -.06, .08, -.04, .5, "apatica", ""}, "preocupada": {0, .06, .05, -.07, .05, .9, "expectante", ""},
	"asustada": {0, -.02, .08, -.04, .11, 1.3, "susto", ""}, "avergonzada": {0, .16, .14, .10, .06, .7, "expectante", ""},
	"enamorada": {2, .04, 0, .15, .04, .8, "explica2", ""}, "orgullosa": {2, -.12, .05, .04, .02, .7, "relajada", "explica2"},
	"dormida": {1, .20, .04, .16, -.05, .2, "apatica", ""}, "enojada": {0, .12, 0, -.02, .04, 1.1, "relajada", "cruzados"},
}

// actPose is where the free hand goes, on the right of the picture. The arm bends to get there.
type actPose struct {
	wrist, elbow vec                         // the place, and the side where the elbow goes
	along, palm  vec                         // where the fingers point and where the palm looks
	index, rest  float64                     // how folded the fingers are, from 0 to 1
	spread       float64                     // between them
	shoulders    float64                     // how much they rise
	tilt         float64                     // of the head
	move         func(t float64) (of [3]vec) // of the wrist, the fingers and the palm
}

var actPoses = map[string]actPose{
	"apatica":  {wrist: vec{.80, 2.76, .16}, elbow: vec{1, 0, -.5}, along: vec{0, -1, .1}, palm: vec{-1, 0, .1}, index: .25, rest: .35, spread: .1},
	"relajada": {wrist: vec{.60, 3.62, .36}, elbow: vec{1, 0, -.5}, along: vec{-.62, -.64, .42}, palm: vec{-.4, .1, -.9}, index: .08, rest: .14, spread: .1},
	"cruzados": {wrist: vec{-.02, 3.74, .60}, elbow: vec{.96, -.2, -.2}, along: vec{-1, .12, .1}, palm: vec{0, 0, -1}, index: .2, rest: .25, spread: .1},
	"escucha":  {wrist: vec{.60, 4.72, .30}, elbow: vec{-.2, -1, 0}, along: vec{-.25, 1, -.1}, palm: vec{-.8, 0, .6}, index: .1, rest: .2, spread: .15, tilt: -.07},
	"pensativa": {wrist: vec{.24, 4.42, .66}, elbow: vec{.3, -.3, -.9}, along: vec{-.38, .9, -.12}, palm: vec{-.5, -.1, -.8}, index: .06, rest: 1, tilt: -.03,
		move: func(t float64) (of [3]vec) { of[1][0] = .10 * math.Max(0, math.Sin(5*t)); return }},
	"expectante": {wrist: vec{.30, 4.02, .66}, elbow: vec{1, -.7, 0}, along: vec{-.85, .5, .1}, palm: vec{-.7, 0, -.7}, index: .95, rest: 1,
		move: func(t float64) (of [3]vec) { of[0][1] = .025 * math.Sin(9*t); return }},
	"explica": {wrist: vec{.60, 4.24, .36}, elbow: vec{.4, -1, .1}, along: vec{.05, .97, .2}, palm: vec{-.35, .2, .9}, index: .12, rest: .22, spread: .5,
		move: func(t float64) (of [3]vec) { of[0] = vec{.05 * math.Sin(3.1*t), .04 * math.Sin(4.3*t)}; return }},
	"explica2": {wrist: vec{.40, 3.98, .56}, elbow: vec{.76, -.37, -.54}, along: vec{-.95, .4, .1}, palm: vec{0, -.1, -1}, index: .08, rest: .12, spread: .3},
	"ambas": {wrist: vec{.60, 4.26, .36}, elbow: vec{.4, -1, .1}, along: vec{.12, .95, .25}, palm: vec{-.2, .2, 1}, index: .05, rest: .1, spread: .8, shoulders: .03,
		move: func(t float64) (of [3]vec) { of[0] = vec{.06 * math.Sin(2.7*t), .05 * math.Sin(3.9*t)}; return }},
	"saluda": {wrist: vec{.58, 4.36, .50}, elbow: vec{.2, -1, .15}, along: vec{0, 1, .05}, palm: vec{0, 0, 1}, index: 0, rest: .03, spread: .8, tilt: .05,
		move: func(t float64) (of [3]vec) { s := math.Sin(11 * t); of[0][0], of[1][0] = .13*s, .28*s; return }},
	"encoge": {wrist: vec{.62, 4.18, .32}, elbow: vec{.25, -1, 0}, along: vec{.35, .9, .2}, palm: vec{-.1, .3, 1}, index: .12, rest: .2, spread: .6, shoulders: .13, tilt: -.10},
	"susto":  {wrist: vec{.42, 4.34, .70}, elbow: vec{.2, -.8, .54}, along: vec{-.18, 1, 0}, palm: vec{-.3, 0, 1}, index: .1, rest: .12, spread: .9, shoulders: .10},
	"celebra": {wrist: vec{.56, 4.50, .58}, elbow: vec{-.1, -.7, -.7}, along: vec{-.05, 1, .1}, palm: vec{-.4, 0, 1}, index: 1, rest: 1, shoulders: .04,
		move: func(t float64) (of [3]vec) { of[0][1] = .09 * math.Abs(math.Sin(7*t)); return }},
}

// bothHands are the poses for two free hands, with how far the second one is from where a mirror would put it: nobody
// does exactly the same with both. In the rest of them it stays down.
var bothHands = map[string]vec{
	"relajada": {.04, -.04, 0}, "explica": {.03, -.10, .05}, "ambas": {.05, -.05, 0}, "encoge": {.02, -.05, 0}, "susto": {.05, -.08, -.05},
	"celebra": {0, -.08, 0}, "expectante": {.02, -.03, 0}, "cruzados": {0, -.13, -.12},
}

// deskPoses are the ones that change before a laptop, where only what is over the chest is seen and both hands talk.
var deskPoses = map[string]actPose{
	"relajada": {wrist: vec{.40, 3.60, .50}, elbow: vec{.75, -.65, -.3}, along: vec{-.8, -.2, .5}, palm: vec{-.2, -.9, -.2}, index: .12, rest: .2, spread: .1},
	"cruzados": {wrist: vec{-.06, 4.02, .60}, elbow: vec{.9, -.6, -.1}, along: vec{-1, .10, 0}, palm: vec{0, 0, -1}, index: .2, rest: .25, spread: .1},
	"expectante": {wrist: vec{.27, 4.12, .66}, elbow: vec{.9, -.8, 0}, along: vec{-.72, .68, .1}, palm: vec{-.7, -.3, -.6}, index: .75, rest: .8,
		move: func(t float64) (of [3]vec) { of[0][1] = .02 * math.Sin(7*t); return }},
	"explica": {wrist: vec{.50, 4.16, .56}, elbow: vec{.6, -1, -.1}, along: vec{-.22, .80, .50}, palm: vec{-.95, .1, .25}, index: .10, rest: .24, spread: .45, // around what she tells
		move: func(t float64) (of [3]vec) {
			of[0] = vec{.07 * math.Sin(2.9*t), .06 * math.Sin(4.1*t), .04 * math.Sin(2.3*t)}
			of[1][0] = .14 * math.Sin(2.9*t-.6)
			return
		}},
	"explica2": {wrist: vec{.36, 4.06, .56}, elbow: vec{.76, -.6, -.4}, along: vec{-.95, .4, .1}, palm: vec{0, -.1, -1}, index: .08, rest: .12, spread: .3},
	"ambas": {wrist: vec{.70, 4.16, .46}, elbow: vec{.4, -1, -.1}, along: vec{.62, .62, .45}, palm: vec{-.35, .62, .70}, index: .05, rest: .16, spread: .7, shoulders: .03, // open
		move: func(t float64) (of [3]vec) { of[0] = vec{.08 * math.Sin(2.3*t), .06 * math.Sin(3.5*t)}; return }},
}

func otherPoses(poses map[string]actPose) map[string]actPose {
	other := map[string]actPose{}
	for name, pose := range poses {
		by, both := bothHands[name]
		if !both {
			pose = poses["apatica"]
		}
		pose.wrist = pose.wrist.add(by)
		other[name] = pose
	}
	return other
}

// mirrored is the same place on the other side of her.
func mirrored(p vec) vec { return vec{-p[0], p[1], p[2]} }

// The numbers of the body that move like springs.
const (
	actPitch = iota
	actYaw
	actRoll
	actLean // of the body
	actTurn
	actShoulders
	actBob
	actLoose // the hair: the pitch, the yaw and the roll of the head, late
	_
	_
	actIndex
	actRest
	actSpread
	actWrist   // and from here the wrist and the side of the elbow
	actSprings = actWrist + 6
)

// actHand is how the free hand is turned: where the fingers point and where the palm looks.
type actHand struct{ along, palm vec }

// What a real arm allows, in radians from the hand of a handshake: the forearm turns the palm up or down, and the wrist
// folds towards the palm or the back, and a little towards the thumb or the little finger.
var (
	wristTurn = [2]float64{-1.45, 1.45}
	wristFold = [2]float64{-1.05, 1.15}
	wristSway = [2]float64{-.50, .33}
)

// actView is where the phone is: away from its place, and turned.
type actView struct {
	at               vec
	yaw, pitch, roll float64
}

// actLens is where the phone is, how much it looks down, and the pixels of one unit seen from one unit away.
type actLens struct {
	at         vec
	tilt, zoom float64
	desk       [3]float64 // for a laptop instead of a phone: how high it is, how far, and how high it aims
	closer     float64    // how much more than that zoom is seen
}

// laptop is the camera over the screen of a computer on a table, before somebody sitting: lower than the eyes and looking
// up, with a lens that takes in less than the one of a phone. She is seen from the chest, and her head is almost half of
// the picture.
func (l actLens) laptop() actLens {
	const wide = 750 // 74 degrees from side to side
	l.at, l.tilt, l.closer = vec{0, l.desk[0], l.desk[1]}, math.Atan2(l.desk[0]-l.desk[2], l.desk[1]), wide/l.zoom
	return l
}

type actor struct {
	lens            actLens
	poses           map[string]actPose
	t               float64
	steps           int
	beat            int                // how many of them a pose lasts: few are fluid, and many jump
	now, held       [actSprings]spring // held is what is drawn, if a pose lasts more than a picture
	hand, heldHand  actHand
	fore, spin      vec // where the forearm goes, and how fast the hand turns
	face, body      string
	bodySince       float64
	blink           float64
	usual, accent   float64
	nod, look, lean float64 // the direction of the head for this phrase
	phrase          float64
	shut            int    // the eyelids: 0 open, 1 half and 2 closed
	mouth           string // the sound of the lips: one of lipSounds, "AA" for a loud A, or none at rest
	mouthSince      float64
	speaks          float64 // how lively the hand that holds the phone is
	choose          float64
	chosen          string
	seed            float64
	palmLong        float64
	upper, forearm  float64    // how long her bones are
	build           *handBuild // of her hands; nil is the usual one
	place           *room      // where she is, if it feels what she does
	other           *actor     // the arm on the left of the picture, if there is no phone to hold: only an arm, seen as in a mirror
}

func newActor(poses map[string]actPose, lens actLens) actor {
	lens.closer = 1
	if lying() {
		lens, poses = lens.laptop(), maps.Clone(poses)
		maps.Copy(poses, deskPoses)
	}
	n := actor{lens: lens, palmLong: .28, upper: actUpper, forearm: actFor, beat: actHold, poses: poses, seed: math.Floor(rand.Float64() * 1000), face: "neutral", body: "apatica", blink: 2}
	for i := range n.now {
		n.now[i].now = n.goal(i)
	}
	n.turnHand()
	n.held, n.heldHand = n.now, n.hand
	if lying() {
		o := n
		o.poses, o.seed = otherPoses(poses), n.seed+31
		n.other = &o
	}
	return n
}

// goal is where one of the springs goes.
func (n *actor) goal(i int) float64 {
	mood, pose := actMoods[n.face], n.poses[n.body]
	t, view := n.t, n.view(n.t-.15)
	idle := func(speed, much float64) float64 { return much * mood.lively * noise(t*speed, n.seed+float64(i)) }
	var of [3]vec
	if pose.move != nil && i >= actWrist {
		of = pose.move(t - n.bodySince)
	}
	switch {
	case i == actPitch:
		return mood.pitch + n.nod + idle(.5, .035) - .35*view.at[1]
	case i == actYaw:
		return mood.yaw + n.look + idle(.4, .06) + .35*view.at[0]
	case i == actRoll:
		return mood.roll + pose.tilt + n.lean + idle(.35, .04)
	case i == actLean:
		return .35*n.lean + idle(.3, .025)
	case i == actTurn:
		return .3*n.look + idle(.25, .05)
	case i == actShoulders:
		return mood.shoulders + pose.shoulders + .012*math.Sin(1.65*t)
	case i == actBob:
		return .015 * math.Sin(1.65*t)
	case i < actIndex:
		return n.now[i-actLoose].now
	case i == actIndex:
		return pose.index
	case i == actRest:
		return pose.rest
	case i == actSpread:
		return pose.spread
	case i < actWrist+3:
		return pose.wrist[i-actWrist] + of[0][i-actWrist] + idle(.45, .02)
	}
	return pose.elbow[i-actWrist-3]
}

// joints bends the free arm so that the hand gets to its place.
func (n *actor) joints(now *[actSprings]spring) (from, elbow, wrist vec) {
	get := func(i int) vec { return vec{now[i].now, now[i+1].now, now[i+2].now} }
	from = actShoulder[1]
	reach := get(actWrist).sub(from)
	way := reach.unit(vec{0, -1, 0})
	long := max(.35, min(.995*(n.upper+n.forearm), reach.length()))
	along := (long*long + n.upper*n.upper - n.forearm*n.forearm) / (2 * long)
	side := get(actWrist + 3)
	side = side.sub(way.times(side.dot(way))).unit(vec{1, 0, 0})
	elbow = from.add(way.times(along)).add(side.times(math.Sqrt(max(0, n.upper*n.upper-along*along))))
	return from, elbow, from.add(way.times(long))
}

// rolled turns a direction around an axis, by as many radians as its length.
func rolled(v, by vec) vec {
	angle := by.length()
	if angle < 1e-9 {
		return v
	}
	axis := by.times(1 / angle)
	sin, cos := math.Sincos(angle)
	return v.times(cos).add(axis.cross(v).times(sin)).add(axis.times(axis.dot(v) * (1 - cos)))
}

// between is the turn, as rolled takes it, that goes from one direction to another.
func between(a, b vec) vec {
	axis := a.cross(b)
	return axis.unit(vec{}).times(math.Atan2(axis.length(), a.dot(b)))
}

// inReach keeps a left hand within what the arm allows. The elbow is a hinge: it says where the thumb is at rest.
func (h actHand) inReach(upper, fore vec) actHand {
	up := upper.times(-1)
	up = up.sub(fore.times(up.dot(fore))).unit(fore.cross(vec{1, 0, 0}))
	in := fore.cross(up)
	palm := h.palm.sub(h.along.times(h.palm.dot(h.along))).unit(in)
	flat := palm.sub(fore.times(palm.dot(fore))).unit(in)
	limit := func(angle float64, to [2]float64) (sin, cos float64) {
		return math.Sincos(max(to[0], min(to[1], angle)))
	}

	fold := math.Asin(max(-1, min(1, -palm.dot(fore))))
	sway := math.Atan2(h.along.dot(flat.cross(fore)), h.along.dot(fore.times(math.Cos(fold)).add(flat.times(math.Sin(fold)))))
	sin, cos := limit(math.Atan2(flat.dot(up), flat.dot(in)), wristTurn)
	flat = in.times(cos).add(up.times(sin))
	sin, cos = limit(fold, wristFold)
	along := fore.times(cos).add(flat.times(sin))
	palm = flat.times(cos).sub(fore.times(sin))
	sin, cos = limit(sway, wristSway)
	return actHand{along.times(cos).add(flat.cross(fore).times(sin)), palm}
}

// turnHand carries the hand with the forearm and turns it towards what the pose asks for, so it never goes through itself.
func (n *actor) turnHand() {
	pose := n.poses[n.body]
	var of [3]vec
	if pose.move != nil {
		of = pose.move(n.t - n.bodySince)
	}
	from, elbow, wrist := n.joints(&n.now)
	upper, fore := elbow.sub(from).unit(vec{0, -1, 0}), wrist.sub(elbow).unit(vec{0, -1, 0})
	goal := actHand{pose.along.add(of[1]).unit(fore), pose.palm.add(of[2])}.inReach(upper, fore)
	if n.fore == (vec{}) {
		n.hand = goal
	} else {
		carried := between(n.fore, fore)
		n.hand = actHand{rolled(n.hand.along, carried), rolled(n.hand.palm, carried)}
	}
	n.fore = fore
	h := n.hand
	a, b := h.along.cross(h.palm), goal.along.cross(goal.palm)
	turn := h.along.cross(goal.along).add(h.palm.cross(goal.palm)).add(a.cross(b))
	angle := math.Acos(max(-1, min(1, (h.along.dot(goal.along)+h.palm.dot(goal.palm)+a.dot(b)-1)/2)))
	const w, damping = 2 * math.Pi * 2.2, .75
	n.spin = n.spin.add(turn.unit(fore).times(w * w * angle).sub(n.spin.times(2 * damping * w)).times(avatarStep))
	by := n.spin.times(avatarStep)
	n.hand = actHand{rolled(h.along, by), rolled(h.palm, by)}.inReach(upper, fore)
}

func (n *actor) advance(face, body string, talking bool, voice mouthSound) error {
	n.t += avatarStep
	n.steps++
	if _, ok := actMoods[face]; !ok {
		return errUnknown(face)
	}
	if face != n.face {
		n.face, n.choose = face, 0
		n.blink = n.t // the blink hides the change
		n.now[actPitch].move += 1.1 * actMoods[face].lively
		n.now[actBob].move -= .5 * actMoods[face].lively
	}
	if body == "" {
		body = n.pick(talking)
	}
	if _, ok := n.poses[body]; !ok {
		return errUnknown(body)
	}
	if body != n.body {
		n.body, n.bodySince = body, n.t
		n.now[actBob].move -= .35
		n.now[actLean].move += .25
	}
	if n.t > n.blink+.25 {
		n.blink = n.t + 1.6 + 3*rand.Float64()
	}

	// Each phrase has a direction, and stressed syllables push the head and the hand.
	n.usual += (voice.level - n.usual) * avatarStep * 7
	if n.t > n.phrase {
		n.phrase = n.t + 1.2 + 2.2*rand.Float64()
		much := .5
		if talking {
			much = 1
		}
		n.nod, n.look, n.lean = much*.06*(rand.Float64()-.4), much*.26*(rand.Float64()-.5), much*.20*(rand.Float64()-.5)
	}
	if talking && voice.level-n.usual > .33 && n.t > n.accent {
		n.accent = n.t + .35 + .5*rand.Float64()
		n.now[actPitch].move += .9 * actMoods[n.face].lively
		n.now[actBob].move -= .22
		n.now[actWrist+1].move -= .5
		n.now[actWrist+2].move += .3
		if o := n.other; o != nil {
			o.now[actWrist+1].move -= .3
		}
	}
	speaks := 0.0
	if talking {
		speaks = 1
	}
	approach(&n.speaks, speaks, 3)

	n.place.feel(n.face, n.body, speaks*voice.level)
	n.moves()
	if o := n.other; o != nil {
		o.t, o.face, o.lens = n.t, n.face, n.lens
		o.upper, o.forearm, o.palmLong, o.build = n.upper, n.forearm, n.palmLong, n.build
		if o.body != n.body && n.t > n.bodySince+.10 { // two hands never start together
			o.body, o.bodySince = n.body, n.t
		}
		o.moves()
	}
	n.speak(talking, voice)
	if n.steps%n.beat == 0 {
		n.held, n.heldHand = n.now, n.hand
		if o := n.other; o != nil {
			o.held, o.heldHand = o.now, o.hand
		}
		n.shut = 0
		switch age := n.t - n.blink; {
		case age >= 0 && age < .15:
			n.shut = 2
		case age >= .15 && age <= .25:
			n.shut = 1
		}
	}
	return nil
}

// moves carries everything towards where it goes.
func (n *actor) moves() {
	for i := range n.now {
		frequency, damping := 1.5, .62 // the head and the body
		switch {
		case i >= actIndex && i < actWrist:
			frequency, damping = 2.8, .8 // the fingers
		case i >= actWrist:
			frequency, damping = 2.1, .72
		case i >= actLoose && i < actIndex:
			frequency, damping = 1.3, .30
		}
		n.now[i].follow(n.goal(i), frequency, damping)
	}
	// The hand goes around the body, not through it.
	if w := n.now[actWrist:]; math.Abs(w[0].now) < .52 && w[1].now < 4.5 && w[2].now < .54 && n.body != "relajada" {
		w[2].now, w[2].move = max(w[2].now, .54-.7*max(0, math.Abs(w[0].now)-.30)), max(0, w[2].move)
	}
	n.turnHand()
}

type errUnknown string

func (e errUnknown) Error() string { return "unknown face or pose " + string(e) }

// pick chooses what the free arm does. Hands go up for strong feelings, and only now and then to explain something.
func (n *actor) pick(talking bool) string {
	if n.t < n.choose && n.chosen != "" {
		return n.chosen
	}
	mood := actMoods[n.face]
	last := n.chosen
	n.choose, n.chosen = n.t+3.5+4*rand.Float64(), cmp.Or(mood.resting, "apatica")
	if mood.resting == "" || talking && rand.Float64() < .4 {
		options := []string{"apatica", "relajada", "apatica"}
		if talking {
			options = append(options, "explica", "explica2", "relajada")
			if n.other != nil {
				options = append(options, "ambas")
			}
		}
		n.chosen = options[rand.IntN(len(options))]
	} else if mood.restingToo != "" && rand.Float64() < .5 {
		n.chosen = mood.restingToo
	}
	if n.chosen == last && (last == "explica" || last == "explica2" || last == "ambas") {
		n.chosen = "apatica"
	}
	return n.chosen
}

// speak chooses the lips.
func (n *actor) speak(talking bool, voice mouthSound) {
	mouth := ""
	if talking && voice.level >= .05 {
		best := lipSounds[slices.Index(voice.sounds[:], slices.Max(voice.sounds[:]))]
		if best == "A" && voice.level > .72 {
			best = "AA"
		}
		if best != "sil" {
			mouth = best
		}
	}
	if talking && mouth == "" {
		mouth = "M" // between words the lips touch, without going back to the smile
	}
	// Lips that jump at every sound tremble: each shape lasts a little, but m, b and p always close them.
	if mouth != n.mouth && (n.t-n.mouthSince > .07 || mouth == "M") {
		n.mouth, n.mouthSince = mouth, n.t
	}
}

// noise goes smoothly between random numbers from -1 to 1, one for each unit of t.
func noise(t, seed float64) float64 {
	at := func(i float64) float64 {
		v := math.Sin((i+57*seed)*127.1+311.7) * 43758.5453
		return 2*(v-math.Floor(v)) - 1
	}
	i := math.Floor(t)
	e := smooth(t - i)
	return at(i)*(1-e) + at(i+1)*e
}

func smooth(x float64) float64 {
	x = max(0, min(1, x))
	return x * x * x * (x*(6*x-15) + 10)
}

// hold is where a hand has the phone: it breathes, trembles, gets tired and, every few seconds, puts it back in its place.
func (n *actor) hold(t float64) (at vec, roll float64) {
	if lying() {
		return vec{}, 0
	}
	const every = 5.6
	turn := math.Floor(t / every)
	wait := 1 + noise(turn, n.seed+9)
	since := t - turn*every - wait
	q := max(0, since/1.5)
	back := smooth(q/.6) + .07*smooth((q-.3)/.35)*(1-smooth((q-.6)/.4)) // it goes a little too far
	place := func(s float64) float64 { return noise(turn-1, n.seed+s)*(1-back) + noise(turn, n.seed+s)*back }
	tired := -.10 * ((1 - back) + back*math.Pow(max(0, since)/(every-wait), 1.5))
	lively := 1 + .5*n.speaks
	near := n.lens.at[2] / 3.3 // the same movement is seen larger from nearer
	return vec{
		.09*place(31) + lively*(.045*noise(.55*t, n.seed+1)+.012*noise(1.9*t, n.seed+2)),
		.05*place(32) + tired + .018*math.Sin(1.65*t) + lively*(.03*noise(.6*t, n.seed+3)+.01*noise(2.1*t, n.seed+4)),
		.12*place(33) + .05*noise(.4*t, n.seed+5),
	}.times(near), .028*place(34) + lively*.014*noise(.7*t, n.seed+6)
}

// view also aims at the face, a little late, as a person does.
func (n *actor) view(t float64) (v actView) {
	if lying() {
		return v
	}
	v.at, v.roll = n.hold(t)
	late, _ := n.hold(t - .28)
	v.yaw = late[0]/n.lens.at[2]*.75 + .006*noise(1.3*t, n.seed+7) + .0015*noise(6*t, n.seed+8)
	v.pitch = late[1]/n.lens.at[2]*.75 + .006*noise(1.2*t, n.seed+9) + .0015*noise(6.5*t, n.seed+10)
	return v
}

// spun turns a point around another: first the roll, then the pitch and then the yaw.
func spun(p, pivot vec, pitch, yaw, roll float64) vec {
	p = p.sub(pivot)
	sin, cos := math.Sincos(roll)
	p[0], p[1] = p[0]*cos-p[1]*sin, p[0]*sin+p[1]*cos
	sin, cos = math.Sincos(pitch)
	p[1], p[2] = p[1]*cos-p[2]*sin, p[1]*sin+p[2]*cos
	sin, cos = math.Sincos(yaw)
	p[0], p[2] = p[0]*cos+p[2]*sin, p[2]*cos-p[0]*sin
	return p.add(pivot)
}

// body is where a place of the body is once she turns and leans. What hangs from the head or the arms has to come
// already turned. The shoulders, as high as said, move what is at their height: a head drawn apart needs them at 0.
func (n *actor) onBody(p vec, shoulders float64) vec {
	at := func(i int) float64 { return n.held[i].now }
	much := max(0, min(1, (p[1]-3.2)/.8))
	if p[1] > 3.7 && p[1] < 4.8 {
		p[1] += shoulders * min(1, max(0, math.Abs(p[0])-.12)/.3) * min(1, (p[1]-3.7)/.5)
	}
	p = spun(p, actWaist, 0, at(actTurn)*much, at(actLean)*much)
	p[1] += at(actBob) * much
	return p
}

// project tells where a place falls: to the right and up from the centre of the picture, as parts of its height, and
// how far from the phone.
func (n *actor) project(view actView) func(p vec) (x, y, far float64) {
	sin, cos := math.Sincos(view.roll)
	down, level := math.Sincos(n.lens.tilt)
	return func(p vec) (x, y, far float64) {
		p = p.sub(n.lens.at).sub(view.at)
		far = -p[1]*down - p[2]*level
		x, y = p[0]/far+view.yaw, (p[1]*level-p[2]*down)/far+view.pitch
		x, y, far = x*n.lens.closer, y*n.lens.closer, far/n.lens.closer
		return x*cos - y*sin, x*sin + y*cos, far
	}
}

// freeHand is the one that does not hold the phone, as it is drawn.
func (n *actor) freeHand() (hand, [5]finger) {
	_, _, wrist := n.joints(&n.held)
	amount := func(i int) float64 { return max(0, min(1, n.held[i].now)) }
	along, palm := n.heldHand.along, n.heldHand.palm
	h := hand{wrist, along, palm, palm.cross(along), n.palmLong, n.build} // a left one: the thumb is towards her
	return h, h.fingers(amount(actIndex), amount(actRest), amount(actSpread))
}
