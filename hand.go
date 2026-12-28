package main

import "math"

// hand is the one of every character: each engine only says how its bones are drawn. All is measured in palms, from
// the wrist to the knuckle of the middle finger: the palm is almost a square, the knuckles make an arc, each finger has
// three bones that get thinner, and the thumb starts at the wrist and closes over the others.
type hand struct {
	wrist, along, palm, side vec // where the fingers point, where the palm looks and where the thumb is
	long                     float64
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

// The index finger is the first one.
var (
	knuckles    = [4]vec{{.95, .31}, {1, .10}, {.95, -.11}, {.84, -.30}}
	fingerLong  = [4]float64{.84, .94, .87, .67}
	fingerThick = [4]float64{.118, .122, .114, .100}
	fingerApart = [4][2]float64{{.05, .22}, {.01, .03}, {-.04, -.16}, {-.11, -.40}} // together and spread, in radians
	thinner     = [4]float64{1, .93, .84, .70}

	thumbThick = [4]float64{.17, .135, .118, .085}
	thumbOpen  = [4]vec{{.12, .17, .03}, {.42, .47, .08}, {.66, .74, .10}, {.85, .95, .09}}
	thumbLoose = [4]vec{{.12, .17, .04}, {.46, .40, .14}, {.76, .49, .19}, {1.00, .50, .20}}
	thumbFist  = [4]vec{{.12, .17, .05}, {.44, .38, .22}, {.67, .32, .46}, {.80, .04, .58}}
)

// fingers bends them: index and rest go from 0, straight, to 1, folded, and spread from 0 to 1. The thumb is the last.
func (h hand) fingers(index, rest, spread float64) (f [5]finger) {
	for i := range knuckles {
		folded := rest
		if i == 0 {
			folded = index
		}
		folded = min(1, folded+.03*float64(i)*(1-folded)) // at rest the little one is the most folded
		sin, cos := math.Sincos((fingerApart[i][0] + spread*(fingerApart[i][1]-fingerApart[i][0])) * (1 - folded))
		way := h.along.times(cos).add(h.side.times(sin))
		f[i] = finger{folded: folded}
		f[i].line[0] = h.at(knuckles[i][0], knuckles[i][1], 0)
		bend := 0.0
		for k, part := range [3]struct{ long, bend float64 }{{.45, 1.35}, {.30, 1.75}, {.25, 1.10}} {
			bend += part.bend * folded
			sin, cos := math.Sincos(bend)
			f[i].line[k+1] = f[i].line[k].add(way.times(cos).add(h.palm.times(sin)).times(part.long * fingerLong[i] * h.long))
		}
		for k := range thinner {
			f[i].thick[k] = fingerThick[i] * thinner[k] * h.long
		}
	}
	fist := max(0, 2*rest-1)
	for k := range thumbOpen {
		p := thumbLoose[k].to(thumbOpen[k], spread).to(thumbFist[k], fist)
		f[4].line[k] = h.at(p[0], p[1], p[2])
		f[4].thick[k] = thumbThick[k] * h.long
	}
	return f
}
