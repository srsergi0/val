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
		}
	}
	if len(who) != 6 {
		t.Fatalf("%d characters measured", len(who))
	}
	for name, n := range who {
		h, _ := n.freeHand()
		middle := h.fingers(0, 0, 0)[1].line
		long := middle[3].sub(h.wrist).length()
		if ratio := long / (n.upper + n.forearm); ratio < .30 || ratio > .38 {
			t.Errorf("%s: the hand is %.2f of the arm", name, ratio)
		}
		if ratio := n.forearm / n.upper; ratio < .8 || ratio > .92 {
			t.Errorf("%s: the forearm is %.2f of the arm", name, ratio)
		}
		if ratio := middle[3].sub(middle[0]).length() / long; ratio < .45 || ratio > .52 {
			t.Errorf("%s: the fingers are %.2f of the hand", name, ratio)
		}
	}
}
