package main

import (
	"image"
	"math"
	"math/bits"
)

// brush fills shapes with one solid colour. Only the pixels the outline crosses are calculated, with their exact
// coverage; what is between them is copied at once.
type brush struct {
	w, h        int
	change      []float32 // how much the coverage changes at each pixel, in rows of w+2
	marks       []uint64  // which of them are not zero
	words       int       // of marks in each row
	top, bottom int       // rows touched
	solid       []byte    // a row of the colour
	colour      [3]byte
}

func newBrush(w, h int) *brush {
	words := (w+2)/64 + 1
	return &brush{w: w, h: h, change: make([]float32, (w+2)*h), marks: make([]uint64, words*h), words: words, top: h, bottom: -1, solid: make([]byte, 4*w)}
}

// line adds a side of the outline. The sides can come in any order while together they close the shape.
func (b *brush) line(x0, y0, x1, y1 float64) {
	if y0 == y1 {
		return
	}
	way := float32(1)
	if y0 > y1 {
		x0, y0, x1, y1, way = x1, y1, x0, y0, -1
	}
	if y1 <= 0 || y0 >= float64(b.h) {
		return
	}
	lean := (x1 - x0) / (y1 - y0)
	if y0 < 0 {
		x0, y0 = x0-y0*lean, 0
	}
	y1 = min(y1, float64(b.h))
	first, last := int(y0), min(b.h-1, int(y1))
	b.top, b.bottom = min(b.top, first), max(b.bottom, last)
	width := float64(b.w)
	for y := first; y <= last; y++ {
		tall := min(y1, float64(y+1)) - max(y0, float64(y))
		if tall <= 0 {
			break
		}
		next := x0 + lean*tall
		rawLeft, rawRight := min(x0, next), max(x0, next)
		x0 = next
		if rawLeft >= width {
			continue
		}
		left, right := min(width, max(0, rawLeft)), min(width, max(0, rawRight))
		row, marks := b.change[y*(b.w+2):][:b.w+2], b.marks[y*b.words:][:b.words]
		if rawLeft < 0 { // what is out on the left covers the whole row
			out := tall * min(1, -rawLeft/(rawRight-rawLeft))
			row[0] += way * float32(out)
			marks[0] |= 1
			if rawRight <= 0 {
				continue
			}
		}
		if rawRight > rawLeft {
			tall *= (right - left) / (rawRight - rawLeft)
		}
		d, from := way*float32(tall), int(left)
		l := float32(left - float64(from))
		r := float32(right - float64(from))
		if r <= 1 { // inside one pixel
			after := d * (l + r) / 2
			row[from] += d - after
			row[from+1] += after
			marks[from>>6] |= 1 << (from & 63)
			marks[(from+1)>>6] |= 1 << ((from + 1) & 63)
			continue
		}
		// The coverage grows from one pixel to the next while the side goes through them.
		each, covered := d/(r-l), float32(0)
		for x := from; ; x++ {
			start, end := max(l, float32(x-from)), min(r, float32(x-from+1))
			var now float32 // of this pixel: all that was before, and half of its own piece
			if start < end {
				own := each * (end - start)
				now = each*(start-l) + own*(1-(start+end)/2+float32(x-from))
			} else {
				now = d
			}
			row[x] += now - covered
			marks[x>>6] |= 1 << (x & 63)
			covered = now
			if start >= end || x > b.w {
				break
			}
		}
	}
}

func (b *brush) shape(points []point) {
	last := points[len(points)-1]
	for _, p := range points {
		b.line(last[0], last[1], p[0], p[1])
		last = p
	}
}

// paint fills what the lines enclose, and leaves the brush clean.
func (b *brush) paint(frame *image.RGBA, colour [3]byte) {
	if colour != b.colour || b.solid[3] == 0 {
		b.colour = colour
		for i := 0; i < len(b.solid); i += 4 {
			b.solid[i], b.solid[i+1], b.solid[i+2], b.solid[i+3] = colour[0], colour[1], colour[2], 255
		}
	}
	for y := b.top; y <= b.bottom; y++ {
		row, marks := b.change[y*(b.w+2):][:b.w+2], b.marks[y*b.words:][:b.words]
		pixels := frame.Pix[y*frame.Stride:][:4*b.w]
		covered, from := float32(0), 0
		for word, set := range marks {
			for set != 0 {
				x := word<<6 + bits.TrailingZeros64(set)
				set &= set - 1
				b.run(pixels, from, min(x, b.w), covered)
				covered, from = covered+row[x], x
				row[x] = 0
			}
			marks[word] = 0
		}
		b.run(pixels, from, b.w, covered) // up to the border, when the shape goes on outside
	}
	b.top, b.bottom = b.h, -1
}

func (b *brush) run(pixels []byte, from, to int, covered float32) {
	covered = float32(math.Abs(float64(covered)))
	if from >= to || covered < .002 {
		return
	}
	if covered > .998 {
		copy(pixels[4*from:4*to], b.solid)
		return
	}
	k := int(covered * 256)
	for i := 4 * from; i < 4*to; i += 4 {
		p := pixels[i : i+3 : i+3]
		for ch := range p {
			p[ch] += byte((int(b.colour[ch]) - int(p[ch])) * k >> 8)
		}
	}
}
