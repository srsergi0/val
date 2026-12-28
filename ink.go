package main

import (
	"cmp"
	"image"
	"math"
	"slices"
)

// pen draws as a brush full of ink does: flat colours inside thick outlines that are never quite even.
// Whoever uses it gives lines in the space of the character; they are smoothed once they are on the picture.
type pen struct {
	*brush
	frame *image.RGBA
	boil  float64 // changing it draws every outline again by hand
	lines int     // drawn so far in this picture, so that each one has its own hand
	soft  []point
	next  []point
}

func newPen(w, h int) *pen {
	return &pen{brush: newBrush(w, h), frame: image.NewRGBA(image.Rect(0, 0, w, h))}
}

func (p *pen) begin(boil float64) { p.boil, p.lines = boil, 0 }

func ink(colour uint32) [3]byte { return [3]byte{byte(colour >> 16), byte(colour >> 8), byte(colour)} }

// smooth joins points with a curve. A point given twice is a corner. The result is only good until the next call.
func (p *pen) smooth(points []point, closed bool) []point {
	const steps = 6
	n := len(points)
	at := func(i int) point {
		if closed {
			return points[(i+n)%n]
		}
		return points[max(0, min(n-1, i))]
	}
	last := n - 1
	if closed {
		last = n
	}
	p.soft = append(p.soft[:0], points[0])
	for i := range last {
		a, b, c, d := at(i-1), at(i), at(i+1), at(i+2)
		if b == c {
			continue
		}
		for k := 1; k <= steps; k++ {
			t := float64(k) / steps
			var q point
			for x := range q {
				// Kochanek's, with a little less swing than Catmull and Rom's
				in, out := .45*(c[x]-a[x]), .45*(d[x]-b[x])
				q[x] = b[x] + t*(in+t*(3*(c[x]-b[x])-2*in-out+t*(in+out-2*(c[x]-b[x]))))
			}
			p.soft = append(p.soft, q)
		}
	}
	return p.soft
}

func (p *pen) fill(points []point, colour [3]byte) {
	p.shape(p.smooth(points, true))
	p.paint(p.frame, colour)
}

// hull is the outline that surrounds some points, which are left in another order.
func hull(points []point) (around []point) {
	slices.SortFunc(points, func(a, b point) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	for range 2 {
		start := len(around)
		for _, p := range points {
			for n := len(around); n >= start+2 && (around[n-1][0]-around[n-2][0])*(p[1]-around[n-2][1]) <= (around[n-1][1]-around[n-2][1])*(p[0]-around[n-2][0]); n-- {
				around = around[:n-1]
			}
			around = append(around, p)
		}
		around = around[:len(around)-1] // it is the first one of the other half
		slices.Reverse(points)
	}
	return around
}

// round covers a disc.
func (p *pen) round(at point, r float64) {
	sides := max(8, min(30, int(6+r/2)))
	x, y := at[0]+r, at[1]
	for k := 1; k <= sides; k++ {
		sin, cos := math.Sincos(2 * math.Pi * float64(k) / float64(sides))
		p.line(x, y, at[0]+r*cos, at[1]+r*sin)
		x, y = at[0]+r*cos, at[1]+r*sin
	}
}

// limb covers a line with a different radius at each point. Several can be covered before a single paint.
// Where it hardly turns it is a ribbon, which only has two sides to fill; where it does, there is a joint.
func (p *pen) limb(line []point, radius func(i int) float64) {
	at := line[0]
	r := radius(0)
	p.round(at, r)
	var way, left, right point // the sides of the ribbon at the last point
	open := false
	for i := 1; i < len(line); i++ {
		to, next := line[i], radius(i)
		dx, dy := to[0]-at[0], to[1]-at[1]
		long := math.Hypot(dx, dy)
		if long < 1e-6 {
			continue
		}
		now := point{dx / long, dy / long}
		if turn := math.Abs(way[0]*now[1] - way[1]*now[0]); open && (turn > .4 || turn*r > .7*long || way[0]*now[0]+way[1]*now[1] < 0) {
			p.line(left[0], left[1], right[0], right[1])
			p.round(at, r)
			open = false
		}
		if !open {
			left, right = point{at[0] + now[1]*r, at[1] - now[0]*r}, point{at[0] - now[1]*r, at[1] + now[0]*r}
			p.line(right[0], right[1], left[0], left[1])
			open = true
		}
		a, b := point{to[0] + now[1]*next, to[1] - now[0]*next}, point{to[0] - now[1]*next, to[1] + now[0]*next}
		p.line(left[0], left[1], a[0], a[1])
		p.line(b[0], b[1], right[0], right[1])
		at, r, way, left, right = to, next, now, a, b
	}
	if open {
		p.line(left[0], left[1], right[0], right[1])
		p.round(at, r)
	}
}

// stroke draws a line with the brush. It is thinner at the ends by as much as thin says, from 0 to 1.
func (p *pen) stroke(points []point, closed bool, wide, thin float64, colour [3]byte) {
	const every = 5.0 // pixels between one shake of the hand and the next
	soft := p.smooth(points, closed)
	p.lines++
	p.next = append(p.next[:0], soft[0])
	left := every
	for i := 1; i < len(soft); i++ {
		a, b := soft[i-1], soft[i]
		long := math.Hypot(b[0]-a[0], b[1]-a[1])
		for at := left; at < long; at += every {
			t := at / long
			p.next = append(p.next, point{a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1])})
			left += every
		}
		left -= long
	}
	p.next = append(p.next, soft[len(soft)-1])
	n := len(p.next)
	shake := func(i int, of float64) float64 {
		v := math.Sin(float64(i)*12.9898+float64(p.lines)*78.233+p.boil*37.719+of) * 43758.5453
		return 2*(v-math.Floor(v)) - 1
	}
	if !closed {
		for i := range p.next {
			p.next[i][0] += .035 * wide * shake(i, 1)
			p.next[i][1] += .035 * wide * shake(i, 2)
		}
	}
	p.limb(p.next, func(i int) float64 {
		r := wide / 2 * (1 + .09*shake(i, 0))
		if !closed && thin > 0 {
			end := min(1, float64(min(i, n-1-i))/max(1, .3*float64(n)))
			r *= 1 - thin*(1-end)
		}
		return r
	})
	p.paint(p.frame, colour)
}
