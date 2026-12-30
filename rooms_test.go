package main

import (
	"math"
	"testing"
)

// Ten minutes of a phone held by hand: the room moves less than what is painted of it out of the picture.
func TestRoomMargin(t *testing.T) {
	sumi, _ := newSumi()
	nela, _ := newNela(newFlat(), 5)
	vera, _ := newVera()
	mora, _ := newMora()
	for name, c := range map[string]struct {
		*actor
		zoom float64
	}{"sumi": {&sumi.actor, sumiZoom}, "nela": {&nela.actor, nelaZoom}, "vera": {&vera.actor, veraZoom}, "mora": {&mora.actor, veraZoom}} {
		c.speaks = 1
		most := 0.0
		for i := range 14400 {
			at := c.view(float64(i) / 24).behind(c.zoom)
			for _, corner := range []point{{0, 0}, {standingWide, 0}, {0, screenHigh}, {standingWide, screenHigh}} {
				q := at.apply(corner)
				most = max(most, math.Abs(q[0]-corner[0]), math.Abs(q[1]-corner[1]))
			}
		}
		if most < 5 || most > 100 {
			t.Errorf("the room of %s moves %.0f pixels", name, most)
		}
	}
}
