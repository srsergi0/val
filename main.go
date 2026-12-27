// Val is an animated character that speaks: it takes the voice of a call and draws, in real time, who says it.
// It knows nothing about calls. Whoever runs one starts this program and talks to it as README.md explains.
package main

import (
	"bufio"
	"cmp"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	videoFPS       = 24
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

// run draws until in ends, and writes each picture to out as raw yuv420p.
func run(custom *avatarCustom, in io.Reader, out io.Writer) error {
	a, err := newAvatar(avatarVal, custom)
	if err != nil {
		return err
	}
	var s scene
	done := make(chan error, 1)
	go func() {
		lines := json.NewDecoder(bufio.NewReader(in))
		for {
			var m message
			if err := lines.Decode(&m); err == io.EOF {
				done <- nil
				return
			} else if err != nil {
				done <- fmt.Errorf("wrong message: %w", err)
				return
			}
			s.hear(m, time.Now())
		}
	}()
	picture := make([]byte, a.Size[0]*a.Size[1]*3/2)
	tick := time.NewTicker(time.Second / videoFPS)
	defer tick.Stop()
	start := time.Now()
	last, owed := start, 0.0
	for {
		select {
		case err := <-done:
			return err
		case <-tick.C:
		}
		now := time.Now()
		owed += min(now.Sub(last).Seconds(), .25) // after a stall, go on from where it was
		last = now
		sound, talking := s.mouth.at(now)
		face, body := s.mood(now, now.Sub(start), talking)
		for ; owed >= avatarStep; owed -= avatarStep {
			if err := a.advance(face, body, talking, sound); err != nil {
				return err
			}
		}
		a.draw()
		yuv420(a.frame, picture)
		if _, err := out.Write(picture); err != nil {
			return err
		}
	}
}

// describe is what whoever runs the call needs to know before it starts.
func describe(custom *avatarCustom, out io.Writer) error {
	about := map[string]any{"faces": faces, "poses": poses}
	if custom != nil {
		about["voice"], about["instructions"] = custom.Voice, custom.instructions()
	}
	return json.NewEncoder(out).Encode(about)
}

func main() {
	folder, _ := os.UserConfigDir()
	path := flag.String("character", filepath.Join(folder, "val", "avatar.json"), "file of your own character; without it, Val")
	port := flag.Int("port", 0, "of the creator; 0 takes a free one")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: val [-character file] describe | run | creator\nSee README.md.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if err := start(flag.Arg(0), *path, *port); err != nil {
		fmt.Fprintln(os.Stderr, "val:", err)
		os.Exit(1)
	}
}

func start(command, path string, port int) error {
	if command == "creator" {
		listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			return err
		}
		token := rand.Text()
		fmt.Printf("Open http://%s/creator#%s\nThe character is saved in %s\n", listener.Addr(), token, path)
		return http.Serve(listener, creator(path, token))
	}
	if command != "describe" && command != "run" {
		flag.Usage()
		os.Exit(2)
	}
	custom, err := readAvatar(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "val: %s cannot be used, showing Val: %v\n", path, err)
	}
	if command == "describe" {
		return describe(custom, os.Stdout)
	}
	return run(custom, os.Stdin, os.Stdout)
}
