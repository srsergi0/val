package main

import (
	"image"
	"math"
)

// Solids that look like a flat drawing. They turn, bend and have perspective in three dimensions, but only the outline
// of each one is painted, with one colour, from the farthest to the nearest: no lights, no triangles and no depth to
// compare in each pixel. What is behind or on a side is simply painted darker.

type vec [3]float64

func (a vec) add(b vec) vec           { return vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a vec) sub(b vec) vec           { return vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a vec) times(k float64) vec     { return vec{a[0] * k, a[1] * k, a[2] * k} }
func (a vec) dot(b vec) float64       { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (a vec) length() float64         { return math.Sqrt(a.dot(a)) }
func (a vec) to(b vec, t float64) vec { return a.add(b.sub(a).times(t)) }

func (a vec) cross(b vec) vec {
	return vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// unit gives the direction, or the other one when there is none.
func (a vec) unit(other vec) vec {
	if l := a.length(); l > 1e-6 {
		return a.times(1 / l)
	}
	return other
}

// placing turns around the origin and then moves. x goes right, y down and z towards who looks.
type placing struct {
	x, y, z, at vec // where each axis ends
}

func (p placing) turn(v vec) vec {
	return p.x.times(v[0]).add(p.y.times(v[1])).add(p.z.times(v[2]))
}
func (p placing) apply(v vec) vec { return p.turn(v).add(p.at) }

// undo takes a point back to where it was before apply.
func (p placing) undo(v vec) vec {
	v = v.sub(p.at)
	return vec{p.x.dot(v), p.y.dot(v), p.z.dot(v)}
}

func (p placing) then(q placing) placing {
	return placing{q.turn(p.x), q.turn(p.y), q.turn(p.z), q.apply(p.at)}
}

// turned looks to the right (yaw), down (pitch) and leans clockwise (roll), in degrees, around a pivot.
func turned(yaw, pitch, roll float64, pivot vec) placing {
	sy, cy := math.Sincos(yaw * math.Pi / 180)
	sp, cp := math.Sincos(pitch * math.Pi / 180)
	sr, cr := math.Sincos(roll * math.Pi / 180)
	turn := func(v vec) vec {
		v = vec{v[0], v[1]*cp + v[2]*sp, v[2]*cp - v[1]*sp}
		v = vec{v[0]*cy + v[2]*sy, v[1], v[2]*cy - v[0]*sy}
		return vec{v[0]*cr - v[1]*sr, v[0]*sr + v[1]*cr, v[2]}
	}
	p := placing{x: turn(vec{1}), y: turn(vec{0, 1}), z: turn(vec{0, 0, 1})}
	p.at = pivot.sub(p.turn(pivot))
	return p
}

// tint is a colour ready to be mixed: red, green and blue from 0 to 255.
type tint vec

func rgb(v uint32) tint {
	return tint{float64(v >> 16), float64(v >> 8 & 255), float64(v & 255)}
}

func (c tint) mix(d tint, t float64) tint { return tint(vec(c).to(vec(d), min(1, max(0, t)))) }

// sheet is the only kind of surface: a grid of points. A mirrored one has its outside on the other face.
type sheet struct {
	rows, cols int
	points     []vec
	mirrored   bool
}

func newSheet(rows, cols int, at func(row, col int) vec) *sheet {
	s := &sheet{rows: rows, cols: cols, points: make([]vec, rows*cols)}
	for i := range s.points {
		s.points[i] = at(i/cols, i%cols)
	}
	return s
}

// part is a piece of a sheet: rows and columns from, up to and including to. The zero value is all of it.
type part struct{ row, col, lastRow, lastCol int }

type painter struct {
	frame   *image.RGBA
	brush   *brush
	project func(vec) vec // to pixels, and how much nearer things grow
	flat    []vec
	shown   []bool
	lines   [][2]vec
}

// see leaves in p.lines the outline of what is seen of a sheet: its outer face, or the inner one.
func (p *painter) see(m *sheet, at placing, piece part, inner bool) {
	if piece == (part{}) {
		piece = part{0, 0, m.rows - 1, m.cols - 1}
	}
	wide, tall := piece.lastCol-piece.col, piece.lastRow-piece.row
	p.flat, p.shown, p.lines = p.flat[:0], p.shown[:0], p.lines[:0]
	for row := piece.row; row <= piece.lastRow; row++ {
		for _, v := range m.points[row*m.cols+piece.col : row*m.cols+piece.lastCol+1] {
			p.flat = append(p.flat, p.project(at.apply(v)))
		}
	}
	// Each square is two triangles, seen or not.
	front := m.mirrored == inner
	sees := func(a, b, c vec) bool {
		area := (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
		return math.Abs(area) > 1e-9 && (area > 0) == front
	}
	for row := range tall {
		for col := range wide {
			i := row*(wide+1) + col
			a, b, c, d := p.flat[i], p.flat[i+1], p.flat[i+wide+1], p.flat[i+wide+2]
			p.shown = append(p.shown, sees(a, b, c), sees(b, d, c))
		}
	}
	// A side shared by two triangles that are seen cancels out: only the others are the outline.
	for row := range tall {
		for col := range wide {
			i, t := row*(wide+1)+col, 2*(row*wide+col)
			a, b, c, d := p.flat[i], p.flat[i+1], p.flat[i+wide+1], p.flat[i+wide+2]
			if p.shown[t] {
				if row == 0 || !p.shown[t-2*wide+1] {
					p.lines = append(p.lines, [2]vec{a, b})
				}
				if !p.shown[t+1] {
					p.lines = append(p.lines, [2]vec{b, c})
				}
				if col == 0 || !p.shown[t-1] {
					p.lines = append(p.lines, [2]vec{c, a})
				}
			}
			if p.shown[t+1] {
				if col == wide-1 || !p.shown[t+2] {
					p.lines = append(p.lines, [2]vec{b, d})
				}
				if row == tall-1 || !p.shown[t+2*wide] {
					p.lines = append(p.lines, [2]vec{d, c})
				}
				if !p.shown[t] {
					p.lines = append(p.lines, [2]vec{c, b})
				}
			}
		}
	}
}

// fill paints the last outline, moved some pixels.
func (p *painter) fill(c tint, right, down float64) {
	for _, l := range p.lines {
		p.brush.line(l[0][0]+right, l[0][1]+down, l[1][0]+right, l[1][1]+down)
	}
	p.brush.paint(p.frame, [3]byte{byte(c[0]), byte(c[1]), byte(c[2])})
}

func (p *painter) draw(m *sheet, at placing, c tint) {
	p.see(m, at, part{}, false)
	p.fill(c, 0, 0)
}
