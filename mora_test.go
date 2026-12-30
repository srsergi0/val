package main

import (
	"math"
	"testing"
)

// Every face of hers is different and no solid has a hole in it.
func TestMora(t *testing.T) {
	seen := map[string]string{}
	for face := range faces {
		m, err := newMora()
		if err != nil {
			t.Fatal(err)
		}
		m.seed = 1
		for range 240 {
			m.blink = 1e9
			if err := m.advance(face, "apatica", false, mouthSound{}); err != nil {
				t.Fatal(err)
			}
		}
		m.draw()
		if other := seen[string(m.screen().Pix)]; other != "" {
			t.Errorf("%s and %s are the same", face, other)
		}
		seen[string(m.screen().Pix)] = face
	}
	solids := append([]*sheet{moraFace, moraFront, moraBack, moraSweater, moraSide, moraRoll, moraUnder}, moraFaceLit[:]...)
	solids = append(append(solids, moraShine[:]...), moraNeckLit[:]...)
	for i, s := range solids {
		for _, p := range s.points {
			if l := p.length(); math.IsNaN(l) || l > 7 {
				t.Fatalf("solid %d has a point at %v", i, p)
			}
		}
	}
}
