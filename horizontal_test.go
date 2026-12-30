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
