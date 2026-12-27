package main

import (
	_ "embed"
	"encoding/json"
	"math"
	"sync"
	"time"
)

// The lips follow the sounds of the voice, not only its loudness. A tiny neural network, trained with
// synthetic Spanish voices, tells every 10 ms which sound it hears; each sound has its lips in avatar_val.json.

//go:embed avatar_lips.json
var lipsModel []byte

// lipSounds are the outputs of the network, in order: silence, the vowels, m/b/p/v, f, s/ch and any other consonant.
var lipSounds = []string{"sil", "A", "E", "I", "O", "U", "M", "F", "S", "L"}

// The voice arrives as 16 kHz mono samples, one piece every 60 ms.
const (
	sampleRate   = 16000
	frameSamples = 960
)

const (
	soundStep   = 160 // samples between sounds: 10 ms
	soundWindow = 400
	soundFFT    = 512
	soundBands  = 20
	soundLead   = 4    // steps the lips go ahead of the voice: drawing them takes that long
	soundReach  = 5    // steps the network looks to each side
	soundAhead  = 1700 // samples needed after the ones that are playing
)

// mouthSound is what the voice does at one moment.
type mouthSound struct {
	level  float64     // loudness from 0 to 1, against its own recent peak
	sounds [10]float64 // how likely each of lipSounds is
}

type soundFeatures [soundBands + 1]float64

type lipsNetwork struct {
	Offsets []int       `json:"offsets"`
	W1      [][]float64 `json:"w1"` // by input, then by hidden unit
	B1      []float64   `json:"b1"`
	W2      [][]float64 `json:"w2"`
	B2      []float64   `json:"b2"`

	window [soundWindow]float64
	bands  [soundBands][soundFFT/2 + 1]float64
}

var lipsNet = sync.OnceValue(func() *lipsNetwork {
	n := &lipsNetwork{}
	if err := json.Unmarshal(lipsModel, n); err != nil {
		panic("avatar_lips.json: " + err.Error())
	}
	for i := range n.window {
		n.window[i] = .5 - .5*math.Cos(2*math.Pi*float64(i)/soundWindow)
	}
	mel := func(hz float64) float64 { return 1127 * math.Log(1+hz/700) }
	low, high := mel(100), mel(7000)
	edge := func(i int) float64 {
		return 700 * (math.Exp((low+(high-low)*float64(i)/(soundBands+1))/1127) - 1)
	}
	for b := range n.bands {
		from, middle, to := edge(b), edge(b+1), edge(b+2)
		for k := range n.bands[b] {
			hz := float64(k) * sampleRate / soundFFT
			n.bands[b][k] = max(0, min((hz-from)/(middle-from), (to-hz)/(to-middle)))
		}
	}
	return n
})

// features describes the timbre of one window, and leaves its mean loudness in the last place.
func (n *lipsNetwork) features(samples []float32) (f soundFeatures) {
	var re, im [soundFFT]float64
	for i, s := range samples[:soundWindow] {
		re[i] = float64(s) * n.window[i]
	}
	fft(re[:], im[:])
	mean := 0.0
	for b := range n.bands {
		power := 1e-4
		for k, weight := range n.bands[b] {
			power += weight * (re[k]*re[k] + im[k]*im[k])
		}
		f[b] = math.Log(power)
		mean += f[b] / soundBands
	}
	for b := range n.bands {
		f[b] = (f[b] - mean) / 2
	}
	f[soundBands] = mean
	return f
}

// classify tells the sound in the middle of 2*soundReach+1 steps.
func (n *lipsNetwork) classify(around []soundFeatures) (out [10]float64) {
	hidden := append([]float64(nil), n.B1...)
	input := 0
	for _, offset := range n.Offsets {
		for _, x := range around[soundReach+offset] {
			for h, weight := range n.W1[input] {
				hidden[h] += x * weight
			}
			input++
		}
	}
	copy(out[:], n.B2)
	for h, x := range hidden {
		for o, weight := range n.W2[h] {
			out[o] += max(0, x) * weight
		}
	}
	top, sum := out[0], 0.0
	for _, x := range out {
		top = max(top, x)
	}
	for o := range out {
		out[o] = math.Exp(out[o] - top)
		sum += out[o]
	}
	for o := range out {
		out[o] /= sum
	}
	return out
}

// fft is the classic radix-2 transform, in place.
func fft(re, im []float64) {
	n := len(re)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			re[i], re[j], im[i], im[j] = re[j], re[i], im[j], im[i]
		}
	}
	for size := 2; size <= n; size *= 2 {
		for k := range size / 2 {
			sin, cos := math.Sincos(-2 * math.Pi * float64(k) / float64(size))
			for a := k; a < n; a += size {
				b := a + size/2
				x, y := re[b]*cos-im[b]*sin, re[b]*sin+im[b]*cos
				re[a], im[a], re[b], im[b] = re[a]+x, im[a]+y, re[a]-x, im[a]-y
			}
		}
	}
}

// mouthVoice keeps the sounds of the piece of voice that is playing.
type mouthVoice struct {
	mu       sync.Mutex
	since    time.Time // when the first sound starts to play
	sounds   []mouthSound
	voiced   time.Time
	past     [soundWindow]float32
	features [2 * soundReach]soundFeatures // of the last steps
	timbre   float64                       // recent peak of the mean loudness the network uses
	peak     float64
}

// heard receives the voice about to play, and what is already waiting behind it.
func (m *mouthVoice) heard(frame, ahead []float32, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	net := lipsNet()
	// A short or empty frame is followed by silence.
	voice := make([]float32, soundWindow+frameSamples+soundAhead)
	copy(voice, m.past[:])
	copy(voice[soundWindow:], frame)
	copy(voice[soundWindow+frameSamples:], ahead)
	copy(m.past[:], voice[frameSamples:])

	const steps = frameSamples / soundStep
	features := m.features[:]
	m.since, m.sounds = now, m.sounds[:0]
	for i := range steps {
		next := soundWindow + (i+soundLead+soundReach)*soundStep
		f := net.features(voice[next-soundWindow/2:])
		m.timbre = max(f[soundBands], m.timbre-.003, -4)
		f[soundBands] = (f[soundBands] - m.timbre) / 2
		features = append(features, f)

		at, sum := next-soundReach*soundStep-soundStep, 0.0
		for _, s := range voice[at:][:2*soundStep] {
			sum += float64(s) * float64(s)
		}
		rms := math.Sqrt(sum / (2 * soundStep))
		m.peak = max(rms, m.peak*.999, .02) // under .02 it is noise, not a voice
		m.sounds = append(m.sounds, mouthSound{math.Pow(rms/m.peak, .8), net.classify(features[i:])})
	}
	copy(m.features[:], features[steps:])
}

// at returns the sound now, and whether the voice is speaking: short pauses between words count as speaking.
func (m *mouthVoice) at(now time.Time) (mouthSound, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sound := mouthSound{sounds: [10]float64{1}}
	if i := int(now.Sub(m.since) / (soundStep * time.Second / sampleRate)); i >= 0 && i < len(m.sounds) {
		sound = m.sounds[i]
	}
	if sound.level > .12 {
		m.voiced = now
	}
	return sound, now.Sub(m.voiced) < 600*time.Millisecond
}

const lipsTalking = "talking" // the variant of the mouth slot that is drawn by drawLips

// lipPose is the shape of the lips for one sound, in the units of the drawing.
type lipPose struct {
	Open   float64 `json:"open"`
	Width  float64 `json:"width"` // half of it
	Upper  float64 `json:"upper"` // part of the opening that the upper lip makes
	Lift   float64 `json:"lift"`  // of the corners
	Lip    float64 `json:"lip"`   // thickness
	Teeth  float64 `json:"teeth"`
	Under  float64 `json:"under"` // lower teeth
	Tongue float64 `json:"tongue"`
}

func (l *lipPose) values() [8]*float64 {
	return [8]*float64{&l.Open, &l.Width, &l.Upper, &l.Lift, &l.Lip, &l.Teeth, &l.Under, &l.Tongue}
}

// moveLips mixes the shapes of the sounds heard, so each one leans on its neighbours as in real speech.
func (a *avatar) moveLips(voice mouthSound, talking bool) {
	sounds := voice.sounds
	const silence, lipsTogether = 0, 6
	switch {
	case !talking || voice.level < .05:
		sounds = [10]float64{silence: 1}
	case sounds[lipsTogether] > .5: // m, b and p are only read if the lips really touch
		sounds = [10]float64{lipsTogether: 1}
	}
	var goal lipPose
	for i, sound := range lipSounds {
		shape := a.Lips.Shapes[sound]
		for k, value := range shape.values() {
			*goal.values()[k] += *value * sounds[i]
		}
	}
	goal.Open *= .6 + .45*voice.level
	goal.Lift *= a.face.to.smile
	rate := 45.0
	if goal.Open < a.lips.Open {
		rate = 65 // lips close faster than they open
	}
	for k, value := range goal.values() {
		approach(a.lips.values()[k], *value, rate)
	}
}

// drawLips draws the mouth between two curves, so teeth and tongue never leave it.
func (a *avatar) drawLips(m matrix) {
	const steps = 18
	l := a.lips
	var upper, lower, teeth, under, tongue [steps + 1]point
	for i := range upper {
		x := 2*float64(i)/steps - 1
		x = math.Sin(x * math.Pi / 2) // more points at the corners, where it bends
		px := a.Lips.At[0] + x*l.Width
		middle := a.Lips.At[1] + x*a.Lips.Tilt - x*x*l.Lift
		open := l.Open * math.Sqrt(max(0, 1-math.Pow(math.Abs(x), 2.4)))
		top, bottom := middle-open*l.Upper, middle+open*(1-l.Upper)
		bite := min(top+l.Teeth, bottom)
		upper[i], lower[i], teeth[i] = point{px, top}, point{px, bottom}, point{px, bite}
		under[i] = point{px, max(bottom-l.Under, bite)}
		tongue[i] = point{px, max(bottom-l.Tongue*max(0, 1-x*x*1.6), bite)}
	}
	between := func(a, b [steps + 1]point) [][]point {
		shape := append([]point(nil), a[:]...)
		for i := range b {
			shape = append(shape, b[steps-i])
		}
		return [][]point{shape}
	}
	draw := func(part int, lines [][]point) {
		a.lipParts[part].lines = lines
		a.fill(a.frame, a.lipParts[part], m)
	}
	draw(0, append(strokeShapes([][]point{upper[:], lower[:]}, l.Lip), between(upper, lower)...))
	if l.Open < 4 {
		return
	}
	draw(1, between(upper, lower))
	draw(2, between(tongue, lower))
	draw(3, between(upper, teeth))
	draw(3, between(under, lower))
}
