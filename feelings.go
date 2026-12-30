package main

import (
	"image"
	"math"
)

// The rooms feel what their owners do, each one in its own way (rooms.go): the weather changes at the window of Val, the
// cactus of Cora makes the scenes that she never would, and so on. At rest nothing moves, and it costs nothing.

const (
	joy = iota
	sadness
	anger
	fear
	love
	wonder
	doubt
	sleep
	mischief
	feelings
)

// faceFeels is what there is of each feeling in each face. The calm ones have nothing.
var faceFeels = map[string][feelings]float64{
	"alegre": {joy: 1}, "emocionado": {joy: 1, wonder: .4}, "orgullosa": {joy: .7}, "guino": {joy: .3, mischief: .6}, "picara": {mischief: 1},
	"triste": {sadness: 1}, "aburrido": {sadness: .45}, "enojada": {anger: 1}, "asustada": {fear: 1}, "preocupada": {fear: .6},
	"enamorada": {love: 1}, "avergonzada": {love: .5}, "sorprendido": {wonder: 1}, "pensando": {doubt: 1}, "confundido": {doubt: .8}, "dormida": {sleep: 1},
}

// feel goes a step, of avatarStep, towards what a face says. loud is the voice, from 0 to 1.
func (r *room) feel(face, body string, loud float64) {
	if r == nil {
		return
	}
	goal := faceFeels[face]
	if body == "celebra" {
		goal[joy] = 1
	}
	moving := false
	set := func(now *float64, to, rate float64) {
		if *now == 0 && to < .004 {
			return
		}
		moving = true
		if approach(now, to, rate); to == 0 && *now < .004 {
			*now = 0
		}
	}
	for i := range r.mood {
		set(&r.mood[i], goal[i], 3.5)
	}
	if r.hears {
		set(&r.loud, loud, 16)
	}
	if moving {
		r.t += avatarStep
		r.stale = true
	}
}

// refresh furnishes the room again if something changed.
func (r *room) refresh() bool {
	if !r.stale {
		return false
	}
	r.stale = false
	r.shapes, r.glows, r.pose = r.shapes[:0], r.glows[:0], nil
	r.phone(0, 0)
	r.air = tint{255, 255, 255}
	r.furnish(r)
	return true
}

// repaint keeps up to date the picture of a room seen by a camera that does not move.
func (r *room) repaint(b *brush, still *image.RGBA) {
	if r.refresh() {
		r.draw(b, still, matrix{1, 0, 0, 1, 0, 0}, nil)
	}
}

// hue is a colour with some of the one that each feeling has. One without a colour leaves it as it is.
func (r *room) hue(colour uint32, felt [feelings]uint32) uint32 {
	all := 0.0
	for i, much := range r.mood {
		if felt[i] != 0 {
			all += much
		}
	}
	c := rgb(colour)
	mixed := vec(c).times(1 - min(1, all))
	for i, much := range r.mood {
		if felt[i] != 0 {
			mixed = mixed.add(vec(rgb(felt[i])).times(much / max(1, all)))
		}
	}
	return blend(colour, uint32(math.Round(mixed[0]))<<16|uint32(math.Round(mixed[1]))<<8|uint32(math.Round(mixed[2])), 1)
}

// blend goes from a colour to another.
func blend(from, to uint32, much float64) uint32 {
	c := rgb(from).mix(rgb(to), much).bytes()
	return uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
}

// breathe is the colour of the air: all that comes next is seen through it.
func (r *room) breathe(felt [feelings]uint32) { r.air = rgb(r.hue(0xffffff, felt)) }

// wave goes from -1 to 1, so many times in a second.
func (r *room) wave(times, late float64) float64 { return math.Sin(2*math.Pi*times*r.t - late) }

// lap goes from 0 to 1 and starts again.
func (r *room) lap(times, late float64) float64 {
	_, part := math.Modf(times*r.t + late + 1)
	return part
}

// move turns around a place, makes larger and takes away what comes next, until rest.
func (r *room) move(x, y, turn, size, dx, dy float64) {
	sin, cos := math.Sincos(turn)
	sin, cos = sin*size, cos*size
	r.pose = func(p point) point {
		u, v := p[0]-x, p[1]-y
		return point{x + dx + u*cos - v*sin, y + dy + u*sin + v*cos}
	}
}

func (r *room) rest() { r.pose = nil }

func (r *room) shape(colour uint32, points ...point) { r.add(colour, [][]point{points}) }

func (r *room) stroke(colour uint32, wide float64, points ...point) {
	r.add(colour, strokeShapes([][]point{points}, wide))
}

func (r *room) heart(colour uint32, x, y, size float64) {
	if size < .5 {
		return
	}
	line := make([]point, 48)
	for i := range line {
		a := 2 * math.Pi * float64(i) / float64(len(line))
		s := math.Sin(a)
		line[i] = point{x + size*s*s*s, y - size/16*(13*math.Cos(a)-5*math.Cos(2*a)-2*math.Cos(3*a)-math.Cos(4*a))}
	}
	r.add(colour, [][]point{line})
}

// rising has some things that go up from a place, one behind the other, and vanish. much is how large they are.
func (r *room) rising(many int, x, y, high, much float64, draw func(i int, x, y, size float64)) {
	if much < .03 {
		return
	}
	for i := range many {
		p := r.lap(.32, float64(i)/float64(many))
		draw(i, x+14*math.Sin(5*p+2*float64(i)), y-high*p, much*math.Sin(math.Pi*p))
	}
}

func (r *room) note(colour uint32, x, y, size float64) {
	if size < .06 {
		return
	}
	r.oval(colour, x, y, 7*size, 5.5*size)
	r.stroke(colour, 3*size, point{x + 6*size, y}, point{x + 6*size, y - 24*size}, point{x + 15*size, y - 18*size})
}

// rays go around a place, from a distance to another.
func (r *room) rays(colour uint32, wide, x, y, from, to, turn float64, many int) {
	if to-from < 1 {
		return
	}
	for i := range many {
		sin, cos := math.Sincos(turn + 2*math.Pi*float64(i)/float64(many))
		r.stroke(colour, wide, point{x + from*cos, y + from*sin}, point{x + to*cos, y + to*sin})
	}
}
