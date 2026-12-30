package main

import (
	"maps"
	"math"
)

// What the characters seen from near share (nela.go, vera.go, mora.go): where their phone and their hands are, and their arms.

var nearLens = actLens{at: vec{.03, 5.16, 2.45}, tilt: .15, zoom: nelaZoom, desk: [3]float64{5.1, 3, 5.12}}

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
	shade       tint // of the side without light, if it has one
	hand        handInk
	thick       [2]float64 // half of its thickness, at the shoulder and at the wrist
	puff        float64    // how much wider it gets on its way
}

// wide is half of the thickness at a place, from 0 at the shoulder to 1 at the wrist. A forearm is widest near the elbow.
func (s dressed) wide(t float64) float64 {
	return s.thick[0] + (s.thick[1]-s.thick[0])*t + s.puff*math.Pow(math.Sin(math.Pi*math.Pow(t, 1.5)), 1.5)
}

// holding is the arm of the phone, which ends beside it and so follows each movement of the picture.
func (n *actor) holding(c canvas, s dressed, from vec, view actView) {
	if n.other != nil {
		return // it is free
	}
	hold := n.lens.at.add(view.at).add(vec{-.36, -.34, -.06})
	middle, long := from.to(hold, .5), hold.sub(from).length()
	elbow := middle.add(vec{-.30, -.94, 0}.times(math.Sqrt(max(.02, 1.2*1.2-long*long/4))))
	edge := .95 // where it leaves what the lens can see
	for ; edge > .1 && n.lens.at[2]+view.at[2]-elbow.to(hold, edge)[2] < .45; edge -= .05 {
	}
	n.arm(c, s, func(p vec) vec { return p }, []vec{from, elbow, elbow.to(hold, edge)}, 0, false)
}

// arm goes straight from the shoulder to the elbow, which is round, and from there to the wrist. The free one has a hand.
// first is where it starts, from 0 to 1, for when what is before that place is already drawn.
func (n *actor) arm(c canvas, s dressed, at func(vec) vec, bones []vec, first float64, free bool) {
	from, elbow, wrist := bones[0], bones[1], bones[2]
	const soft = .38 // how much of each half is curved
	place := func(t float64) vec {
		switch {
		case 2*t < 1-soft:
			return from.to(elbow, 2*t)
		case 2*t > 1+soft:
			return elbow.to(wrist, 2*t-1)
		}
		u := (2*t - 1 + soft) / (2 * soft)
		return elbow.to(from, soft).to(elbow, u).to(elbow.to(elbow.to(wrist, soft), u), u)
	}
	last := 1.0
	if free {
		last = .92
	}
	forward := wrist.sub(elbow).unit(vec{})[2] // how much the hand comes towards the phone
	// The cloth from one place to another, as wide as it is or, with light on it, as wide as the light.
	piece := func(first, last float64, places int, lit bool, cloth, fold tint) {
		var line []vec
		var thick []float64
		for i := range places {
			t := first + (last-first)*float64(i)/float64(places-1)
			p, r := at(place(t)), s.wide(t)
			if lit {
				much := smooth((t - .08) / .3)                        // at the shoulder it is one with the body
				much *= 1 - smooth((forward-.3)/.4)*smooth((t-.4)/.3) // a forearm seen from its end has no dark side
				p, r = p.add(vec{.17 * r * much, .06 * r * much, 0}), r*(1.02-.20*much)
			}
			line, thick = append(line, p), append(thick, r)
		}
		if free { // the cuff ends in an oval, not in half a ball
			end, r := line[places-1], thick[places-1]
			way := end.sub(line[places-2]).unit(vec{})
			if lit { // up to where the cloth ends
				end = end.add(way.times(.06 * r))
			}
			for k := 1; k <= 6; k++ {
				sin, cos := math.Sincos(math.Pi / 2 * float64(k) / 6)
				line, thick = append(line, end.add(way.times(.42*r*sin))), append(thick, r*cos)
			}
		}
		c.limb(line, thick, cloth, fold)
	}
	cloth := s.cloth
	if s.shade != (tint{}) {
		cloth = s.shade
	}
	if free && forward <= .3 {
		c.hand(n, at, s.hand)
	}
	piece(first, last, 25, false, cloth, s.fold)
	if cloth != s.cloth {
		piece(first, last, 25, true, s.cloth, s.cloth)
	}
	if free && forward > .3 {
		c.hand(n, at, s.hand)
		if forward < .8 { // its wrist comes out of the cuff, unless it is seen from the front
			piece(.80, last, 6, false, cloth, cloth)
			if cloth != s.cloth { // from before, or its start would be seen
				piece(.60, last, 14, true, s.cloth, s.cloth)
			}
		}
	}
}
