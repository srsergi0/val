package main

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestAvatarPoses(t *testing.T) {
	a, err := newAvatar(avatarVal, nil)
	if err != nil {
		t.Fatal(err)
	}
	still := bytes.Clone(a.frame.Pix)
	try := func(face, body string, talking bool) {
		for i := range 120 {
			if err := a.advance(face, body, talking, mouthSound{level: math.Abs(math.Sin(float64(i) / 14))}); err != nil {
				t.Fatal(err)
			}
		}
		a.draw()
		for bone, pose := range a.now {
			for _, v := range pose.v {
				if math.IsNaN(v) || math.Abs(v) > 520 {
					t.Fatalf("%s/%s: bone %s flies away: %v", face, body, bone, pose.v)
				}
			}
		}
		if bytes.Equal(still, a.frame.Pix) {
			t.Fatalf("%s/%s: nothing moved", face, body)
		}
		copy(still, a.frame.Pix)
	}
	for face, bodies := range a.Auto {
		if face == "talk" {
			face = "neutral"
		}
		for _, body := range bodies {
			try(face, body, false)
			try(face, body, true)
		}
	}
	for body := range a.Bodies {
		try("neutral", body, false)
	}
	for range 10 { // on its own
		try("neutral", "", true)
	}
	if err := a.advance("nope", "", false, mouthSound{}); err == nil {
		t.Fatal("an unknown face must be refused")
	}
}

// The recording is a synthetic voice that says "Mi mamá me mima mucho".
func TestMouthFollowsVoice(t *testing.T) {
	raw, err := os.ReadFile("testdata/mi_mama_me_mima.pcm")
	if err != nil {
		t.Fatal(err)
	}
	now, heard := time.Now(), ""
	var sc scene
	for at := 0; at+2*frameSamples <= len(raw); at += 2 * frameSamples {
		voice := raw[at:]
		sc.hear(message{Voice: &voice}, now)
		for _, sound := range sc.mouth.sounds {
			best := lipSounds[slices.Index(sound.sounds[:], slices.Max(sound.sounds[:]))]
			if sound.level > .05 && !strings.HasSuffix(heard, best) {
				heard += best
			}
		}
	}
	t.Log(heard)
	rest := heard
	for _, want := range strings.Split("IMAMAMIMAMUSO", "") {
		_, after, found := strings.Cut(rest, want)
		if !found {
			t.Fatalf("%s is missing in %s", want, heard)
		}
		rest = after
	}
	var mouth mouthVoice
	voice := make([]float32, frameSamples)
	for i := range voice {
		voice[i] = float32(.3 * math.Sin(float64(i)/5))
	}
	mouth.heard(voice, nil, now)
	if sound, talking := mouth.at(now); sound.level < .9 || !talking {
		t.Fatalf("voice: %v %v", sound, talking)
	}
	if sound, talking := mouth.at(now.Add(200 * time.Millisecond)); sound.level != 0 || !talking {
		t.Fatalf("a short pause keeps talking with the mouth closed: %v %v", sound, talking)
	}
	if _, talking := mouth.at(now.Add(time.Second)); talking {
		t.Fatal("a long silence must end the speech")
	}
}

// Every sound has its own lips: m closes them, a opens them, o and u round them and i spreads them.
func TestLipShapes(t *testing.T) {
	a, err := newAvatar(avatarVal, nil)
	if err != nil {
		t.Fatal(err)
	}
	lips := map[string]lipPose{}
	for i, name := range lipSounds {
		voice := mouthSound{level: 1}
		voice.sounds[i] = 1
		for range 30 { // a quarter of a second
			if err := a.advance("neutral", "", true, voice); err != nil {
				t.Fatal(err)
			}
		}
		a.draw()
		lips[name] = a.lips
	}
	if lips["M"].Open > 2 || lips["A"].Open < 100 || lips["O"].Width > .7*lips["E"].Width || lips["U"].Width > lips["O"].Width || lips["I"].Width < lips["A"].Width {
		t.Fatalf("%+v", lips)
	}
}

func TestMood(t *testing.T) {
	now, yes := time.Now(), true
	for _, c := range []struct {
		age        time.Duration
		talking    bool
		said       []message
		face, body string
	}{
		{0, false, nil, "neutral", "saluda"},
		{time.Minute, true, nil, "atento", ""},
		{time.Minute, false, []message{{Waiting: &yes}}, "pensando", "pensativa"},
		{time.Minute, true, []message{{Waiting: &yes}}, "atento", ""}, // it keeps the conversation while it waits
		{time.Minute, true, []message{{Leaving: &yes}, {Face: "aburrido"}}, "alegre", "saluda"},
		{time.Minute, false, []message{{Waiting: &yes}, {Face: "aburrido"}}, "aburrido", ""},
		{time.Minute, true, []message{{Pose: "celebra"}}, "neutral", "celebra"},
		{time.Minute, true, []message{{Face: "nope", Pose: "nope"}}, "atento", ""},
	} {
		var s scene
		for _, m := range c.said {
			s.hear(m, now)
		}
		if face, body := s.mood(now, c.age, c.talking); face != c.face || body != c.body {
			t.Errorf("%+v: %s, %s", c, face, body)
		}
	}
}

// Without orders the face changes while it talks, in the mood of the last one it was asked for.
func TestUsualFaces(t *testing.T) {
	now := time.Now()
	for last, want := range map[string]int{"": len(usualFaces), "guino": len(cheerfulFaces), "triste": 1} {
		var s scene
		s.hear(message{Face: last}, now)
		seen := map[string]bool{}
		for at := expressionTime; at < time.Minute; at += time.Second {
			face, _ := s.mood(now.Add(at), at, true)
			if seen[face] = true; faces[face] == "" {
				t.Fatalf("after %q: unknown face %q", last, face)
			}
		}
		if len(seen) != want {
			t.Errorf("after %q it shows %v", last, seen)
		}
	}
}

// What is offered must exist: an unknown name would stop the video.
func TestExpressionsExist(t *testing.T) {
	a, err := newAvatar(avatarVal, nil)
	if err != nil {
		t.Fatal(err)
	}
	for face := range faces {
		if a.Poses[face] == nil || len(a.Auto[face]) == 0 {
			t.Errorf("face %q is not complete in avatar_val.json", face)
		}
	}
	for body := range poses {
		if a.Bodies[body] == nil {
			t.Errorf("pose %q is not in avatar_val.json", body)
		}
	}
	var out bytes.Buffer
	var about struct{ Faces, Poses map[string]string }
	if err := describe(nil, &out); err != nil || json.Unmarshal(out.Bytes(), &about) != nil || len(about.Faces) != len(faces) || len(about.Poses) != len(poses) {
		t.Errorf("%v: %s", err, out.String())
	}
}

// The whole program: it draws from the start and ends when nobody talks to it any more.
func TestRun(t *testing.T) {
	in, say := io.Pipe()
	show, out := io.Pipe()
	ended := make(chan error, 1)
	go func() { ended <- run(nil, in, out) }()
	picture, first := make([]byte, 360*640*3/2), []byte(nil)
	for i := range 12 {
		if i == 2 {
			_, _ = io.WriteString(say, `{"voice":"AAAA","waiting":true}`+"\n"+`{"face":"alegre"}`+"\n")
		}
		if _, err := io.ReadFull(show, picture); err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = bytes.Clone(picture)
		}
	}
	if bytes.Equal(first, picture) {
		t.Error("nothing moved")
	}
	say.Close()
	go func() { _, _ = io.Copy(io.Discard, show) }()
	select {
	case err := <-ended:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Error("it does not end")
	}
}
