package main

import (
	"testing"
	"time"
)

// A real hand is a third of the arm, from the shoulder to the wrist, and the forearm is a little shorter than the arm.
// Those with a large head may have it a little larger.
func TestProportions(t *testing.T) {
	who := map[string]*actor{}
	for name, custom := range characters {
		s, err := newShow(custom, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		switch c := s.character.(type) {
		case *noa:
			who[name] = &c.actor
		case *sumi:
			who[name] = &c.actor
		case *nela:
			who[name] = &c.actor
		case *vera:
			who[name] = &c.actor
		case *mora:
			who[name] = &c.actor
		}
	}
	if len(who) != 5 {
		t.Fatalf("%d characters measured", len(who))
	}
	for name, n := range who {
		h, _ := n.freeHand()
		middle := h.fingers(0, 0, 0)[1].line
		long := middle[3].sub(h.wrist).length()
		if ratio := long / (n.upper + n.forearm); ratio < .30 || ratio > .38 {
			t.Errorf("%s: the hand is %.2f of the arm", name, ratio)
		}
		if ratio := long / n.forearm; ratio < .66 || ratio > .80 { // Leonardo's is .67, but it is also as long as the face, and these heads are larger than in life
			t.Errorf("%s: the hand is %.2f of the forearm", name, ratio)
		}
		if ratio := n.forearm / n.upper; ratio < .8 || ratio > .92 {
			t.Errorf("%s: the forearm is %.2f of the arm", name, ratio)
		}
		if ratio := middle[3].sub(middle[0]).length() / long; ratio < .45 || ratio > .52 {
			t.Errorf("%s: the fingers are %.2f of the hand", name, ratio)
		}
	}
}

// The forearm is wider than the palm, and the cuff at least as wide as the wrist that comes out of it.
func TestSleeves(t *testing.T) {
	nela, _ := newNela(newFlat(), 5)
	vera, _ := newVera()
	mora, _ := newMora()
	for name, c := range map[string]struct {
		n *actor
		s dressed
	}{"nela": {&nela.actor, nelaSleeve}, "vera": {&vera.actor, veraArm}, "mora": {&mora.actor, moraArm}} {
		palm := c.n.build.palm[3][2] * c.n.palmLong
		if wide := c.s.wide(.65); wide < 1.2*palm {
			t.Errorf("%s: the forearm is %.3f and the palm %.3f", name, wide, palm)
		}
		if wide := c.s.wide(.92); wide < 1.2*c.n.build.heel[0]*c.n.palmLong {
			t.Errorf("%s: the cuff is %.3f and the wrist %.3f", name, wide, c.n.build.heel[0]*c.n.palmLong)
		}
	}
}
