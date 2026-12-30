package main

import (
	"image"
	"math"
)

// canvas is a style of drawing. A character says once what she is made of, from the farthest to the nearest, and each
// style turns that into a picture: what comes later covers what was there. Places are in the space of actor.go.
type canvas interface {
	// begin starts a picture. project is the one of the actor, and zoom the pixels of one unit seen from one unit
	// away in a picture of 640 pixels high.
	begin(project func(vec) (x, y, far float64), zoom float64, wall tint, view actView)
	solid(m *sheet, at func(vec) vec, c tint, inside bool)
	hem(m *sheet, rows int, at func(vec) vec, c tint) // a line under the last rows of a solid that has its own colour
	ball(at vec, r float64, c tint)
	limb(line []vec, radius []float64, c, fold tint) // fold tells it from what is behind with the same colour
	hand(n *actor, at func(vec) vec, colours handInk)
	head(h drawnHead)
	end()
	screen() *image.RGBA // the last picture
}

// drawnHead is a face: the solids it is on, and what is painted on them in two ways, with lines and with a few pixels.
type drawnHead struct {
	front, nose *sheet
	at          func(vec) vec
	skin        tint
	lines       func(p *pen, see func(vec) (point, float64))
	dots        func(d *dots)
}

func (c tint) bytes() [3]byte { return [3]byte{byte(c[0]), byte(c[1]), byte(c[2])} }

func tintOf(c [3]byte) tint { return tint{float64(c[0]), float64(c[1]), float64(c[2])} }

var upright = placing{x: vec{1}, y: vec{0, 1}, z: vec{0, 0, 1}}

// flat paints each solid as a silhouette of one colour, as a vector drawing.
type flat struct {
	*pen
	solids painter
	see    func(vec) (point, float64)
	room   *room       // behind everything, instead of a wall of one colour; nil without one
	still  *image.RGBA // the room, already painted, if the camera does not move
}

func newFlat() *flat { return newFlatOf(screenWide, screenHigh) }

func newFlatIn(furnish func(*room)) *flat {
	f := newFlat()
	f.room = newRoom(furnish)
	if lying() {
		f.still = f.room.painted()
	}
	return f
}

func newFlatOf(w, h int) *flat {
	f := &flat{pen: newPen(w, h)}
	f.solids = painter{frame: f.frame, brush: f.brush}
	return f
}

func (f *flat) end() {}

func (f *flat) screen() *image.RGBA { return f.frame }

func (f *flat) begin(project func(vec) (x, y, far float64), zoom float64, wall tint, view actView) {
	f.pen.begin(0)
	middle := point{float64(f.w) / 2, float64(f.h) / 2}
	f.see = func(p vec) (point, float64) {
		x, y, far := project(p)
		return point{middle[0] + x*zoom, middle[1] - y*zoom}, zoom / max(.3, far)
	}
	switch {
	case f.still != nil:
		f.room.repaint(f.brush, f.still)
		copy(f.frame.Pix, f.still.Pix)
		return
	case f.room != nil:
		f.room.refresh()
		f.room.draw(f.brush, f.frame, view.behind(zoom), nil)
		return
	}
	c := wall.bytes()
	for i := 0; i < len(f.frame.Pix); i += 4 {
		f.frame.Pix[i], f.frame.Pix[i+1], f.frame.Pix[i+2], f.frame.Pix[i+3] = c[0], c[1], c[2], 255
	}
}

func (f *flat) look(m *sheet, piece part, at func(vec) vec, inside bool) {
	f.solids.project = func(p vec) vec { q, size := f.see(at(p)); return vec{q[0], q[1], size} }
	f.solids.see(m, upright, piece, inside)
}

func (f *flat) solid(m *sheet, at func(vec) vec, c tint, inside bool) {
	f.look(m, part{}, at, inside)
	f.solids.fill(c, 0, 0)
}

func (f *flat) hem(m *sheet, rows int, at func(vec) vec, c tint) {
	f.look(m, part{m.rows - 1 - rows, 0, m.rows - 1, m.cols - 1}, at, false)
	f.solids.fill(c, 0, 1.6)
}

func (f *flat) ball(at vec, r float64, c tint) {
	q, size := f.see(at)
	var around [72]point
	for i := range around {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(len(around)))
		around[i] = point{q[0] + r*size*cos, q[1] + r*size*sin}
	}
	f.shape(around[:])
	f.paint(f.frame, c.bytes())
}

func (f *flat) limb(line []vec, radius []float64, c, fold tint) {
	var places []point
	var thick []float64
	for i, p := range line {
		q, size := f.see(p)
		places, thick = append(places, q), append(thick, size*radius[i])
	}
	// The line around it grows from nothing: at the shoulder the arm and the body are one.
	if fold != c {
		f.pen.limb(places, func(i int) float64 { return min(1.3*thick[i], thick[i]-1+2.6*smooth((float64(i)-2)/5)) })
		f.paint(f.frame, fold.bytes())
	}
	f.pen.limb(places, func(i int) float64 { return thick[i] })
	f.paint(f.frame, c.bytes())
}

func (f *flat) hand(n *actor, at func(vec) vec, colours handInk) {
	f.inkHand(n, colours, func(p vec) (point, float64) { return f.see(at(p)) }).draw()
}

func (f *flat) head(h drawnHead) {
	f.solid(h.nose, h.at, h.skin, false)
	f.solid(h.front, h.at, h.skin, false)
	h.lines(f.pen, func(p vec) (point, float64) { return f.see(h.at(p)) })
}
