package main

import (
	"bytes"
	"math"
	"os"
	"slices"
	"testing"
	"time"
)

// Whatever can be asked of her is drawn, and every face is different from the others.
func TestSumiExpressions(t *testing.T) {
	seen := map[string]string{}
	for face := range faces {
		look, ok := sumiFaces[face]
		if !ok {
			t.Fatalf("face %q is missing", face)
		}
		s, _ := newSumi()
		s.seed, s.blink = 1, 1e9
		s.face, s.felt, s.wall, s.lips = face, face, look.wall, look.mouth
		s.draw()
		if other := seen[string(s.frame.Pix)]; other != "" {
			t.Errorf("%s and %s are the same", face, other)
		}
		seen[string(s.frame.Pix)] = face
	}
	for _, sound := range append([]string{"AA"}, lipSounds[1:]...) {
		if _, ok := sumiSounds[sound]; !ok {
			t.Errorf("there are no lips for %s", sound)
		}
	}
	s, _ := newSumi()
	for pose := range poses {
		if _, ok := s.poses[pose]; !ok {
			t.Errorf("pose %q is missing", pose)
		}
	}
	for face := range sumiFaces {
		if faces[face] == "" {
			t.Errorf("nobody can ask for %q", face)
		}
	}
}

// Sumi is hidden: nobody can choose her. To bring her back, this goes in characters, in looks.go.
var hiddenSumi = &avatarCustom{Name: "Sumi", other: func() (character, error) { return newSumi() },
	Manner: "a woman of 25, deadpan and laconic: few words, dry jokes said with a straight face, and a tenderness that slips out when it matters"}

// With the recording the mouth opens and closes, and it ends as it was; the wall changes with the mood.
func TestSumiSpeaks(t *testing.T) {
	raw, err := os.ReadFile("testdata/mi_mama_me_mima.pcm")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	show, err := newShow(hiddenSumi, now)
	if err != nil {
		t.Fatal(err)
	}
	s := show.character.(*sumi)
	most, closed := 0.0, 0
	for at := 0; at < len(raw)+16000*4; at += 2 * frameSamples {
		voice := raw[min(at, len(raw)):]
		show.hear(message{Voice: &voice}, now)
		for range 6 {
			now = now.Add(10 * time.Millisecond)
			if err := show.picture(now); err != nil {
				t.Fatal(err)
			}
			most = max(most, s.lips.open)
			if most > .05 && s.mouth == "M" && s.lips.open < .012 {
				closed++
			}
		}
	}
	if most < .06 || closed < 5 || s.lips.open > .005 {
		t.Errorf("opened %.3f, closed %d times, and ended at %.3f", most, closed, s.lips.open)
	}
	show.hear(message{Face: "triste"}, now)
	for range 60 {
		now = now.Add(20 * time.Millisecond)
		if err := show.picture(now); err != nil {
			t.Fatal(err)
		}
	}
	if c := ink(sumiFaces["triste"].wall); !bytes.Equal(s.frame.Pix[:3], c[:]) {
		t.Errorf("the wall is %v", s.frame.Pix[:3])
	}
}

// A line keeps its thickness whatever way it goes, and does not leave marks out of it.
func TestPenStroke(t *testing.T) {
	for angle := 0.0; angle < 2*math.Pi; angle += .3 {
		p := newPen(200, 200)
		sin, cos := math.Sincos(angle)
		p.stroke([]point{{100 - 80*cos, 100 - 80*sin}, {100, 100}, {100 + 80*cos, 100 + 80*sin}}, false, 10, 0, ink(0xffffff))
		area := 0.0
		for i := 0; i < len(p.frame.Pix); i += 4 {
			area += float64(p.frame.Pix[i]) / 255
		}
		if want := 160*10 + math.Pi*25; math.Abs(area-want) > .1*want {
			t.Errorf("at %.1f it covers %.0f, not %.0f", angle, area, want)
		}
	}
}

// The outline of some points leaves none out.
func TestHull(t *testing.T) {
	around := hull([]point{{0, 0}, {4, 0}, {2, 1}, {4, 4}, {2, 0}, {0, 4}, {1, 3}})
	if len(around) != 4 {
		t.Fatalf("a square has %d corners: %v", len(around), around)
	}
	for _, corner := range []point{{0, 0}, {4, 0}, {4, 4}, {0, 4}} {
		if !slices.Contains(around, corner) {
			t.Errorf("%v is missing", corner)
		}
	}
}
