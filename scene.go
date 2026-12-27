package main

import (
	"cmp"
	"encoding/binary"
	"sync"
	"time"
)

const (
	expressionTime = 6 * time.Second
	helloTime      = 2600 * time.Millisecond
)

// What can be asked of it, and how it looks: the voice AI reads this to choose.
var (
	faces = map[string]string{
		"neutral": "calm", "alegre": "laughing", "pensando": "thinking", "sorprendido": "surprised", "atento": "attentive and friendly",
		"guino": "a wink, for jokes", "aburrido": "bored", "emocionado": "thrilled", "confundido": "confused", "picara": "mischievous",
		"triste": "sad, for bad news", "preocupada": "worried", "asustada": "scared", "avergonzada": "embarrassed", "enamorada": "touched, in love",
		"orgullosa": "proud", "dormida": "asleep, only if the person asks for it", "enojada": "angry, only if the person asks for it",
	}
	poses = map[string]string{
		"cruzados": "arms crossed", "escucha": "listening", "pensativa": "finger on the chin", "relajada": "hand on the hip", "apatica": "apathetic",
		"expectante": "eager", "explica": "explaining with a hand", "explica2": "speaking of oneself", "ambas": "explaining openly", "saluda": "waving",
		"encoge": "shrugging", "susto": "startled", "celebra": "celebrating",
	}
)

// message is one line of standard input. Only what changes is sent.
type message struct {
	Voice   *[]byte `json:"voice"`   // 16-bit samples that start to play now: 60 ms, and what is known of the ones behind
	Waiting *bool   `json:"waiting"` // it looks something up
	Leaving *bool   `json:"leaving"` // it says goodbye
	Face    string  `json:"face"`    // for a few seconds
	Pose    string  `json:"pose"`
}

// scene is what the character knows of the call.
type scene struct {
	mouth            mouthVoice
	mu               sync.Mutex
	waiting, leaving bool
	face, pose       string
	chosen           time.Time
}

func (s *scene) hear(m message, now time.Time) {
	if m.Voice != nil {
		voice := make([]float32, min(len(*m.Voice)/2, frameSamples+soundAhead))
		for i := range voice {
			voice[i] = float32(int16(binary.LittleEndian.Uint16((*m.Voice)[2*i:]))) / 32768
		}
		playing := min(len(voice), frameSamples)
		s.mouth.heard(voice[:playing], voice[playing:], now)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if m.Waiting != nil {
		s.waiting = *m.Waiting
	}
	if m.Leaving != nil {
		s.leaving = *m.Leaving
	}
	if faces[m.Face] != "" || poses[m.Pose] != "" { // an unknown one is ignored: the call goes on
		s.face, s.pose, s.chosen = m.Face, m.Pose, now
		if faces[s.face] == "" {
			s.face = ""
		}
		if poses[s.pose] == "" {
			s.pose = ""
		}
	}
}

// mood tells how the character feels and stands. An empty body lets it choose.
func (s *scene) mood(now time.Time, age time.Duration, talking bool) (face, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.leaving:
		return "alegre", "saluda"
	case now.Sub(s.chosen) < expressionTime:
		return cmp.Or(s.face, "neutral"), s.pose
	case age < helloTime:
		return "neutral", "saluda"
	case s.waiting && !talking:
		return "pensando", "pensativa"
	}
	return "neutral", ""
}

// show is one character on screen, moved by the clock.
type show struct {
	*avatar
	scene
	start, last time.Time
	owed        float64
}

func newShow(custom *avatarCustom, now time.Time) (*show, error) {
	a, err := newAvatar(avatarVal, custom)
	return &show{avatar: a, start: now, last: now}, err
}

// picture leaves in frame how it looks now.
func (s *show) picture(now time.Time) error {
	s.owed += min(now.Sub(s.last).Seconds(), .25) // after a stall, go on from where it was
	s.last = now
	sound, talking := s.scene.mouth.at(now)
	face, body := s.mood(now, now.Sub(s.start), talking)
	for ; s.owed >= avatarStep; s.owed -= avatarStep {
		if err := s.advance(face, body, talking, sound); err != nil {
			return err
		}
	}
	s.avatar.draw()
	return nil
}
