package main

import (
	"math"
	"testing"
)

// Whatever can be asked of her is drawn, every face is different, and no solid has a hole in it.
func TestVera(t *testing.T) {
	seen := map[string]string{}
	for face := range faces {
		if _, ok := veraFaces[face]; !ok {
			t.Fatalf("face %q is missing", face)
		}
		v, _ := newVera()
		v.seed = 1
		for range 240 {
			v.blink = 1e9
			if err := v.advance(face, "apatica", false, mouthSound{}); err != nil {
				t.Fatal(err)
			}
		}
		v.draw()
		if other := seen[string(v.screen().Pix)]; other != "" {
			t.Errorf("%s and %s are the same", face, other)
		}
		seen[string(v.screen().Pix)] = face
	}
	for name, m := range map[string]*sheet{"face": veraFace, "light": veraLight, "neck": veraNeck, "sweater": veraSweater, "shadow": veraDusk, "skirt": veraWaist} {
		for _, p := range m.points {
			if l := p.length(); math.IsNaN(l) || l > 7 {
				t.Fatalf("the %s has a point at %v", name, p)
			}
		}
	}
}

// With her arms open she measures from tip to tip about as much as from head to toe, and her hand is that of an adult.
func TestVeraProportions(t *testing.T) {
	v, err := veraStanding(100, 100, vec{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	h, fingers := v.freeHand()
	tip := fingers[1].line[3]
	if ratio := 2 * tip[0] / (veraCrown - .30); ratio < .9 || ratio > 1.05 {
		t.Errorf("from tip to tip there is %.2f of her height", ratio)
	}
	if ratio := tip.sub(h.wrist).length() / (veraCrown - veraChin); ratio < .58 || ratio > .82 {
		t.Errorf("the hand is %.2f of the head", ratio)
	}
	for i, f := range fingers[:4] {
		for k := range 2 {
			if a, b := f.line[k+1].sub(f.line[k]).length(), f.line[k+2].sub(f.line[k+1]).length(); a <= b {
				t.Errorf("bone %d of finger %d is not longer than the next one", k, i)
			}
		}
	}
	if _, err := veraDesign(); err != nil {
		t.Error(err)
	}
}
