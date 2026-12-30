package main

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

// Every character fills the picture of a webcam, and nobody holds it: what is behind does not move.
func TestHorizontal(t *testing.T) {
	screenWide = lyingWide
	defer func() { screenWide = standingWide }()
	var out bytes.Buffer
	var about struct{ Size [2]int }
	if err := describe(nil, &out); err != nil || json.Unmarshal(out.Bytes(), &about) != nil || about.Size != [2]int{1136, 640} {
		t.Fatalf("size %v, %v", about.Size, err)
	}
	for name, custom := range characters {
		now := time.Now()
		s, err := newShow(custom, now)
		if err != nil {
			t.Fatal(err)
		}
		var first []byte
		s.hear(message{Pose: "ambas"}, now) // the widest one
		for i := range 48 {
			now = now.Add(time.Second / videoFPS)
			if err := s.picture(now); err != nil {
				t.Fatal(name, err)
			}
			b := s.screen().Bounds()
			if b.Dx() != 1136 || b.Dy() != 640 {
				t.Fatalf("%s draws %v", name, b)
			}
			sides := []byte{}
			for y := range 640 { // both edges, where she never gets
				row := s.screen().Pix[y*s.screen().Stride:]
				sides = append(append(sides, row[:4*100]...), row[4*1036:4*1136]...)
			}
			if i == 0 {
				first = sides
			} else if !bytes.Equal(first, sides) {
				t.Fatalf("%s: the room moves, or an arm gets to the edge", name)
			}
		}
		for i := 3; i < len(first); i += 4 {
			if first[i] != 255 {
				t.Fatalf("%s: a side is empty", name)
			}
		}
	}
}

// With nothing to hold both hands talk, but not as a mirror, and there are gestures for one. With a phone only one is free.
func TestBothHands(t *testing.T) {
	if noa, _ := newNoa(); noa.other != nil {
		t.Fatal("the hand of the phone is free")
	}
	screenWide = lyingWide
	defer func() { screenWide = standingWide }()
	noa, _ := newNoa()
	for body, both := range map[string]bool{"ambas": true, "explica": true, "saluda": false} {
		for range 200 {
			if err := noa.advance("neutral", body, false, mouthSound{}); err != nil {
				t.Fatal(err)
			}
		}
		_, _, one := noa.joints(&noa.held)
		_, _, other := noa.other.joints(&noa.other.held)
		if one[1] < 3.9 || (other[1] > 3.9) != both || one == other {
			t.Errorf("%s: hands at %.2f and %.2f", body, one, other)
		}
	}
}

// Before a laptop the head is about half of the picture, with some air over it, and the picture ends at the chest.
func TestLaptopFrame(t *testing.T) {
	screenWide = lyingWide
	defer func() { screenWide = standingWide }()
	noa, _ := newNoa()
	sumi, _ := newSumi()
	nela, _ := newNela(newFlat(), 5)
	vera, _ := newVera()
	mora, _ := newMora()
	for name, n := range map[string]*actor{"noa": &noa.actor, "sumi": &sumi.actor, "nela": &nela.actor, "vera": &vera.actor, "mora": &mora.actor} {
		see := n.project(actView{})
		high := func(y float64) float64 {
			_, at, _ := see(vec{0, y, 0})
			return .5 - at*n.lens.zoom/screenHigh // 0 is the top of the picture and 1 the bottom
		}
		top, chin, waist := high(5.95), high(4.8), high(3.4)
		if top < .05 || top > .25 || chin-top < .38 || chin-top > .6 || waist < 1 {
			t.Errorf("%s: from %.2f to %.2f, and the waist at %.2f", name, top, chin, waist)
		}
	}
}
