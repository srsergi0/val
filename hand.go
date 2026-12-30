package main

import (
	"cmp"
	"math"
	"slices"
)

// hand is the one of every character: each engine only says how its bones are drawn. All is measured in palms, from
// the wrist to the knuckle of the middle finger: the palm is almost a square, the knuckles make an arc, each finger has
// three bones that get thinner, and the thumb starts at the wrist and closes over the others.
type hand struct {
	wrist, along, palm, side vec // where the fingers point, where the palm looks and where the thumb is
	long                     float64
	build                    *handBuild
}

// back is where the nail of a finger looks, if the last bone points to way.
func (h hand) back(way vec) vec { return way.cross(h.along.cross(h.palm)).unit(h.palm.times(-1)) }

// at is a place of the hand: towards the fingers, towards the thumb and out of the palm.
func (h hand) at(along, side, out float64) vec {
	return h.wrist.add(h.along.times(along * h.long)).add(h.side.times(side * h.long)).add(h.palm.times(out * h.long))
}

// finger is a line from the knuckle to the tip, with half of its thickness at each joint.
type finger struct {
	line   [4]vec
	thick  [4]float64
	folded float64
}

// handBuild is the size of each bone, in palms. The index finger is the first one, and the thumb goes apart.
type handBuild struct {
	knuckles [4]vec // towards the fingers, towards the thumb, and out of the palm when it closes: there the palm bends too
	long     [4]float64
	thick    [4]float64    // half of it
	apart    [4][2]float64 // together and spread, in radians
	thinner  [4]float64    // at each joint
	bones    [3]float64    // the parts of a finger
	thumb    [4]float64    // half of its thickness
	open     [4]vec
	loose    [4]vec
	fist     [4]vec
	palm     [6][3]float64 // of its outline: how far from the wrist, its middle and half of its width
	heel     [2]float64    // half of the width and of the thickness of the wrist
	webbed   bool          // with the skin that joins the fingers where they start
}

var handUsual = handBuild{
	knuckles: [4]vec{{.95, .31}, {1, .10}, {.95, -.11}, {.84, -.30}},
	long:     [4]float64{.84, .94, .87, .67},
	thick:    [4]float64{.118, .122, .114, .100},
	apart:    [4][2]float64{{.05, .22}, {.01, .03}, {-.04, -.16}, {-.11, -.40}},
	thinner:  [4]float64{1, .93, .84, .70},
	bones:    [3]float64{.45, .30, .25},
	thumb:    [4]float64{.17, .135, .118, .085},
	open:     [4]vec{{.12, .17, .03}, {.42, .47, .08}, {.66, .74, .10}, {.85, .95, .09}},
	loose:    [4]vec{{.12, .17, .04}, {.46, .40, .14}, {.76, .49, .19}, {1.00, .50, .20}},
	fist:     [4]vec{{.12, .17, .05}, {.44, .38, .22}, {.67, .32, .46}, {.80, .04, .58}},
	palm:     [6][3]float64{{.02, 0, .27}, {.20, .02, .33}, {.45, .01, .385}, {.70, 0, .40}, {.88, .01, .385}, {.97, .03, .30}},
	heel:     [2]float64{.30, .24},
}

// handSlim has the measures of the bones of a woman: the middle finger is as long as the palm, the index finger is a
// little shorter than the ring one, and each bone is shorter than the one before. Leonardo's man is ten hands or 24
// palms high, so a palm is .42 of its hand from side to side; and a wrist is three quarters of a palm.
var handSlim = handBuild{
	knuckles: [4]vec{{.97, .300, 0}, {1, .10, 0}, {.96, -.100, .05}, {.87, -.290, .13}},
	long:     [4]float64{.88, .98, .91, .71},
	thick:    [4]float64{.100, .104, .098, .085},
	apart:    [4][2]float64{{.03, .20}, {0, .02}, {-.03, -.15}, {-.07, -.36}},
	thinner:  [4]float64{1, .95, .85, .68},
	bones:    [3]float64{.48, .30, .22},
	thumb:    [4]float64{.145, .112, .100, .070},
	open:     [4]vec{{.10, .15, .03}, {.38, .37, .08}, {.64, .58, .10}, {.84, .73, .09}},
	loose:    [4]vec{{.10, .15, .04}, {.43, .33, .13}, {.76, .41, .17}, {1.00, .43, .17}},
	fist:     [4]vec{{.10, .15, .05}, {.42, .33, .21}, {.68, .28, .42}, {.82, .02, .52}},
	palm:     [6][3]float64{{.02, 0, .25}, {.20, .01, .31}, {.45, .005, .37}, {.70, 0, .400}, {.88, .005, .390}, {.98, .02, .32}},
	heel:     [2]float64{.295, .22}, webbed: true,
}

// fingers bends them: index and rest go from 0, straight, to 1, folded, and spread from 0 to 1. The thumb is the last.
func (h hand) fingers(index, rest, spread float64) (f [5]finger) {
	b := h.build
	if b == nil {
		b = &handUsual
	}
	for i, knuckle := range b.knuckles {
		folded := rest
		if i == 0 {
			folded = index
		}
		folded = min(1, folded+.03*float64(i)*(1-folded)) // at rest the little one is the most folded
		sin, cos := math.Sincos((b.apart[i][0] + spread*(b.apart[i][1]-b.apart[i][0])) * (1 - folded))
		way := h.along.times(cos).add(h.side.times(sin))
		f[i] = finger{folded: folded}
		f[i].line[0] = h.at(knuckle[0], knuckle[1], knuckle[2]*folded)
		bend := 0.0
		for k, most := range [3]float64{1.35, 1.75, 1.10} {
			bend += most * folded
			sin, cos := math.Sincos(bend)
			f[i].line[k+1] = f[i].line[k].add(way.times(cos).add(h.palm.times(sin)).times(b.bones[k] * b.long[i] * h.long))
		}
		for k := range b.thinner {
			f[i].thick[k] = b.thick[i] * b.thinner[k] * h.long
		}
	}
	fist := max(0, 2*rest-1)
	for k := range b.open {
		p := b.loose[k].to(b.open[k], spread).to(b.fist[k], fist)
		f[4].line[k] = h.at(p[0], p[1], p[2])
		f[4].thick[k] = b.thumb[k] * h.long
	}
	return f
}

// drawnHand is the free hand ready to be drawn: its outline goes together with the one of the arm.
type drawnHand struct{ around, draw func() }

// handInk is what tells the hand of one character from the others.
type handInk struct {
	line, skin, crease, nail [3]byte
	fore                     [2]float64 // of a bare forearm, half of its width near the wrist and nearer; 0 if there is a sleeve
}

func (p *pen) inkHand(n *actor, colours handInk, see func(vec) (point, float64)) *drawnHand {
	h, fingers := n.freeHand()
	build := cmp.Or(n.build, &handUsual)
	type bone struct {
		line  [7]point // one more between each two joints
		thick [7]float64
		far   float64
	}
	var bones [5]bone
	for i, f := range fingers {
		b := &bones[i]
		for k := range b.line {
			place, thick := f.line[k/2], f.thick[k/2]
			if k%2 == 1 {
				place, thick = place.to(f.line[k/2+1], .5), (thick+f.thick[k/2+1])/2
			}
			q, size := see(place)
			b.line[k], b.thick[k] = q, thick*size
			b.far += size
		}
	}
	at := func(along, side, out float64) point { q, _ := see(h.at(along, side, out)); return q }
	_, size := see(h.at(.5, 0, 0))
	size *= h.long
	_, elbow, _ := n.joints(&n.held)
	facing := n.lens.at.sub(h.at(.5, 0, 0)).unit(vec{}).dot(h.palm) // more than 0 if the palm is seen

	// The palm is one flat shape, and its outline is what surrounds it from any side.
	palm := func(more float64) {
		var points []point
		for _, ring := range build.palm[2:] {
			sides := 10
			if build.webbed {
				sides = 18
			}
			for k := range sides {
				sin, cos := math.Sincos(2 * math.Pi * float64(k) / float64(sides))
				points = append(points, at(ring[0], ring[1]+ring[2]*cos, .15*sin))
			}
		}
		points = hull(points)
		p.shape(points)
		if more > 0 {
			p.limb(append(points, points[0]), func(int) float64 { return more })
		}
		for i := range 4 {
			p.round(bones[i].line[0], bones[i].thick[0]+more)
		}
		p.shape(p.smooth(wristLine(h, build, colours.fore, elbow, see, bones[4].line[2], bones[4].thick[2], more), true))
		p.limb(bones[4].line[2:4], func(k int) float64 { return bones[4].thick[2+k] + more })
	}
	web := func() { // the skin between the thumb and the hand
		if build.webbed {
			index := build.knuckles[0]
			p.shape(p.smooth([]point{at(.12, .10, .02), at(.12, .10, .02), bones[4].line[1], bones[4].line[2], bones[4].line[3], bones[4].line[3],
				at(.78, index[1]+.135, .03), at(index[0]+.02, index[1]+.085, 0), at(index[0]+.02, index[1]+.085, 0), at(index[0], .1, 0), at(index[0], .1, 0)}, true))
			p.paint(p.frame, colours.skin)
			for i := range 3 { // and between each two fingers, when they are straight
				if fingers[i].folded > .45 || fingers[i+1].folded > .45 {
					continue
				}
				a, b := &bones[i].line, &bones[i+1].line
				mid := func(p, q point, t float64) point { return point{p[0] + t*(q[0]-p[0]), p[1] + t*(q[1]-p[1])} }
				p.shape(p.smooth([]point{a[0], a[0], a[1], a[1], mid(mid(a[0], b[0], .5), mid(a[1], b[1], .5), .62), b[1], b[1], b[0], b[0]}, true))
				p.paint(p.frame, colours.skin)
			}
			return
		}
		p.shape([]point{at(.15, .2, .02), bones[4].line[2], at(.68, build.knuckles[0][1]+.11, .02), at(.85, build.knuckles[0][1]+.02, 0), at(.5, .1, 0)})
		p.paint(p.frame, colours.skin)
	}
	around := func() {
		palm(4)
		for i := range bones {
			b := &bones[i]
			p.limb(b.line[:], func(k int) float64 { return b.thick[k] + 4 })
		}
	}
	return &drawnHand{around, func() {
		away := fingers[1].folded // of the palm, what is seen
		order := []int{0, 1, 2, 3, 4}
		slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(bones[a].far, bones[b].far) })
		// A folded finger is on the side of the palm: behind the hand when its back is what is seen.
		behind := func(i int) bool { return facing < 0 && (fingers[i].folded > .5 || i == 4 && away > .5) }
		for _, i := range order {
			if behind(i) {
				b := &bones[i]
				p.limb(b.line[:], func(k int) float64 { return b.thick[k] + 1.7 })
				p.paint(p.frame, colours.line)
				p.limb(b.line[:], func(k int) float64 { return b.thick[k] })
				p.paint(p.frame, colours.skin)
			}
		}
		palm(0)
		p.paint(p.frame, colours.skin)
		web()
		if facing > .35 && away < .5 {
			p.stroke([]point{at(.86, .30, .12), at(.60, .16, .12), at(.34, .10, .12), at(.12, .13, .12)}, false, 3, .5, colours.crease)
			p.stroke([]point{at(.70, .07-build.palm[3][2], .12), at(.66, -.10, .12), at(.76, .12, .12)}, false, 3, .5, colours.crease)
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
			p.limb(b.line[first:], func(k int) float64 { return b.thick[k+first] + 1.7 })
			p.paint(p.frame, colours.line)
			p.limb(b.line[max(0, first-1):], func(k int) float64 { return b.thick[k+max(0, first-1)] })
			p.paint(p.frame, colours.skin)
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
			p.limb(nail[:], func(int) float64 { return .58 * b.thick[6] })
			p.paint(p.frame, colours.nail)
		}
	}}
}

// wristLine goes around the end of the forearm, the wrist and the beginning of the palm in one curve, with the ball of the
// thumb, so there is no corner where they meet. thumb is where its first joint is, and r half of its thickness.
func wristLine(h hand, build *handBuild, fore [2]float64, elbow vec, see func(vec) (point, float64), thumb point, r, more float64) []point {
	type place struct {
		at        point
		wide, out point   // half of its width and of its thickness, on the picture
		round     float64 // or half of its width from any side
	}
	first := [2]float64{.88, .95} // a sleeve covers what is before
	if fore[0] > 0 {
		first = [2]float64{.70, .86}
	}
	var places [6]place
	for i, t := range first {
		q, size := see(elbow.to(h.wrist, t))
		places[i] = place{at: q, round: size * build.heel[0] * h.long * 1.02}
		if fore[i] > 0 {
			places[i].round = size * fore[i]
		}
	}
	for i, k := range [4][4]float64{{0, 0, build.heel[0], build.heel[1]}, {.18, .01, build.palm[1][2], .19}, {.40, .005, build.palm[2][2], .17}, {.70, 0, build.palm[3][2], .15}} {
		q, _ := see(h.at(k[0], k[1], 0))
		a, _ := see(h.at(k[0], k[1]+k[2], 0))
		b, _ := see(h.at(k[0], k[1], k[3]))
		places[i+2] = place{at: q, wide: point{a[0] - q[0], a[1] - q[1]}, out: point{b[0] - q[0], b[1] - q[1]}}
	}
	var sides [2][6]point
	var way point // across the arm; it never turns around
	var far [2][6]float64
	var ways [6]point
	for i, c := range places {
		a, b := places[max(0, i-1)].at, places[min(5, i+1)].at
		dx, dy := b[0]-a[0], b[1]-a[1]
		if long := math.Hypot(dx, dy); long > 1 {
			now := point{-dy / long, dx / long}
			if now[0]*way[0]+now[1]*way[1] < 0 {
				now = point{-now[0], -now[1]}
			}
			way = now
		}
		ways[i] = way
		much := c.round
		if much == 0 {
			much = math.Hypot(c.wide[0]*way[0]+c.wide[1]*way[1], c.out[0]*way[0]+c.out[1]*way[1])
		}
		far[0][i], far[1][i] = much, much
	}
	for s, sign := range [2]float64{1, -1} {
		ball := sign*((thumb[0]-places[4].at[0])*ways[4][0]+(thumb[1]-places[4].at[1])*ways[4][1]) + r
		if ball > far[s][4] {
			far[s][4] = ball
			far[s][3] = max(far[s][3], far[s][2]+.54*(ball-far[s][2])) // it rises little by little from the wrist
			far[s][2] += .14 * (ball - far[s][2])
		}
		for i, c := range places {
			much := sign * (far[s][i] + more)
			sides[s][i] = point{c.at[0] + much*ways[i][0], c.at[1] + much*ways[i][1]}
		}
	}
	line := []point{sides[0][0]}
	line = append(append(line, sides[0][:]...), sides[0][5]) // the ends are corners
	slices.Reverse(sides[1][:])
	line = append(append(append(line, sides[1][0]), sides[1][:]...), sides[1][5])
	area := 0.0
	for i, a := range line {
		b := line[(i+1)%len(line)]
		area += a[0]*b[1] - a[1]*b[0]
	}
	if area < 0 { // the same way around as the rest, or they would take away from each other
		slices.Reverse(line)
	}
	return line
}
