package main

import (
	"maps"
	"math"
)

// What the characters seen from near share (nela.go, vera.go): where their phone and their hands are, and their arms.

var nearLens = actLens{at: vec{.03, 5.16, 2.45}, tilt: .15}

// nearPoses are for a head that fills the picture: the hands stay nearer to the body than those of others.
func nearPoses() map[string]actPose {
	poses := maps.Clone(actPoses)
	for name, wrist := range map[string]vec{"explica": {.50, 4.02, .40}, "ambas": {.50, 4.02, .40}, "encoge": {.52, 4.02, .34}, "saluda": {.45, 4.10, .46}, "celebra": {.50, 4.22, .50},
		"escucha": {.68, 4.64, .28}, "susto": {.40, 4.12, .56}, "relajada": {.52, 3.62, .34}, "explica2": {.30, 3.90, .50}, "pensativa": {.24, 4.35, .62}, "cruzados": {.04, 3.80, .54}} {
		pose := poses[name]
		pose.wrist = wrist
		poses[name] = pose
	}
	return poses
}

// dressed is how an arm is dressed.
type dressed struct {
	cloth, fold tint
	hand        handInk
	thick       [2]float64 // half of its thickness, at the shoulder and at the wrist
	puff        float64    // how much wider it gets on its way
}

// holding is the arm of the phone, which ends beside it and so follows each movement of the picture.
func (n *actor) holding(c canvas, s dressed, from vec, view actView) {
	if lying() {
		elbow, wrist := resting(from)
		n.arm(c, s, func(p vec) vec { return p }, []vec{from, elbow, wrist}, 0, false)
		return
	}
	hold := n.lens.at.add(view.at).add(vec{-.36, -.34, -.06})
	middle, long := from.to(hold, .5), hold.sub(from).length()
	elbow := middle.add(vec{-.30, -.94, 0}.times(math.Sqrt(max(.02, 1.2*1.2-long*long/4))))
	edge := .95 // where it leaves what the lens can see
	for ; edge > .1 && n.lens.at[2]+view.at[2]-elbow.to(hold, edge)[2] < .45; edge -= .05 {
	}
	n.arm(c, s, func(p vec) vec { return p }, []vec{from, elbow, elbow.to(hold, edge)}, 0, false)
}

// arm bends in a curve from the shoulder to the wrist, with a round elbow. The free one has a hand. first is where it
// starts, from 0 to 1, for when what is before that place is already drawn.
func (n *actor) arm(c canvas, s dressed, at func(vec) vec, bones []vec, first float64, free bool) {
	from, elbow, wrist := bones[0], bones[1], bones[2]
	pull := elbow.add(elbow.sub(from.to(wrist, .5)).times(.4)) // the curve does not get to where it is pulled from
	piece := func(first, last float64, places int) (line []vec, thick []float64) {
		for i := range places {
			t := first + (last-first)*float64(i)/float64(places-1)
			line, thick = append(line, at(from.to(pull, t).to(pull.to(wrist, t), t))), append(thick, s.thick[0]+(s.thick[1]-s.thick[0])*t+s.puff*math.Pow(math.Sin(math.Pi*math.Pow(t, 1.5)), 1.5))
		}
		return line, thick
	}
	last := 1.0
	if free {
		last = .92
	}
	sleeve := func(first float64, places int) {
		line, thick := piece(first, last, places)
		c.limb(line, thick, s.cloth, s.fold)
	}
	forward := wrist.sub(elbow).unit(vec{})[2] // how much the hand comes towards the phone
	if free && forward <= .3 {
		c.hand(n, at, s.hand)
	}
	sleeve(first, 21)
	if free && forward > .3 {
		c.hand(n, at, s.hand)
		if forward < .8 { // its wrist comes out of the cuff, unless it is seen from the front
			sleeve(.78, 8)
		}
	}
}
