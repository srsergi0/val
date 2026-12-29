package main

import (
	"math"
	"testing"
)

// Whatever can be asked of her is drawn in every style, every face is different, and none of her solids has a hole in it.
func TestNelaExpressions(t *testing.T) {
	for name, style := range map[string]func() canvas{
		"flat":        func() canvas { return newFlat() },
		"PlayStation": func() canvas { return newBlocks(2, 10, 7, nil) },
		"8 bits":      func() canvas { return newBlocks(4, 26, 10, nelaPalette) },
	} {
		seen := map[string]string{}
		for face := range faces {
			if _, ok := nelaFaces[face]; !ok {
				t.Fatalf("face %q is missing", face)
			}
			n, err := newNela(style(), 5)
			if err != nil {
				t.Fatal(err)
			}
			n.seed = 1
			for range 240 {
				n.blink = 1e9
				if err := n.advance(face, "apatica", false, mouthSound{}); err != nil {
					t.Fatal(err)
				}
			}
			n.draw()
			if other := seen[string(n.screen().Pix)]; other != "" {
				t.Errorf("%s: %s and %s are the same", name, face, other)
			}
			seen[string(n.screen().Pix)] = face
		}
	}
	for face := range nelaFaces {
		if faces[face] == "" {
			t.Errorf("nobody can ask for %q", face)
		}
	}
	n, _ := newNela(newFlat(), 5)
	for pose := range poses {
		if _, ok := n.poses[pose]; !ok {
			t.Errorf("pose %q is missing", pose)
		}
	}
	for name, m := range map[string]*sheet{"face": nelaFront, "nose": nelaNose, "hair": nelaBob, "body": nelaBody, "neck": nelaNeck} {
		for _, p := range m.points {
			if v := p.length(); math.IsNaN(v) || v > 7 {
				t.Fatalf("the %s has a point at %v", name, p)
			}
		}
	}
}

// The voice opens her mouth and moves her ears, and in silence it closes.
func TestNelaSpeaks(t *testing.T) {
	n, _ := newNela(newFlat(), 5)
	most, ears := 0.0, 0.0
	for i := range 600 {
		voice := mouthSound{level: math.Abs(math.Sin(float64(i) / 14))}
		voice.sounds[1+i/20%2] = 1
		if err := n.advance("neutral", "", true, voice); err != nil {
			t.Fatal(err)
		}
		most, ears = max(most, n.lips.open), max(ears, math.Abs(n.ears.now))
	}
	for range 240 {
		if err := n.advance("neutral", "", false, mouthSound{}); err != nil {
			t.Fatal(err)
		}
	}
	if most < .05 || ears < .05 || n.lips.open > .005 {
		t.Errorf("opened %.3f, ears moved %.3f, and ended at %.3f", most, ears, n.lips.open)
	}
}

func BenchmarkNela(b *testing.B) {
	n, _ := newNela(newFlat(), 5)
	for b.Loop() {
		n.draw()
	}
}

// The 8-bit style never shows a colour out of its palette, whatever the light.
func TestPalette(t *testing.T) {
	c, _ := newNela(newBlocks(4, 26, 10, nelaPalette), 15)
	allowed := map[[3]byte]bool{}
	for _, p := range nelaPalette {
		allowed[p.bytes()] = true
	}
	allowed[nelaTeeth], allowed[nelaInk] = true, true
	for _, face := range []string{"alegre", "enamorada", "avergonzada"} {
		for range 200 {
			if err := c.advance(face, "saluda", true, mouthSound{level: .8}); err != nil {
				t.Fatal(err)
			}
		}
		c.draw()
		for pix := c.screen().Pix; len(pix) > 0; pix = pix[4:] {
			if !allowed[[3]byte(pix)] {
				t.Fatalf("%s: colour %x is not in the palette", face, pix[:3])
			}
		}
	}
}
