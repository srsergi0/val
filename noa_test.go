package main

import (
	"encoding/binary"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"testing"
	"time"
)

func noaForTest(t testing.TB) *noa {
	n, err := newNoa()
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Whatever can be asked of her exists, and is drawn differently.
func TestNoaExpressions(t *testing.T) {
	n := noaForTest(t)
	for face := range faces {
		if _, ok := actMoods[face]; !ok || !slices.Contains(n.Faces, face) {
			t.Errorf("face %q is not complete", face)
		}
	}
	for body := range poses {
		if _, ok := actPoses[body]; !ok {
			t.Errorf("pose %q is missing", body)
		}
	}
	for face, mood := range actMoods {
		for _, body := range []string{mood.resting, mood.restingToo} {
			if _, ok := actPoses[body]; !ok && body != "" {
				t.Errorf("%s rests in the unknown pose %q", face, body)
			}
		}
	}
	for _, sound := range lipSounds[1:] {
		if !slices.Contains(n.Sounds, sound) {
			t.Errorf("there are no lips for %s", sound)
		}
	}
	if n.advance("nope", "", false, mouthSound{}) == nil || n.advance("neutral", "nope", false, mouthSound{}) == nil {
		t.Error("an unknown face or pose must be refused")
	}
}

// strained tells what a left arm could not do.
func strained(upper, fore vec, h actHand) string {
	fore = fore.unit(vec{})
	up := upper.times(-1).sub(fore.times(-upper.dot(fore))).unit(vec{}) // where the thumb is in a handshake
	turn := math.Atan2(h.palm.dot(up), h.palm.dot(fore.cross(up)))
	fold, sway := math.Asin(-h.palm.dot(fore)), math.Asin(h.palm.cross(h.along).dot(fore)*-1)
	if math.Abs(turn) > 1.46 || fold < -1.06 || fold > 1.16 || sway < -.51 || sway > .34 {
		return fmt.Sprintf("the forearm turns %.2f, and the wrist folds %.2f and goes %.2f to the thumb", turn, fold, sway)
	}
	return ""
}

func TestWrist(t *testing.T) {
	down, front := vec{0, -1, 0}, vec{0, 0, 1} // the arm of a handshake: the palm looks at the other hand and the thumb goes up
	for _, c := range []struct {
		name string
		ask  actHand
		free bool // it is given as it was asked
	}{
		{"handshake", actHand{front, vec{-1, 0, 0}}, true},
		{"holding a tray", actHand{front, vec{-.1, 1, 0}.unit(vec{})}, false},
		{"palm up", actHand{front, vec{-.3, 1, 0}.unit(vec{})}, true},
		{"palm out", actHand{front, vec{1, 0, 0}}, false},
		{"stop", actHand{vec{0, .8, .6}, vec{-.2, -.6, .8}}, false},
		{"thumb to the arm", actHand{vec{0, 1, 0}, vec{-1, 0, 0}}, false},
	} {
		got := c.ask.inReach(down, front)
		if wrong := strained(down, front, got); wrong != "" {
			t.Errorf("%s: %s", c.name, wrong)
		}
		if math.Abs(got.along.dot(got.palm)) > 1e-9 || math.Abs(got.along.length()-1) > 1e-9 {
			t.Errorf("%s: the hand is not square: %v", c.name, got)
		}
		if c.free && (got.along.sub(c.ask.along).length() > 1e-9 || got.palm.sub(c.ask.palm).length() > 1e-9) {
			t.Errorf("%s: asked for %v and got %v", c.name, c.ask, got)
		}
	}
}

// Going from any pose to any other the arm keeps its bones, the wrist folds as a real one and the hand never turns over at once.
func TestNoaHandHoldsTogether(t *testing.T) {
	names := slices.Sorted(maps.Keys(actPoses))
	for _, from := range names {
		t.Run(from, func(t *testing.T) {
			t.Parallel()
			n := noaForTest(t)
			for _, to := range names {
				for i := range 240 {
					body := from
					if i >= 120 {
						body = to
					}
					before := n.hand
					if err := n.advance("neutral", body, true, mouthSound{level: math.Abs(math.Sin(float64(i) / 14))}); err != nil {
						t.Fatal(err)
					}
					shoulder, elbow, wrist := n.joints(&n.now)
					if u, f := elbow.sub(shoulder).length(), wrist.sub(elbow).length(); !(math.Abs(u-actUpper) < .01 && math.Abs(f-actFor) < .01) {
						t.Fatalf("to %s: arm of %.2f and forearm of %.2f", to, u, f)
					}
					if wrong := strained(elbow.sub(shoulder), wrist.sub(elbow), n.hand); wrong != "" {
						t.Fatalf("to %s: %s", to, wrong)
					}
					if a, b := between(before.along, n.hand.along).length(), between(before.palm, n.hand.palm).length(); !(a < .35 && b < .35) {
						t.Fatalf("to %s: in one step the hand turns %.2f and the palm %.2f", to, a, b)
					}
				}
				n.draw()
			}
		})
	}
}

// Hers is a left hand: with the palm towards the phone, the thumb is on the side of her face. Folded, the fingers end
// near the palm and the thumb closes over them.
func TestHand(t *testing.T) {
	n := noaForTest(t)
	n.heldHand = actHand{vec{0, 1, 0}, vec{0, 0, 1}}
	n.held[actRest].now, n.held[actIndex].now, n.held[actSpread].now = 0, 0, 1
	h, open := n.freeHand()
	if thumb := open[4].line[3]; thumb[0] > h.wrist[0]-.5*h.long {
		t.Errorf("the thumb is at %v and the wrist at %v", thumb, h.wrist)
	}
	fist := h.fingers(1, 1, 0)
	for i := range 4 {
		long := func(f finger) float64 { return f.line[3].sub(f.line[0]).length() }
		if long(fist[i]) > .55*long(open[i]) {
			t.Errorf("finger %d does not fold", i)
		}
		for k := range 3 {
			if a, b := open[i].line[k+1].sub(open[i].line[k]).length(), fist[i].line[k+1].sub(fist[i].line[k]).length(); math.Abs(a-b) > 1e-9 {
				t.Errorf("bone %d of finger %d changes from %.3f to %.3f", k, i, a, b)
			}
		}
	}
	if over := fist[4].line[3].sub(h.wrist).dot(h.palm); over < fist[1].line[2].sub(h.wrist).dot(h.palm) {
		t.Error("the thumb goes through the fingers")
	}
}

// The recording says "Mi mamá me mima mucho": her lips touch, open, and rest when it ends.
func TestNoaSpeaks(t *testing.T) {
	raw, err := os.ReadFile("testdata/mi_mama_me_mima.pcm")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s, err := newShow(characters["noa"], now)
	if err != nil {
		t.Fatal(err)
	}
	n, seen := s.character.(*noa), map[string]int{}
	for at := 0; at < len(raw)+16000*4; at += 2 * frameSamples {
		voice := raw[min(at, len(raw)):]
		s.hear(message{Voice: &voice}, now)
		for range 6 {
			now = now.Add(10 * time.Millisecond)
			if err := s.picture(now); err != nil {
				t.Fatal(err)
			}
			seen[n.mouth]++
		}
	}
	if seen["M"] < 10 || seen["A"]+seen["AA"] < 10 || len(seen) < 5 {
		t.Errorf("lips shown: %v", seen)
	}
	if n.mouth != "" {
		t.Errorf("after the voice she still has the lips of %s", n.mouth)
	}
}

// Ten minutes of a phone held by hand: it moves without jumps, never loses her and never shows where the room ends.
func TestNoaCamera(t *testing.T) {
	n := noaForTest(t)
	n.speaks = 1
	var x, y, most float64
	for i := range 14400 {
		v := n.view(float64(i) / 24)
		atX, atY := (v.yaw-v.at[0]/(n.lens.at[2]+v.at[2]))*noaZoom, (v.pitch-v.at[1]/(n.lens.at[2]+v.at[2]))*noaZoom
		if step := math.Hypot(atX-x, atY-y); i > 0 && step > 3 {
			t.Fatalf("it jumps %.1f pixels", step)
		}
		x, y = atX, atY
		most = max(most, math.Hypot(x, y))
		roll := math.Abs(v.roll) * noaHigh / 2
		if math.Hypot(x, y) > 24 || math.Abs(v.at[0]/roomFar-v.yaw)*noaZoom+roll > roomEdge || math.Abs(v.pitch-v.at[1]/roomFar)*noaZoom+roll > roomEdge {
			t.Fatalf("it goes too far: %+v", v)
		}
	}
	if most < 4 {
		t.Error("it is almost still")
	}
}

// Neither waiting nor talking makes her raise the hand: that is for strong feelings.
func TestNoaKeepsHandLow(t *testing.T) {
	n := noaForTest(t)
	for i := range 120 * 120 {
		if err := n.advance("neutral", "", i > 60*120, mouthSound{level: math.Abs(math.Sin(float64(i) / 14))}); err != nil {
			t.Fatal(err)
		}
		if high := n.now[actWrist+1].now; high > 4.35 {
			t.Fatalf("the hand is at %.2f in %s", high, n.body)
		}
	}
}

func BenchmarkCharacters(b *testing.B) {
	voice := make([]byte, 2*(frameSamples+soundAhead))
	for i := range len(voice) / 2 {
		binary.LittleEndian.PutUint16(voice[2*i:], uint16(int16(9000*math.Sin(float64(i)/9))))
	}
	for _, who := range slices.Sorted(maps.Keys(characters)) {
		b.Run(who, func(b *testing.B) {
			now := time.Now()
			s, err := newShow(characters[who], now)
			if err != nil {
				b.Fatal(err)
			}
			out := make([]byte, len(s.screen().Pix)*3/8)
			for b.Loop() {
				s.hear(message{Voice: &voice}, now)
				now = now.Add(time.Second / 24)
				if err := s.picture(now); err != nil {
					b.Fatal(err)
				}
				yuv420(s.screen(), out)
			}
		})
	}
}
