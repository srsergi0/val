package main

import (
	"image"
	"math"
	"math/rand/v2"
	"testing"
)

// The brush covers each pixel exactly as much as the shape does, also when the shape goes out of the picture.
func TestBrush(t *testing.T) {
	const w, h, slices = 90, 70, 64
	b, frame := newBrush(w, h), image.NewRGBA(image.Rect(0, 0, w, h))
	random := rand.New(rand.NewPCG(1, 2))
	for round := range 300 {
		var shape []point
		x, y, size, corners := random.Float64()*w, random.Float64()*h, 1+random.Float64()*60, 3+round%7
		for i := range corners {
			sin, cos := math.Sincos(2 * math.Pi * (float64(i) + random.Float64()*.8) / float64(corners))
			shape = append(shape, point{x + size*cos, y + size*sin})
		}
		clear(frame.Pix)
		b.shape(shape)
		b.paint(frame, [3]byte{255, 255, 255})
		for y := range h {
			var covered [w]float64
			for slice := range slices {
				at := float64(y) + (float64(slice)+.5)/slices
				last := shape[len(shape)-1]
				for _, p := range shape {
					if (last[1] <= at) != (p[1] <= at) {
						from, sign := last[0]+(at-last[1])*(p[0]-last[0])/(p[1]-last[1]), 1.0
						if p[1] < last[1] {
							sign = -1
						}
						for x := range covered {
							covered[x] += sign / slices * min(1, max(0, float64(x+1)-from))
						}
					}
					last = p
				}
			}
			for x, want := range covered {
				if got := float64(frame.RGBAAt(x, y).R) / 255; math.Abs(got-math.Abs(want)) > .02 {
					t.Fatalf("round %d, pixel %d,%d: covered %.3f, not %.3f; shape %v", round, x, y, got, math.Abs(want), shape)
				}
			}
		}
	}
	for i, v := range b.change {
		if v != 0 {
			t.Fatalf("the brush is not clean at %d", i)
		}
	}
}
