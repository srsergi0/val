package main

import (
	"bytes"
	"maps"
	"slices"
	"testing"
	"time"
)

// Several faces share one program in a browser: moving and drawing some may not change how another one looks.
func TestFacesTogether(t *testing.T) {
	now := time.Now()
	names := slices.Sorted(maps.Keys(characters))
	names = append(names, names...) // two of each
	var shows []*show
	for _, name := range names {
		s, err := newShow(characters[name], now)
		if err != nil {
			t.Fatal(err)
		}
		shows = append(shows, s)
	}
	picture := func(s *show, after time.Duration) []byte {
		if err := s.picture(now.Add(after)); err != nil {
			t.Fatal(err)
		}
		return bytes.Clone(s.screen().Pix)
	}
	before := make([][]byte, len(shows))
	for i, s := range shows {
		before[i] = picture(s, 200*time.Millisecond)
	}
	for i, s := range shows {
		s.draw() // everybody else has drawn since
		if !bytes.Equal(s.screen().Pix, before[i]) {
			t.Errorf("%s (%d) looks different after the others", names[i], i)
		}
		before[i] = nil
		picture(s, 900*time.Millisecond) // and now it moves, before the next one is compared
	}
}
