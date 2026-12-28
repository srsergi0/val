package main

import (
	"maps"
	"math"
	"slices"
	"testing"
)

// Going from any pose to any other, arms keep their bones, hair does not stretch and nothing flies away.
func TestAvatar3DHoldsTogether(t *testing.T) { forEach(t, holdsTogether) }

func forEach(t *testing.T, test func(*testing.T, *avatarCustom)) {
	for who, custom := range characters {
		if custom != nil && custom.other != nil {
			continue // it has its own engine
		}
		t.Run(who, func(t *testing.T) {
			t.Parallel()
			test(t, custom)
		})
	}
}

func holdsTogether(t *testing.T, custom *avatarCustom) {
	a, err := newAvatar(avatarVal, custom)
	if err != nil {
		t.Fatal(err)
	}
	s := a.solid
	for _, name := range slices.Sorted(maps.Keys(poses)) {
		if _, ok := bodyPoses[name]; !ok {
			t.Fatalf("pose %q has no arms", name)
		}
	}
	allFaces := slices.Sorted(maps.Keys(faces))
	for _, from := range slices.Sorted(maps.Keys(poses)) {
		for _, to := range slices.Sorted(maps.Keys(poses)) {
			for i := range 150 {
				body := from
				if i >= 60 {
					body = to
				}
				if err := a.advance(allFaces[i/50], body, true, mouthSound{level: math.Abs(math.Sin(float64(i) / 14))}); err != nil {
					t.Fatal(err)
				}
				if i%10 != 0 {
					continue
				}
				shoulder, elbow, wrist := s.arms[0].joints()
				if u, f := elbow.sub(shoulder).length(), wrist.sub(elbow).length(); math.Abs(u-arm3D) > 1 || math.Abs(f-arm3D) > 1 {
					t.Fatalf("%s to %s: arm of %.0f and forearm of %.0f", from, to, u, f)
				}
				up := func(v vec) vec { return vec{v[0], -v[1], v[2]} }
				g := s.arms[0].grip(wrist, wrist.sub(elbow).unit(vec{}))
				if wrong := strained(up(elbow.sub(shoulder)), up(wrist.sub(elbow)), actHand{up(g.fingers), up(g.palm)}); wrong != "" {
					t.Fatalf("%s to %s: %s", from, to, wrong)
				}
				for k := s.hairLoose * hairCols; k < len(s.hair.now); k++ {
					if long := s.hair.now[k].sub(s.hair.now[k-hairCols]).length(); !(long < 1.35*s.hair.long[k] && long > .5*s.hair.long[k]) {
						t.Fatalf("%s to %s: a lock of %.0f measures %.0f", from, to, s.hair.long[k], long)
					}
					if away := s.hair.now[k].sub(s.head.apply(s.hair.rest[k])).length(); !(away < 330) {
						t.Fatalf("%s to %s: the hair is %.0f away", from, to, away)
					}
				}
			}
			a.draw()
		}
	}
}

// Hair stays a little behind when the head turns and settles soon, without waving at every small movement.
func TestHairSwings(t *testing.T) {
	var h hair3D
	upright := turned(0, 0, 0, neckAt)
	h.grow(lookVal, upright)
	tip := len(h.rest) - hairCols
	away := func(head placing) float64 { return h.now[tip].sub(head.apply(h.rest[tip])).length() }
	aside := turned(25, 0, 0, neckAt)
	h.advance(aside)
	if behind := away(aside); behind < 15 || behind > 60 {
		t.Errorf("after a sudden turn the tip is %.0f behind", behind)
	}
	for range 60 {
		h.advance(aside)
	}
	if away(aside) > 8 {
		t.Errorf("a second later it is still %.0f away", away(aside))
	}
	most := 0.0
	for i := range 240 { // nodding while talking
		head := turned(0, 0, 1.4*math.Sin(4.3*float64(i)/60), neckAt)
		head.at[1] += 7 * math.Sin(5.1*float64(i)/60)
		h.advance(head)
		if i > 90 {
			most = max(most, away(head))
		}
	}
	if most > 6 {
		t.Errorf("talking moves it %.0f", most)
	}
}

// It comes to the camera and goes away from it, and never so much that the head leaves the picture.
func TestAvatar3DDepth(t *testing.T) { forEach(t, depth) }

func depth(t *testing.T, custom *avatarCustom) {
	head := func(t *testing.T, face, body string, still bool) (wide float64) {
		a, err := newAvatar(avatarVal, custom)
		if err != nil {
			t.Fatal(err)
		}
		s := a.solid
		if still { // without what each phrase adds by chance
			s.takeUntil = math.Inf(1)
		}
		for i := range 360 {
			if err := a.advance(face, body, true, mouthSound{level: math.Abs(math.Sin(float64(i) / 14))}); err != nil {
				t.Fatal(err)
			}
			if i < 120 || i%10 != 0 {
				continue
			}
			left, right := math.Inf(1), math.Inf(-1)
			for _, v := range s.skull.points {
				p := s.project(s.head.apply(v))
				left, right = min(left, p[0]), max(right, p[0])
			}
			wide = max(wide, right-left)
			if hat := s.project(s.head.apply(vec{460, min(hatTop, s.hairRows[0]), 0})); left < 0 || right > float64(a.Size[0]) || hat[1] < 0 {
				t.Fatalf("%s, %s: the head goes from %.0f to %.0f and the hat to %.0f", face, body, left, right, hat[1])
			}
		}
		return wide
	}
	for _, face := range slices.Sorted(maps.Keys(faces)) {
		t.Run(face, func(t *testing.T) {
			t.Parallel()
			for _, body := range slices.Sorted(maps.Keys(poses)) {
				head(t, face, body, false)
			}
		})
	}
	if near, far := head(t, "picara", "escucha", true), head(t, "asustada", "susto", true); near < 1.3*far {
		t.Errorf("the head measures %.0f when it comes near and %.0f when it goes away", near, far)
	}
}

// While talking the head takes a direction and a distance for each phrase, and stays there until the next.
func TestAvatar3DHoldsEachPhrase(t *testing.T) { forEach(t, holdsEachPhrase) }

func holdsEachPhrase(t *testing.T, custom *avatarCustom) {
	a, err := newAvatar(avatarVal, custom)
	if err != nil {
		t.Fatal(err)
	}
	s := a.solid
	nearest, farthest, takes := math.Inf(-1), math.Inf(1), 0
	var since float64
	var held vec
	for i := range 60 * 120 {
		at := float64(i) / 120
		level := .5 + .5*math.Sin(25*at)
		if math.Mod(at, 3) > 2.6 { // a pause every three seconds
			level = 0
		}
		if err := a.advance("neutral", "ambas", true, mouthSound{level: level}); err != nil {
			t.Fatal(err)
		}
		now := s.head.apply(vec{330, 600, 0})
		if s.takeSince != since {
			since = s.takeSince
			takes++
		}
		switch age := a.t - since; {
		case age < 1.2:
			held = now
		case now.sub(held).length() > 40:
			t.Fatalf("%.1f s: in the middle of a phrase the head moved %.0f", at, now.sub(held).length())
		}
		nearest, farthest = max(nearest, now[2]), min(farthest, now[2])
	}
	if takes < 15 || takes > 30 {
		t.Errorf("%d changes in a minute", takes)
	}
	if nearest-farthest < 180 {
		t.Errorf("the head only comes %.0f nearer", nearest-farthest)
	}
}

// Neither waiting nor talking makes it raise the hands: that is for strong feelings.
func TestAvatar3DKeepsHandsLow(t *testing.T) { forEach(t, keepsHandsLow) }

func keepsHandsLow(t *testing.T, custom *avatarCustom) {
	a, err := newAvatar(avatarVal, custom)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 60 * 120 {
		talking := i/600%2 == 1
		before := a.body.to.name
		if err := a.advance("neutral", "", talking, mouthSound{level: math.Abs(math.Sin(float64(i) / 14))}); err != nil {
			t.Fatal(err)
		}
		if i == 600 && a.body.to.name != before {
			t.Errorf("it goes from %s to %s only because it starts to talk", before, a.body.to.name)
		}
		if y := a.solid.arms[0].now[1]; i > 240 && y < 120 {
			t.Fatalf("%.1f s, %s: the hand is %.0f under the shoulder", a.t, a.body.to.name, y)
		}
	}
}
