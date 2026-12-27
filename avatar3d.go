package main

import (
	"math"
	"math/rand/v2"
)

// Val in three dimensions. The face is still the drawing of avatar_val.json, painted over a solid head, and the springs
// of avatar.go still move head and body. Here are the solids, the arms, which reach for a place, and the hair, which
// is loose cloth. Units are those of the drawing.

const (
	arm3D     = 265.0  // upper arm, and forearm
	shoulder  = 116.0  // from the middle of the body
	distance  = 1300.0 // of the camera: the nearer, the more perspective
	zoom      = .32    // nearer than the other characters: it is a selfie
	middleX   = 452.0
	shoulderY = 1092.0
)

var (
	neckAt = vec{450, 920, -10}
	hipAt  = vec{middleX, 1395, 0}

	// Solid colours. What goes behind or on a side is darker, which is all the shading there is.
	skinTint, skinSide  = rgb(0xfcbc9e), rgb(0xf5a88b)
	neckTint, noseTint  = rgb(0xe99a80), rgb(0xee8377)
	handTint, handLine  = rgb(0xf9b498), rgb(0xe08f75)
	hairTint, hairSide  = rgb(0xe65c2a), rgb(0xd65222)
	hairBack            = rgb(0xb8431b)
	blueTint, blueLine  = rgb(0x1f3f7c), rgb(0x162d60)
	blueNear, blueInner = rgb(0x264a8d), rgb(0x12244d)
	hatTint, hatBand    = rgb(0x2a9180), rgb(0x1d7667)
	hatRib              = rgb(0x17604f)
	goldTint, goldLine  = rgb(0xdc9826), rgb(0xb87b22)
)

// handShape: how open the fingers are, in degrees, and the thumb, from 0 (folded) to 1.
type handShape struct{ spread, index, others, thumb float64 }

var handShapes = map[string]handShape{
	"open":  {17, 5, 7, 1},
	"relax": {0, 16, 20, .3},
	"point": {0, 6, 125, .55},
	"fold":  {0, 24, 28, .4},
}

// armPose is written for the arm on the right of the screen: x goes away from the body, y down and z to the front,
// from the shoulder. The other arm is its mirror.
type armPose struct {
	wrist, elbow vec // where the wrist goes, and where the elbow points to
	hand, palm   vec // where the fingers and the palm point to
	shape        string
	lift         float64 // of the shoulder
	near         bool    // the hand goes in front of the head
}

type bodyPose struct {
	arm                     armPose // the free one: the other holds the phone
	yaw, pitch, look, bowed float64 // of the body, and of the head
	step                    float64 // towards the camera, or away from it
}

var (
	armHanging  = armPose{wrist: vec{52, 500, 50}, elbow: vec{.7, 0, -.7}, hand: vec{.02, 1, .12}, palm: vec{-.75, 0, -.65}, shape: "relax"}
	armOnHip    = armPose{wrist: vec{12, 292, 62}, elbow: vec{1, .1, -.25}, hand: vec{-.75, .6, .3}, palm: vec{-.3, .1, -1}, shape: "fold"}
	armAcross   = armPose{wrist: vec{-150, 226, 178}, elbow: vec{.8, .6, -.1}, hand: vec{-1, .06, .02}, palm: vec{0, .1, -1}, shape: "relax"}
	armOver     = armPose{wrist: vec{-172, 180, 236}, elbow: vec{.8, .6, -.1}, hand: vec{-1, .12, -.12}, palm: vec{0, .1, -1}, shape: "fold"}
	armExplains = armPose{wrist: vec{62, 165, 236}, elbow: vec{.6, .8, -.4}, hand: vec{.9, .05, .42}, palm: vec{.1, -.85, .5}, shape: "open"} // low, palm up
	armClasped  = armPose{wrist: vec{-52, 290, 205}, elbow: vec{1, .2, -.2}, hand: vec{-.9, .5, .1}, palm: vec{0, .1, -1}, shape: "fold"}
)

func (p armPose) moved(by vec) armPose { p.wrist = p.wrist.add(by); return p }

// phoneAt is where the hand with the phone is, always out of the picture by the corner.
var phoneAt = vec{101, 1322, 650}

var bodyPoses = map[string]bodyPose{
	"cruzados":   {arm: armAcross.moved(vec{44, -16, -24}), pitch: -3, step: -40},
	"escucha":    {arm: armAcross, yaw: -7, look: 5, bowed: 2, pitch: 11, step: 110},
	"pensativa":  {arm: armPose{wrist: vec{-46, -96, 328}, elbow: vec{.35, 1, 0}, hand: vec{-.35, -.9, -.05}, palm: vec{-.5, .1, -1}, shape: "point", near: true}, yaw: -5, look: 11, bowed: -5, pitch: -7, step: -120},
	"relajada":   {arm: armOnHip, yaw: -9, look: 6, pitch: -4, step: -30},
	"apatica":    {arm: armHanging, look: -6, bowed: 9, pitch: 7, step: -150},
	"expectante": {arm: armClasped, pitch: 8, step: 90},
	"explica":    {arm: armExplains, yaw: 7, look: -4, pitch: 7, step: 80},
	"explica2": {arm: armPose{wrist: vec{-62, 128, 262}, elbow: vec{.8, .7, -.1}, hand: vec{-.85, -.5, -.05}, palm: vec{0, .1, -1}, shape: "relax"}, // on the chest
		yaw: -7, look: 4, pitch: 7, step: 60},
	"ambas":   {arm: armExplains.moved(vec{0, 10, 0}), pitch: 3, step: 130},
	"saluda":  {arm: armPose{wrist: vec{222, -40, 170}, elbow: vec{.6, 1, -.2}, hand: vec{.15, -1, .1}, palm: vec{-.1, 0, 1}, shape: "open"}, yaw: 5, look: -3, pitch: 4, step: 60},
	"encoge":  {arm: armPose{wrist: vec{190, 75, 165}, elbow: vec{.1, 1, -.3}, hand: vec{.95, -.35, .3}, palm: vec{.2, -.8, .6}, shape: "open", lift: 34}, bowed: 4, pitch: -5, step: -60},
	"susto":   {arm: armPose{wrist: vec{104, 30, 300}, elbow: vec{.5, 1, 0}, hand: vec{.12, -1, .05}, palm: vec{-.1, 0, 1}, shape: "open", lift: 16, near: true}, bowed: -4, pitch: -13, step: -260},
	"celebra": {arm: armPose{wrist: vec{290, -140, 120}, elbow: vec{.7, 1, -.1}, hand: vec{.2, -1, .1}, palm: vec{-.2, 0, 1}, shape: "open", lift: 14}, bowed: -5, pitch: 5, step: 170},
}

// faceSteps is how each feeling leans the body and brings it to the camera or takes it away: curiosity, mischief and anger
// come nearer; fear and sadness go back.
var faceSteps = map[string][2]float64{
	"alegre": {2, 40}, "atento": {6, 80}, "confundido": {7, 110}, "picara": {8, 150}, "enojada": {8, 140}, "emocionado": {4, 60}, "enamorada": {4, 60},
	"sorprendido": {-5, -120}, "asustada": {-5, -120}, "avergonzada": {-5, -120}, "triste": {0, -90}, "aburrido": {-4, -80}, "orgullosa": {-7, -40}, "dormida": {4, -60},
}

// headTake is how the head is held during a phrase: leaning, distance to the camera, direction and tilt.
type headTake struct{ lean, step, yaw, pitch, roll float64 }

// headTakes are held one per phrase. Each is clearly unlike the ones beside it, and the last two are for rare moments.
var headTakes = []headTake{
	{lean: 3, step: 70, yaw: 11, pitch: 3, roll: -3},
	{lean: -4, step: -130, yaw: -13, pitch: -6, roll: 5},
	{lean: 6, step: 150, yaw: -5, pitch: 6, roll: -6},
	{lean: -2, step: -60, yaw: 17, pitch: -3, roll: 6},
	{lean: 4, step: 100, yaw: -15, pitch: 2, roll: 4},
	{lean: -5, step: -170, yaw: 6, pitch: -7, roll: -5},
	{lean: 10, step: 330, yaw: 4, pitch: 4, roll: -7},
	{lean: -8, step: -300, yaw: -9, pitch: -4, roll: 3},
}

const rareTakes = 2

// Small things it does while it waits.
const (
	idleNod = iota
	idleSigh
	idleTap
	idleKinds
)

// numbers puts an arm as values that springs can move.
func (p armPose) numbers() (n [17]float64) {
	shape := handShapes[p.shape]
	hand, palm := p.hand.unit(vec{}), p.palm.unit(vec{})
	elbow := p.elbow.unit(vec{})
	copy(n[0:], p.wrist[:])
	n[3] = p.lift
	copy(n[4:], elbow[:])
	copy(n[7:], hand[:])
	copy(n[10:], palm[:])
	n[13], n[14], n[15], n[16] = shape.spread, shape.index, shape.others, shape.thumb
	return n
}

type arm struct {
	side            float64 // 1 on the right of the screen, -1 on the left
	delay           float64
	from, now, move [17]float64
	near            bool // in front of the head
	holding         bool // the phone, at wrist
	wrist           vec
}

type avatar3D struct {
	painter
	face bool // painting the face over the head

	skull, ear, nose, dome, band, shade   *sheet
	neck, collar, label, torso, hem, legs *sheet
	head                                  placing
	arms                                  [2]arm

	pose            string
	turning         [4]spring // yaw and pitch of body and head
	step            spring    // towards the camera
	take            headTake
	takeIndex       int
	takeSince       float64
	takeUntil       float64
	sway            vec // of the hand that holds the phone: right, down and turn
	room            []*avatarPart
	pan             float64 // the phone follows the head, so as not to cut it
	quiet           float64 // seconds of silence between words
	idle            int     // the small thing it does while it waits
	idleSince       float64
	idleUntil       float64
	gaze, gazeUntil float64
	accent          float64

	hair  hair3D
	steps int
}

type spring struct{ now, move float64 }

func (s *spring) follow(goal, frequency, damping float64) {
	w := 2 * math.Pi * frequency
	s.move += (w*w*(goal-s.now) - 2*damping*w*s.move) * avatarStep
	s.now += s.move * avatarStep
}

// rounded is how wide a boxy shape is at t, from -1 to 1: the higher the power, the squarer.
func rounded(t, power float64) float64 {
	return math.Pow(max(0, 1-math.Pow(math.Abs(t), power)), 1/power)
}

// around is a point of a boxy outline seen from above. 0 is the front and 90 the right.
func around(degrees, wide, deep, power float64) (x, z float64) {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	r := math.Pow(math.Pow(math.Abs(sin)/wide, power)+math.Pow(math.Abs(cos)/deep, power), -1/power)
	return r * sin, r * cos
}

// The head: a box with round corners, a little narrower at the jaw.
const (
	skullSides, skullRows = 24, 8 // rows: of each half
)

const headX, headY, headZ, headTall = 541.0, 582.0, 5.0, 326.0

func headSize(y float64) (wide, deep float64) {
	t := max(-1, min(1, (y-headY)/headTall))
	w := rounded(t, 5) * (1 - .035*max(0, t))
	return 296 * w, 236 * rounded(t, 6)
}

// onHead puts a point of the drawn face on the front of the head.
func onHead(x, y float64) vec {
	wide, deep := headSize(max(headY-headTall*.94, min(headY+headTall*.94, y)))
	x = max(-.97, min(.97, (x-headX)/wide))
	return vec{headX + x*wide, y, headZ + deep*rounded(x, 4.5)}
}

// The woollen hat follows the shape of the hair, a little bigger, so it wraps the head from any side.
const (
	hatSides = 56
	hatTop   = -30.0
)

// hatFold is how high the fold of the hat starts and ends: lower on the left, and higher behind, where it would show under the sides.
func hatFold(degrees float64) (rim, top float64) {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	rim = 336 - 40*sin - 105*max(0, .4-cos)
	return rim, rim - 88
}

// hatAt goes from the shape of the hat to that of the hair, where it is tight.
func hatAt(degrees, y, thick, tight float64) vec {
	k := rounded((480-y)/(480-hatTop), 2.3)
	k += tight * (rounded((480-y)/309, 2.7) - k)
	fall := max(0, (230-y)/(230-hatTop)) // the top hangs a little
	x, z := around(degrees, 346*k+thick, 290*k+thick, 2.5+1.5*tight)
	return vec{506 + x + (y-300)*-.02 - 50*fall*fall, y, z - 6 - 30*fall*fall}
}

func newAvatar3D(a *avatar) *avatar3D {
	for i := range a.loops { // the head holds a direction for each phrase, hardly nodding
		if l := &a.loops[i]; l.bone == "head" && l.pose == "talk" {
			l.amount *= .4
		}
	}
	const left, top = 38, 116
	s := &avatar3D{pose: a.body.to.name, head: turned(0, 0, 0, neckAt)}
	s.painter = painter{frame: a.frame, brush: a.brush, project: func(v vec) vec {
		k := distance / max(200, distance-v[2])
		return vec{left + s.pan + .3*s.sway[0] + zoom*(515+(v[0]-515)*k), top + .3*s.sway[1] + zoom*(800+(v[1]-800)*k), k}
	}}
	s.arms = [2]arm{{side: 1, delay: .02}, {side: -1, delay: .08}}
	s.arms[0].now = bodyPoses[s.pose].arm.numbers()
	s.arms[0].from = s.arms[0].now
	s.arms[1].holding = true
	s.arms[1].now = armPose{elbow: vec{.5, 1, -.3}}.numbers()
	for _, p := range a.Parts {
		if p.In == "screen" {
			s.room = append(s.room, p)
		}
	}
	a.fill(a.background, s.room[0], matrix{1, 0, 0, 1, 0, 0}) // the wall is the same everywhere

	// tower is a solid with a more or less boxy outline seen from above, given from top to bottom.
	tower := func(sides int, x, z, power float64, rows ...[3]float64) *sheet {
		return newSheet(len(rows), sides+1, func(row, col int) vec {
			// It starts at the back. There are more points at the corners, where it turns.
			sin, cos := math.Sincos(2*math.Pi*float64(col)/float64(sides) + math.Pi)
			dx := rows[row][1] * math.Copysign(math.Pow(math.Abs(sin), 2/power), sin)
			dz := rows[row][2] * math.Copysign(math.Pow(math.Abs(cos), 2/power), cos)
			return vec{x + dx, rows[row][0], z + dz}
		})
	}
	oval := func(at, size vec) *sheet {
		var rows [][3]float64
		for i := range 17 {
			sin, cos := math.Sincos(math.Pi * float64(i) / 16)
			rows = append(rows, [3]float64{at[1] - size[1]*cos, size[0] * sin, size[2] * sin})
		}
		return tower(20, at[0], at[2], 2, rows...)
	}

	var rows [][3]float64
	for i := range 2*skullRows + 1 {
		cos := math.Cos(math.Pi * float64(i) / (2 * skullRows))
		y := headY - headTall*math.Copysign(math.Pow(math.Abs(cos), .4), cos)
		wide, deep := headSize(y)
		rows = append(rows, [3]float64{y, wide, deep})
	}
	s.skull = tower(skullSides, headX, headZ, 4.5, rows...)
	s.nose = oval(vec{561, 672, 0}, vec{38, 52, 34})
	for i, v := range s.nose.points { // a drop: narrow above
		k := min(1, .3+.7*max(0, (v[1]-620)/52))
		s.nose.points[i] = vec{561 + (v[0]-561)*k + (672-v[1])*.06, v[1], v[2]*k + onHead(561, 690)[2] + 8}
	}
	s.ear = oval(vec{848, 541, -20}, vec{66, 71, 40})
	s.dome = newSheet(16, hatSides+1, func(row, col int) vec {
		t := float64(row) / 15 // from the top to inside the fold
		degrees := 180 + 360*float64(col)/hatSides
		_, low := hatFold(degrees)
		return hatAt(degrees, hatTop+(low-hatTop)*(1-math.Pow(1-t, 1.7)), 2, 0)
	})
	s.band = newSheet(9, hatSides+1, func(row, col int) vec {
		t := float64(row) / 8
		degrees := 180 + 360*float64(col)/hatSides
		rim, top := hatFold(degrees)
		return hatAt(degrees, top-12+(rim-top+12)*t, 4+24*math.Pow(math.Sin(math.Pi*t), .5), .3+.7*t) // it is thick, and round at both ends
	})
	s.shade = newSheet(2, 25, func(row, col int) vec {
		degrees := -120 + 240*float64(col)/24
		rim, _ := hatFold(degrees)
		return hairAt(degrees, rim-14+42*float64(row))
	})

	s.neck = tower(12, 450, -10, 2, [][3]float64{{800, 72, 72}, {1000, 72, 72}}...)
	s.collar = tower(20, 450, -10, 2.2, [][3]float64{{932, 98, 92}, {938, 104, 98}, {1006, 107, 101}, {1022, 100, 94}}...)
	s.label = newSheet(2, 4, func(row, col int) vec {
		x, z := around(20+float64(col)*7, 107, 101, 2.2)
		return vec{450 + x, 952 + 56*float64(row), z - 8}
	})
	s.torso = tower(20, middleX, 0, 2.7, [][3]float64{{1000, 66, 50}, {1004, 96, 72}, {1012, 122, 84}, {1030, 142, 94}, {1060, 156, 101}, {1100, 161, 104}, {1290, 162, 106}, {1330, 158, 104}, {1348, 144, 96}}...)
	s.hem = tower(20, middleX, 0, 2.7, [][3]float64{{1326, 138, 91}, {1338, 147, 98}, {1382, 147, 98}, {1394, 138, 91}}...)
	s.legs = tower(12, middleX, 0, 2.7, [][3]float64{{1340, 116, 84}, {1424, 116, 84}, {2300, 116, 84}}...)
	s.hair.grow(s.head)
	return s
}

// newTake changes how the head is held, behind a blink.
func (s *avatar3D) newTake(a *avatar, talking bool) {
	usual := len(headTakes) - rareTakes
	if s.takeIndex < usual && talking && rand.Float64() < .14 {
		s.takeIndex = usual + rand.IntN(rareTakes)
	} else {
		s.takeIndex = (s.takeIndex + 1 + rand.IntN(usual-1)) % usual
	}
	s.take, s.takeSince, s.takeUntil = headTakes[s.takeIndex], a.t, a.t+3.4+rand.Float64()*1.8
	if !talking { // listening is calmer
		t := &s.take
		t.lean, t.step, t.yaw, t.pitch, t.roll = .4*t.lean, .5*t.step, .4*t.yaw, .5*t.pitch, .6*t.roll
		s.takeUntil += 2
	}
	a.lean["head"], a.lean["body"], a.lean["hip"] = s.take.roll, -.25*s.take.roll, .15*s.take.roll
	if !talking { // the weight rests on one leg
		side := math.Copysign(1, s.take.roll)
		a.lean["body"], a.lean["hip"] = -2.6*side, 2.4*side
	}
	a.blink = a.t + .04
}

// advance follows the pose chosen in avatar.go, one step.
func (s *avatar3D) advance(a *avatar, talking bool, level float64) {
	held := a.t - s.takeSince
	phrase := talking && level > .15 && s.quiet > .16 // it speaks again after a pause
	if level > .15 {
		s.quiet = 0
	} else {
		s.quiet += avatarStep
	}
	if a.t > s.takeUntil || held > 1.5 && (phrase || a.body.to.name != s.pose) {
		s.newTake(a, talking)
	}
	if name := a.body.to.name; name != s.pose {
		s.pose = name
		// It gathers strength the other way first.
		s.turning[1].move -= 3 * (bodyPoses[name].pitch - s.turning[1].now)
		s.step.move -= 2.5 * (bodyPoses[name].step - s.step.now)
		s.arms[0].from = s.arms[0].now
	}
	pose, age, pace := bodyPoses[s.pose], a.t-a.body.since, a.body.to.speed

	if a.t > s.gazeUntil { // it looks at you, and now and then elsewhere
		s.gaze, s.gazeUntil = 0, a.t+1.6+rand.Float64()*3
		if rand.Float64() < .45 {
			s.gaze, s.gazeUntil = 14*(rand.Float64()*2-1), a.t+.7+rand.Float64()
		}
	}
	lift, pitch, tap := 5*math.Sin(1.7*a.t), 0.0, 0.0 // shoulders breathe
	if a.t > s.idleUntil {
		s.idle, s.idleSince, s.idleUntil = (s.idle+1+rand.IntN(idleKinds-1))%idleKinds, a.t, a.t+4+rand.Float64()*3
	}
	if u := a.t - s.idleSince; !talking {
		switch {
		case s.idle == idleNod && u < 1.2: // twice
			pitch = 5 * (1 - math.Cos(2*math.Pi*u/.6))
		case s.idle == idleSigh && u < 1.2:
			lift, pitch = 26, -5
		case s.idle == idleSigh && u < 2.3:
			lift, pitch = -10, 6
		case s.idle == idleTap && u < 1.6:
			tap = max(0, math.Sin(2*math.Pi*u/.4))
		}
	}
	feeling := faceSteps[a.face.to.name]
	lean := max(-16, min(18, pose.pitch+feeling[0]+s.take.lean))
	// The nearest the head can be and still fit in the picture, counting what leaning brings it.
	nearest := 110 - (hipAt[1]-neckAt[1])*math.Sin(lean*math.Pi/180)
	step := max(-250, min(nearest, .75*(pose.step+feeling[1]+s.take.step)))
	nod := a.now["head"].v[moveY]
	glance := s.gaze
	if talking {
		glance = 0 // only the eyes
	}
	yaw := pose.look + s.take.yaw + .75*glance + .55*a.now["pupils"].v[moveX]
	s.turning[0].follow(pose.yaw+.3*s.take.yaw+.12*glance, 1.1*pace, .6)
	s.turning[1].follow(lean, 1.3*pace, .72)
	s.step.follow(step, 1.25*pace, .74)
	s.turning[2].follow(yaw, 1.7*pace, .68)
	s.turning[3].follow(pose.bowed+s.take.pitch+pitch+.3*nod+.12*a.now["pupils"].v[moveY], 2, .55)

	r := &s.arms[0]
	if r.now[1] > 40 || a.t < 1 { // it goes in front or behind while the hand is low, where it does not show
		r.near = pose.arm.near
	}
	s.arms[1].now[3] = lift
	// A hand is never still, and what it moves most is what is far: the room.
	s.sway = vec{
		3.2*math.Sin(.83*a.t) + 1.8*math.Sin(2.1*a.t+1) - .35*s.turning[2].now,
		2.6*math.Sin(1.07*a.t+2) + 1.3*math.Sin(2.7*a.t) - .4*s.turning[1].now,
		.7*math.Sin(.61*a.t+4) + .3*math.Sin(1.9*a.t) - .12*a.now["head"].v[turn],
	}
	push := a.accent != s.accent // a stressed syllable
	s.accent = a.accent
	if push {
		s.turning[1].move += 8
		s.step.move += 80
	}
	goal := pose.arm.numbers()
	if age < a.body.gather+r.delay { // first a little the other way
		for c := range goal {
			goal[c] = r.from[c] - .07*(goal[c]-r.from[c])
		}
	}
	if on := min(1, max(0, 2*(age-.5))); s.pose == "saluda" {
		goal[0] += on * 34 * math.Sin(8.5*a.t)
		goal[7] += on * .42 * math.Sin(8.5*a.t-.7)
	} else if s.pose == "celebra" {
		goal[1] += on * 26 * math.Sin(7*a.t)
		goal[7] += on * .2 * math.Sin(7*a.t-.6)
	}
	goal[3] += lift
	goal[8] -= .35 * tap
	goal[0] += 4 * math.Sin(1.3*a.t)
	goal[1] += 5 * math.Sin(1.7*a.t+.4)
	if push && a.body.to.slot["handR"] == "open" {
		r.move[1] -= 200
		r.move[2] += 160
		r.move[8] += 2
	}
	for c := range goal {
		frequency, damping := 1.9, .74 // the wrist
		switch {
		case c >= 13:
			frequency, damping = 3.4, .8 // the fingers
		case c >= 7:
			frequency, damping = 2.3, .55 // the hand arrives later, and swings
		case c >= 3:
			frequency, damping = 1.8, .85
		}
		w := 2 * math.Pi * frequency * pace
		r.move[c] += (w*w*(goal[c]-r.now[c]) - 2*damping*w*r.move[c]) * avatarStep
		r.now[c] += r.move[c] * avatarStep
	}
	s.head, _, _ = s.places(a, a.now["head"].v, a.now["body"].v)
	first, last := math.Inf(1), math.Inf(-1)
	for _, corner := range [8][3]float64{{-1, -1, -1}, {-1, -1, 1}, {-1, 1, -1}, {-1, 1, 1}, {1, -1, -1}, {1, -1, 1}, {1, 1, -1}, {1, 1, 1}} {
		x := s.project(s.head.apply(vec{headX + 290*corner[0], headY + 180*corner[1], headZ + 150*corner[2]}))[0] - s.pan
		first, last = min(first, x), max(last, x)
	}
	wide := float64(a.Size[0])
	left, right := max(0, 34-first), min(0, wide-16-last) // what it lacks on each side
	approach(&s.pan, left+right, 12)
	if s.steps++; s.steps%2 == 0 {
		s.hair.advance(s.head)
	}
}

// places gives where head, body and hip are.
func (s *avatar3D) places(a *avatar, head, body [5]float64) (onHead, onBody, onHip placing) {
	onHip = turned(0, 0, .5*a.now["hip"].v[turn], vec{middleX, 2000, 0})
	// The camera follows it a little, so that near it is still in the middle.
	near := s.step.now + (hipAt[1]-neckAt[1])*math.Sin(s.turning[1].now*math.Pi/180)
	onHip.at = onHip.at.add(vec{-.17 * max(0, near), 0, s.step.now})
	onBody = turned(s.turning[0].now, s.turning[1].now, body[turn], hipAt)
	onBody.at[1] += body[moveY]
	onBody = squashed(onBody, body[squash], hipAt).then(onHip)
	// The head keeps its own direction: only its place depends on the body.
	onHead = turned(s.turning[2].now, s.turning[3].now, head[turn]+.5*body[turn], neckAt)
	onHead = squashed(onHead, head[squash], neckAt)
	onHead.at = onHead.at.add(onBody.apply(neckAt).sub(neckAt)).add(vec{0, head[moveY]})
	return onHead, onBody, onHip
}

// squashed keeps the volume: what it loses in height it gains in width.
func squashed(p placing, q float64, pivot vec) placing {
	q = max(.7, min(1.3, q))
	at := p.apply(pivot)
	p.x, p.y, p.z = p.x.times(1/math.Sqrt(q)), p.y.times(q), p.z.times(1/math.Sqrt(q))
	p.at = at.sub(p.turn(pivot))
	return p
}

// draw paints from the back to the front.
func (s *avatar3D) draw(a *avatar) {
	poses := a.posed()
	onHead, onBody, onHip := s.places(a, poses["head"].v, poses["body"].v)
	s.head = onHead
	copy(a.frame.Pix, a.background.Pix)
	middle := point{float64(a.Size[0]) / 2, float64(a.Size[1]) / 2}
	sin, cos := math.Sincos(s.sway[2] * math.Pi / 180)
	sin, cos = 1.13*sin, 1.13*cos // something is left over at the edges for when it moves
	room := matrix{cos, sin, -sin, cos, middle[0] + s.sway[0] - cos*middle[0] + sin*middle[1], middle[1] + s.sway[1] - sin*middle[0] - cos*middle[1]}
	for _, p := range s.room[1:] {
		a.fill(a.frame, p, room)
	}

	s.hair.place(onHead)
	still := placing{x: vec{1}, y: vec{0, 1}, z: vec{0, 0, 1}}
	hair, last := s.hair.cloth, len(hairRows)-1
	s.see(hair, still, part{0, hairBehind, last, hairCols - 1}, false)
	s.fill(hairSide, 0, 0)
	s.see(hair, still, part{}, true)
	s.fill(hairBack, 0, 0)

	s.shape(s.legs, onHip, goldTint)
	s.see(s.legs, onHip, part{0, 0, 1, 12}, false)
	s.fill(goldLine, 0, 0)
	s.shape(s.hem, onBody, blueLine)
	s.shape(s.torso, onBody, blueTint)
	s.see(s.collar, onBody, part{}, true)
	s.fill(blueInner, 0, 0)
	s.shape(s.neck, onBody, neckTint)
	s.shape(s.collar, onBody, blueLine.mix(blueTint, .4))
	s.shape(s.label, onBody, goldTint)

	s.arms[1].wrist = onBody.undo(phoneAt).sub(vec{middleX, shoulderY, 0})
	s.arms[1].wrist[0] = -s.arms[1].wrist[0] - shoulder // as if it were the other arm
	var sleeves [2]sleeve
	for i := range s.arms {
		sleeves[i] = s.arms[i].sleeve()
		if s.arms[i].holding {
			s.shape(sleeves[i].upper, onBody, blueTint)
		} else {
			s.edged(sleeves[i].upper, onBody, blueTint, blueLine, -s.arms[i].side, 1)
		}
	}
	if !s.arms[0].near {
		s.forearm(&s.arms[0], sleeves[0], onBody)
	}

	// The side of the head, the ear, and the front, which carries the face.
	s.shape(s.skull, onHead, skinSide)
	s.shape(s.ear, onHead, skinTint)
	s.see(s.skull, onHead, part{0, skullSides/2 - 4, 2*skullRows - 2, skullSides/2 + 4}, false)
	s.fill(skinTint, 0, 0)
	eyes := poses["pupils"] // the eyes stay on what they look at while the head turns
	eyes.v[moveX] += max(-24, min(24, 1.1*(s.gaze-(s.turning[2].now-bodyPoses[s.pose].look))))
	poses["pupils"] = eyes
	placed := a.place(poses, matrix{1, 0, 0, 1, 0, 0}, "head")
	s.face = true
	for _, p := range a.Parts {
		if p.slot != "" && p.slot != "extra" && !limbBone.MatchString(p.In) || p.Morph != "" {
			a.drawPart(p, placed)
		}
	}
	s.face = false
	s.shape(s.nose, onHead, noseTint)

	s.see(hair, still, part{0, hairCorner, last, hairBehind}, false)
	s.fill(hairSide, 0, 0)
	s.see(hair, still, part{0, 0, last, hairCorner}, false)
	s.fill(hairTint, 0, 0)
	s.shape(s.hair.fringe, still, hairTint)
	hat := poses["hat"].v
	onHat := turned(0, 0, hat[turn], vec{506, 320, 0})
	onHat.at[1] += hat[moveY]
	onHat = onHat.then(onHead)
	s.shape(s.shade, onHead, hairSide.mix(hairBack, .6)) // where it touches the hair
	s.shape(s.dome, onHat, hatTint)
	s.shape(s.band, onHat, hatBand)
	for col := 0; col < hatSides; col += 3 { // the ribs of the wool turn with the head
		from, to := onHat.apply(s.band.points[s.band.cols+col]), onHat.apply(s.band.points[7*s.band.cols+col])
		if out := onHat.turn(s.band.points[4*s.band.cols+col].sub(vec{506, 0, 0})); out[2] < 90 {
			continue
		}
		from, to = s.project(from), s.project(to)
		for _, piece := range strokeShapes([][]point{{{from[0], from[1]}, {to[0], to[1]}}}, 2) {
			s.brush.shape(piece)
		}
	}
	s.brush.paint(s.frame, [3]byte{byte(hatRib[0]), byte(hatRib[1]), byte(hatRib[2])})

	s.forearm(&s.arms[1], sleeves[1], onBody)
	if s.arms[0].near {
		s.forearm(&s.arms[0], sleeves[0], onBody)
	}

	for _, p := range a.Parts { // hearts, stars... float beside the head
		if p.slot == "extra" {
			at := s.project(onHead.apply(vec{900, 200, 0}))
			m := placed["extra"]
			for i := range m {
				m[i] *= zoom
			}
			m[4] += at[0] - 900*zoom
			m[5] += at[1] - 200*zoom
			a.drawPart(p, map[string]matrix{p.In: m})
		}
	}
}

func (s *avatar3D) shape(m *sheet, at placing, c tint) { s.painter.draw(m, at, c) }

// edged adds a line on one side, some pixels away, to tell a piece from what is behind it with the same colour.
func (s *avatar3D) edged(m *sheet, at placing, c, line tint, right, down float64) {
	s.see(m, at, part{}, false)
	if right != 0 || down != 0 {
		s.fill(line, right, down)
	}
	s.fill(c, 0, 0)
}

func (s *avatar3D) forearm(r *arm, v sleeve, onBody placing) {
	// The nearer and the more folded, the lighter. A straight arm has only one colour.
	near := max(0, min(1, r.now[2]/230)) * v.folded
	c := blueTint.mix(blueNear, near)
	if r.holding {
		s.shape(v.lower, onBody, blueTint)
		return
	}
	s.edged(v.lower, onBody, c, blueLine, -r.side*1.2*v.folded, 1.8*v.folded)
	hand := handTint.mix(handLine, .3*(1-max(0, min(1, r.now[2]/200))))
	parts := r.hand(v.wrist, v.along)
	r.place(parts)
	cuff := func() {
		c := blueLine.mix(blueTint, .5*near)
		s.see(v.cuff, onBody, part{}, true) // seen from above it would be a ring
		s.fill(c, 0, 0)
		s.shape(v.cuff, onBody, c)
	}
	if v.along[2] < .6 { // seen from the back of the hand, the cuff covers it
		defer cuff()
	} else {
		cuff()
	}
	if r.now[15] > 70 { // a pointing hand goes over the face, which has the same colour: it needs a border
		for _, m := range parts {
			s.see(m, onBody, part{}, false)
			for _, way := range [4][2]float64{{-1.2, 0}, {1.2, 0}, {0, -1.2}, {0, 1.2}} {
				s.fill(handLine, way[0], way[1])
			}
		}
	}
	for _, m := range parts {
		s.shape(m, onBody, hand)
	}
	// Fingers together are one piece, told apart by a thin line where they end.
	if closed := 1 - r.now[13]/8; closed > .3 && r.now[15] < 70 {
		for _, line := range r.creases(v.wrist, v.along) {
			var on []point
			for _, q := range line {
				q = s.project(onBody.apply(vec{middleX + r.side*(shoulder+q[0]), shoulderY + q[1], q[2]}))
				on = append(on, point{q[0], q[1]})
			}
			for _, piece := range strokeShapes([][]point{on}, 1.5*closed) {
				s.brush.shape(piece)
			}
			s.brush.paint(s.frame, [3]byte{byte(handLine[0]), byte(handLine[1]), byte(handLine[2])})
		}
	}
}

// lift takes a point of the drawn face to the screen.
func (s *avatar3D) lift(q point) point {
	v := s.project(s.head.apply(onHead(q[0], q[1])))
	return point{v[0], v[1]}
}

// tube follows a line. across is a direction the line never takes.
func tube(line []vec, radius []float64, across vec, sides int) *sheet {
	u, v := make([]vec, len(line)), make([]vec, len(line))
	for i := range line {
		along := line[min(i+1, len(line)-1)].sub(line[max(i-1, 0)]).unit(vec{0, 1, 0})
		u[i] = across.sub(along.times(across.dot(along))).unit(vec{0, 0, 1})
		v[i] = along.cross(u[i])
	}
	return newSheet(len(line), sides+1, func(ring, col int) vec {
		sin, cos := math.Sincos(2 * math.Pi * float64(col) / float64(sides))
		return line[ring].add(u[ring].times(radius[ring] * cos)).add(v[ring].times(radius[ring] * sin))
	})
}

// joints solves where the elbow goes: arm and forearm always keep their length.
func (r *arm) joints() (from, elbow, wrist vec) {
	from = vec{0, -r.now[3], 0}
	wrist = vec{r.now[0], r.now[1], r.now[2]}
	// Not through the body: the wrist goes around it.
	if inside := math.Pow(math.Abs(wrist[0]+shoulder)/215, 2.7) + math.Pow(math.Abs(wrist[2])/165, 2.7); inside < 1 && wrist[1] < 330 && wrist[1] > -90 {
		wrist[2] = 165 * math.Pow(1-math.Pow(math.Abs(wrist[0]+shoulder)/215, 2.7), 1/2.7)
	}
	if r.holding { // shortcut: past the edge of the picture the arm is as long as it needs, never show its hand
		middle, long := from.to(r.wrist, .5), r.wrist.sub(from).length()
		return from, middle.add(vec{r.now[4], r.now[5], r.now[6]}.times(math.Sqrt(max(45*45, 330*330-long*long/4)))), r.wrist
	}
	reach := wrist.sub(from)
	long := max(60, min(1.985*arm3D, reach.length()))
	along := reach.unit(vec{0, 1, 0})
	wrist = from.add(along.times(long))
	pole := vec{r.now[4], r.now[5], r.now[6]}
	side := pole.sub(along.times(pole.dot(along))).unit(vec{1, 0, 0})
	elbow = from.add(along.times(long / 2)).add(side.times(math.Sqrt(arm3D*arm3D - long*long/4)))
	return from, elbow, wrist
}

type sleeve struct {
	upper, lower, cuff *sheet
	wrist, along       vec     // of the forearm
	folded             float64 // 0 straight, 1 folded
}

// sleeve builds the cloth for the current pose. The elbow is round, and belongs to the forearm.
func (r *arm) sleeve() sleeve {
	from, elbow, wrist := r.joints()
	flat := wrist.sub(from).cross(vec{r.now[4], r.now[5], r.now[6]})
	upper, lower := elbow.sub(from).unit(vec{0, 1, 0}), wrist.sub(elbow).unit(vec{0, 1, 0})

	const soft = .26 // how much of each half is curved
	a, b := elbow.to(from, soft), elbow.to(wrist, soft)
	curve := func(t float64) vec { return a.to(elbow, t).to(elbow.to(b, t), t) }
	round := func(at, along vec, thick float64) (line []vec, radius []float64) {
		for i := range 4 {
			sin, cos := math.Sincos(math.Pi / 2 * float64(i) / 4)
			line, radius = append(line, at.sub(along.times(thick*cos))), append(radius, thick*sin)
		}
		return line, radius
	}
	line, radius := round(from, upper, 60)
	line, radius = append(line, from, a), append(radius, 60, 57)
	for i := 1; i <= 6; i++ {
		line, radius = append(line, curve(float64(i)/8)), append(radius, 57)
	}
	v := sleeve{wrist: wrist, along: lower, folded: max(0, min(1, (.75-upper.dot(lower))/1.1))}
	v.upper = tube(line, radius, flat, 12)
	line, radius = round(curve(.5), b.sub(a).unit(lower), 57)
	for i := 4; i <= 8; i++ {
		line, radius = append(line, curve(float64(i)/8)), append(radius, 57)
	}
	line, radius = append(line, elbow.to(wrist, .88)), append(radius, 51)
	v.lower = tube(line, radius, flat, 12)
	v.cuff = tube([]vec{elbow.to(wrist, .84), elbow.to(wrist, .86), elbow.to(wrist, 1.02), elbow.to(wrist, 1.05), elbow.to(wrist, 1.05)}, []float64{48, 54, 53, 47, 0}, flat, 12)
	r.place([]*sheet{v.upper, v.lower, v.cuff})
	return v
}

// place takes what was built for the arm on the right to its shoulder.
func (r *arm) place(parts []*sheet) {
	for _, m := range parts {
		m.mirrored = r.side < 0
		for i, v := range m.points {
			m.points[i] = vec{middleX + r.side*(shoulder+v[0]), shoulderY + v[1], v[2]}
		}
	}
}

// grip is where a hand is and where it points to.
type grip struct{ wrist, fingers, palm, thumb vec }

func (r *arm) grip(wrist, lower vec) grip {
	n := &r.now
	g := grip{wrist: wrist, fingers: vec{n[7], n[8], n[9]}.unit(lower), palm: vec{n[10], n[11], n[12]}}
	if bend := g.fingers.dot(lower); bend < .35 { // a wrist does not fold back
		g.fingers = g.fingers.add(lower.times(.35 - bend)).unit(lower)
	}
	g.palm = g.palm.sub(g.fingers.times(g.palm.dot(g.fingers))).unit(vec{0, 0, 1})
	g.thumb = g.fingers.cross(g.palm)
	return g
}

func (g grip) at(along, side, out float64) vec {
	return g.wrist.add(g.fingers.times(along)).add(g.thumb.times(side)).add(g.palm.times(out))
}

// fingerThick is half of it. Three fingers and a thumb, thick: at this size five thin ones cannot be told apart.
const fingerThick = 24.0

// finger gives the line in the middle of one, from its knuckle; 0 is the one beside the thumb.
func (r *arm) finger(g grip, i int) []vec {
	side := 1 - float64(i)
	sin, cos := math.Sincos(side * r.now[13] * math.Pi / 180)
	along, curl := g.fingers.times(cos).add(g.thumb.times(sin)), r.now[15]
	if i == 0 {
		curl = r.now[14]
	}
	now, angle, long := g.at(70-4*math.Abs(side), side*(28+.3*r.now[13]), 0), 0.0, []float64{84, 95, 78}[i]
	line := []vec{now}
	for range 4 { // the bend is shared along it, so it is round
		angle += curl / 2 * math.Pi / 180
		sin, cos := math.Sincos(angle)
		now = now.add(along.times(cos * long / 4)).add(g.palm.times(sin * long / 4))
		line = append(line, now)
	}
	return line
}

// capped closes a line of the same thickness with a round end.
func capped(line []vec, thick float64) (out []vec, radius []float64) {
	last := line[len(line)-1]
	tip := last.sub(line[len(line)-2]).unit(vec{0, 1, 0})
	out = append(out, line...)
	for range line {
		radius = append(radius, thick)
	}
	for _, step := range []float64{.4, .7, .9, 1} {
		out, radius = append(out, last.add(tip.times(thick*step))), append(radius, thick*math.Sqrt(1-step*step))
	}
	return out, radius
}

// hand is a palm, three fingers and a thumb.
func (r *arm) hand(wrist, lower vec) []*sheet {
	g := r.grip(wrist, lower)
	var line []vec
	radius := []float64{0, 20, 33, 37, 40, 46, 51, 53, 50, 41, 24, 0}
	for i, along := range []float64{-15, -12, -4, 8, 22, 38, 56, 72, 86, 97, 104, 107} {
		line, radius = append(line, g.at(along, 0, 0)), append(radius, radius[i])
	}
	palm := tube(line, radius[:len(line)], g.thumb, 14)
	for i, v := range palm.points { // flat
		palm.points[i] = v.sub(g.palm.times(.5 * v.sub(wrist).dot(g.palm)))
	}
	parts := []*sheet{palm}
	for i := range 3 {
		line, radius := capped(r.finger(g, i), fingerThick)
		parts = append(parts, tube(line, radius, g.thumb, 10))
	}
	open := r.now[16]
	along := g.fingers.times(1 - .5*open).add(g.thumb.times(.3 + .7*open)).add(g.palm.times(.3 * (1 - open))).unit(g.fingers)
	base := g.at(24, 20, 4)
	middle := base.add(along.times(44 + 14*open))
	line, radius = capped([]vec{base, base.add(along.times(22)), middle, middle.add(along.to(g.fingers, .35).unit(along).times(32))}, 21)
	return append(parts, tube(line, radius, along.cross(g.palm).unit(g.thumb), 10))
}

// creases are the lines between the fingers, on the side that is seen.
func (r *arm) creases(wrist, lower vec) (lines [][]vec) {
	g := r.grip(wrist, lower)
	for i := range 2 {
		a, b := r.finger(g, i), r.finger(g, i+1)
		var line []vec
		for k := 2; k < len(a); k++ {
			line = append(line, a[k].to(b[k], .5))
		}
		lines = append(lines, line)
	}
	return lines
}

// hair3D is a cloth that hangs around the head. The upper rows are fixed to it; the rest have weight, stay behind when
// the head moves, swing and never enter the head.
type hair3D struct {
	rest    []vec // on the head
	goal    []vec // where they would be at rest, now and one step before
	last    []vec
	now     []vec
	before  []vec
	away    []vec
	long    []float64    // to the point above
	head    [][2]float64 // half the head at each row
	room    []float64    // how near the middle of the head it can be: 1 is its surface
	cloth   *sheet
	fringe  *sheet
	fringe0 []vec
}

const (
	hairCols   = 25
	hairCorner = 4  // the column where it turns to the side
	hairBehind = 16 // and where it goes behind the head
)

var hairRows = []float64{172, 176, 192, 222, 268, 328, 400, 470, 540, 610, 680, 750, 820, 890, 950, 1004}

const (
	hairLoose = 7 // the first row that moves
	hairStep  = 2 * avatarStep
	hairBody  = .7 // from 0, a loose cloth, to 1, a helmet
)

func hairAt(degrees, y float64) vec {
	const x, wide, deep = 506.0, 346.0, 290.0
	k := 1.0
	if y < 480 {
		k = rounded((480-y)/309, 2.7)
	} else {
		k = 1 + .2*(y-480)/540
	}
	dx, dz := around(degrees, wide*k+.01, deep*k+.01, 4)
	return vec{x + dx + (y-300)*-.02, y, dz - 6}
}

func (h *hair3D) grow(head placing) {
	cloth := newSheet(len(hairRows), hairCols, func(row, col int) vec {
		y := hairRows[row]
		t := float64(col) / (hairCols - 1)
		edge := -24 - 20*max(0, (y-300)/700) // the lock in front opens towards the bottom
		degrees := edge + (-250-edge)*t
		return hairAt(degrees, y)
	})
	cloth.mirrored = true // its columns go to the left
	h.rest = append([]vec(nil), cloth.points...)
	n := len(h.rest)
	h.goal, h.last, h.now, h.before, h.away, h.long = make([]vec, n), make([]vec, n), make([]vec, n), make([]vec, n), make([]vec, n), make([]float64, n)
	for i, v := range h.rest {
		h.now[i] = head.apply(v)
		h.before[i], h.goal[i] = h.now[i], h.now[i]
		if i >= hairCols {
			h.long[i] = v.sub(h.rest[i-hairCols]).length()
		}
	}
	for _, y := range hairRows {
		wide, deep := headSize(max(headY, min(headY+headTall*.8, y)))
		h.head = append(h.head, [2]float64{wide, deep})
	}
	for i, v := range h.rest {
		x, z := (v[0]-headX)/(h.head[i/hairCols][0]+16), (v[2]-headZ)/(h.head[i/hairCols][1]+16)
		h.room = append(h.room, min(1, .97*math.Sqrt(math.Hypot(x*x, z*z)))*min(1, max(0, (930-v[1])/230))) // it ends at the jaw
	}

	// The fringe does not move: it goes over the forehead, from the parting to the ear.
	hem := [][2]float64{{-24, 296}, {-21, 352}, {-16, 392}, {-9, 420}, {0, 437}, {12, 445}, {28, 449}, {44, 453}, {58, 458}, {74, 466}, {84, 471}}
	h.fringe = newSheet(11, len(hem), func(row, col int) vec {
		t := float64(row) / 10
		y := 172 + (hem[col][1]-172)*t*(.25+.75*t)
		return hairAt(hem[col][0], y)
	})
	h.fringe0 = append([]vec(nil), h.fringe.points...)
	h.cloth = cloth
}

// advance moves the hair one step of hairStep.
func (h *hair3D) advance(head placing) {
	const dt = hairStep
	down := vec{0, 1, 0}
	tilt := down.sub(head.turn(down)) // what gravity pulls when the head is not upright
	last := len(hairRows) - 1
	for i := range h.now {
		h.last[i], h.goal[i] = h.goal[i], head.apply(h.rest[i])
		// Most of the way it goes with the head, as hair with body does: only what is left makes it swing.
		carried := h.goal[i].sub(h.last[i]).times(hairBody)
		h.now[i], h.before[i] = h.now[i].add(carried), h.before[i].add(carried)
		h.away[i] = h.now[i].sub(h.goal[i])
	}
	for row := range hairRows {
		loose := float64(row-hairLoose+1) / float64(last-hairLoose+1) // 0 at the root, 1 at the tip
		stiff := 95 + 800*(1-loose)*(1-loose)
		for col := range hairCols {
			i := row*hairCols + col
			if row < hairLoose {
				h.now[i], h.before[i] = h.goal[i], h.goal[i]
				continue
			}
			// Each point goes along with the ones around it, so it bends like cloth and does not crumple.
			near, count := h.away[i-hairCols], 1.0
			for _, other := range [3]struct {
				ok bool
				i  int
			}{{row < last, i + hairCols}, {col > 0, i - 1}, {col < hairCols-1, i + 1}} {
				if other.ok {
					near, count = near.add(h.away[other.i]), count+1
				}
			}
			pull := h.away[i].times(-stiff).add(near.times(1 / count).sub(h.away[i]).times(1100)).add(tilt.times(5000 * loose))
			move := h.now[i].sub(h.before[i]).times(1 - 13*dt)
			h.before[i] = h.now[i]
			now := h.now[i].add(move).add(pull.times(dt * dt))
			// It neither stretches nor shrinks.
			up := h.now[i-hairCols]
			now = up.add(now.sub(up).unit(down).times(h.long[i]))
			// Nor enters the head.
			if v := head.undo(now); h.room[i] > 0 {
				x, z := (v[0]-headX)/(h.head[row][0]+16), (v[2]-headZ)/(h.head[row][1]+16)
				x, z = x*x, z*z
				if in := math.Sqrt(math.Sqrt(x*x + z*z)); in < h.room[i] && in > .01 {
					in /= h.room[i]
					v[0], v[2] = headX+(v[0]-headX)/in, headZ+(v[2]-headZ)/in
					now = now.to(head.apply(v), .4)                 // little by little
					h.before[i] = now.sub(h.goal[i].sub(h.last[i])) // it goes along with the head, without bouncing
				}
			}
			h.now[i] = now
		}
	}
}

// place leaves the hair where the head is drawn, which also breathes.
func (h *hair3D) place(head placing) {
	copy(h.cloth.points, h.now)
	for i := range hairLoose * hairCols {
		h.cloth.points[i] = head.apply(h.rest[i])
	}
	for i, v := range h.fringe0 {
		h.fringe.points[i] = head.apply(v)
	}
}
