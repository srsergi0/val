package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"maps"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The character shown in video calls is a puppet: flat shapes hung from bones, described in avatar_val.json.
// Every bone follows its pose like a spring, so it gathers strength, overshoots and settles.

//go:embed avatar_val.json
var avatarVal []byte

type point [2]float64

type matrix [6]float64

func (m matrix) apply(p point) point {
	return point{m[0]*p[0] + m[2]*p[1] + m[4], m[1]*p[0] + m[3]*p[1] + m[5]}
}

// Movements of a bone. The squash keeps the volume: what it loses in height it gains in width.
const (
	turn = iota
	moveX
	moveY
	size
	squash
)

var channels = map[string]int{"r": turn, "x": moveX, "y": moveY, "s": size, "q": squash}

type bonePose struct {
	v       [5]float64
	stretch float64 // height only: closing the eyes, opening the mouth
}

// avatarPart is a filled shape or a stroke. "if" shows it only with one variant ("mouth:open"), and "morph"
// makes it a curve that changes smoothly between the variants of that slot.
type avatarPart struct {
	In     string                `json:"in"`
	If     string                `json:"if"`
	Fill   string                `json:"fill"`
	Stroke string                `json:"stroke"`
	Width  float64               `json:"w"`
	Path   string                `json:"d"`
	Oval   []float64             `json:"e"`
	Morph  string                `json:"morph"`
	Shapes map[string][9]float64 `json:"shapes"` // a curve (8) and its width

	// A limb is a single piece that bends: it follows a curve through three bones (shoulder, elbow and wrist).
	// Every row of the skin is a place along it (0 shoulder, .5 elbow, 1 wrist) and where its two edges are.
	Limb []string     `json:"limb"`
	Skin [][3]float64 `json:"skin"`

	slot, variant string
	color         [3]byte
	lines         [][]point
	curve         [9]float64
}

type avatarPose struct {
	name          string
	slot          map[string]string
	bones         map[string]*bonePose
	energy, speed float64
	smile         float64 // how much the corners of the mouth rise while talking
}

type avatarBone struct {
	In string `json:"in"`
	At point  `json:"at"`

	scale, shift point // of a custom character
}

type avatarRig struct {
	Size   [2]int                `json:"size"`
	Camera [3]float64            `json:"camera"`
	Bones  map[string]avatarBone `json:"bones"`
	Parts  []*avatarPart         `json:"parts"`
	Motion map[string]struct {
		Frequency float64 `json:"f"`
		Damping   float64 `json:"z"`
		Delay     float64 `json:"d"`
	} `json:"motion"`
	Drag   [][]any                               `json:"drag"`  // bone, channel, bone it lags behind, channel, amount
	Loops  [][]any                               `json:"loops"` // bone, channel, amount, speed, phase, only in this pose
	Poses  map[string]map[string]json.RawMessage `json:"poses"`
	Bodies map[string]map[string]json.RawMessage `json:"bodies"`
	Auto   map[string][]string                   `json:"auto"` // body poses that go with each face

	Lips struct {
		In     string             `json:"in"`
		At     point              `json:"at"`   // middle of the closed lips
		Tilt   float64            `json:"tilt"` // how much lower the right end is
		Lip    string             `json:"lip"`
		Inside string             `json:"inside"`
		Tongue string             `json:"tongue"`
		Teeth  string             `json:"teeth"`
		Shapes map[string]lipPose `json:"shapes"` // one for each sound in lipSounds
	} `json:"lips"`

	speed, energy float64 // of a custom character

	order []string // parents first
	drag  []avatarDrag
	loops []avatarLoop
}

type avatarDrag struct {
	bone, of      string
	channel, from int
	amount        float64
}

type avatarLoop struct {
	bone, pose           string
	channel              int
	amount, speed, phase float64
	gain                 float64
}

// avatarTrack is a pose change in progress. Face and body have one each, so they do not move in lockstep.
type avatarTrack struct {
	from, to      *avatarPose
	since, gather float64 // when it began, and how long it gathers strength
	launched      bool
}

type avatar struct {
	*avatarRig
	frame, background *image.RGBA
	brush             *brush
	pen, start        point

	t          float64
	face, body avatarTrack
	slot       map[string]string
	now        map[string]*bonePose
	speed      map[string]*[5]float64
	mouth      string
	lips       lipPose
	lipParts   [4]*avatarPart // lip, inside, tongue, teeth
	blink      float64
	usual      float64 // recent loudness, to notice the stressed syllables
	accent     float64
	shift      float64
	lean       map[string]float64

	bodyKey   string
	bodyIndex int
	bodyUntil float64

	solid *avatar3D // draws it in three dimensions; nil for the custom characters
}

var bodyBone, limbBone = regexp.MustCompile(`^(hip|body|arm|fore|hand)`), regexp.MustCompile(`^(arm|fore|hand)`)

// newAvatar builds the base character, dressed as the custom one unless it is nil.
func newAvatar(data []byte, custom *avatarCustom) (*avatar, error) {
	rig := &avatarRig{speed: 1, energy: 1}
	if err := json.Unmarshal(data, rig); err != nil {
		return nil, err
	}
	for name, bone := range rig.Bones {
		bone.scale = point{1, 1}
		rig.Bones[name] = bone
	}
	if custom != nil {
		if err := custom.apply(rig); err != nil {
			return nil, err
		}
	}
	for len(rig.order) < len(rig.Bones) {
		before := len(rig.order)
		for _, name := range slices.Sorted(maps.Keys(rig.Bones)) {
			parent := rig.Bones[name].In
			if !slices.Contains(rig.order, name) && (parent == "" || slices.Contains(rig.order, parent)) {
				rig.order = append(rig.order, name)
			}
		}
		if len(rig.order) == before {
			return nil, fmt.Errorf("avatar: a bone hangs from one that does not exist")
		}
	}
	for _, d := range rig.Drag {
		rig.drag = append(rig.drag, avatarDrag{bone: d[0].(string), channel: channels[d[1].(string)], of: d[2].(string), from: channels[d[3].(string)], amount: d[4].(float64)})
	}
	for _, l := range rig.Loops {
		loop := avatarLoop{bone: l[0].(string), channel: channels[l[1].(string)], amount: l[2].(float64), speed: l[3].(float64), phase: l[4].(float64), gain: 1}
		if len(l) > 5 {
			loop.pose, loop.gain = l[5].(string), 0
		}
		rig.loops = append(rig.loops, loop)
	}
	drawn := rig.Size[0]
	rig.Size[0] = screenWide
	rig.Camera[1] += float64(screenWide-drawn) / 2
	screen := image.Rect(0, 0, rig.Size[0], rig.Size[1])
	a := &avatar{avatarRig: rig, frame: image.NewRGBA(screen), background: image.NewRGBA(screen), brush: newBrush(rig.Size[0], rig.Size[1]),
		now: map[string]*bonePose{}, speed: map[string]*[5]float64{}, blink: 2, shift: 1, lean: map[string]float64{}}
	face, err := rig.pose(rig.Poses, "neutral", "rest")
	if err != nil {
		return nil, err
	}
	body, err := rig.pose(rig.Bodies, "escucha")
	if err != nil {
		return nil, err
	}
	a.face = avatarTrack{from: face, to: face, since: -9, launched: true}
	a.body = avatarTrack{from: body, to: body, since: -9, launched: true}
	a.slot = maps.Clone(face.slot)
	maps.Copy(a.slot, body.slot)
	a.mouth = a.slot["mouth"]
	for name := range rig.Bones {
		start := *a.trackOf(name).to.bones[name]
		a.now[name], a.speed[name] = &start, &[5]float64{}
	}
	for i, colour := range []string{rig.Lips.Lip, rig.Lips.Inside, rig.Lips.Tongue, rig.Lips.Teeth} {
		a.lipParts[i] = &avatarPart{In: rig.Lips.In, Fill: colour, Morph: "mouth"}
		if err := a.lipParts[i].prepare(); err != nil {
			return nil, err
		}
	}
	for _, sound := range lipSounds {
		if _, ok := rig.Lips.Shapes[sound]; !ok {
			return nil, fmt.Errorf("avatar: the lips have no shape for %q", sound)
		}
	}
	a.lips = rig.Lips.Shapes[lipSounds[0]]
	for _, p := range rig.Parts {
		if err := p.prepare(); err != nil {
			return nil, err
		}
		for _, name := range p.Limb {
			if _, ok := rig.Bones[name]; !ok {
				return nil, fmt.Errorf("avatar: a limb follows the unknown bone %q", name)
			}
		}
		if p.Morph != "" {
			p.curve = p.Shapes[a.slot[p.Morph]]
		}
		if p.In == "screen" {
			p.spread(float64(drawn), float64(screenWide))
			a.fill(a.background, p, matrix{1, 0, 0, 1, 0, 0})
		}
	}
	if custom == nil {
		a.solid = newAvatar3D(a, lookVal)
	} else if custom.look != nil {
		a.solid = newAvatar3D(a, custom.look)
	}
	return a, nil
}

// spread moves a piece of the room, drawn for a narrower picture: what goes from side to side is stretched, and the rest
// stays as it was, near its side or in the middle.
func (p *avatarPart) spread(from, to float64) {
	first, last := math.Inf(1), math.Inf(-1)
	for _, line := range p.lines {
		for _, at := range line {
			first, last = min(first, at[0]), max(last, at[0])
		}
	}
	stretch, move := 1.0, 0.0
	switch middle := (first + last) / 2; {
	case first <= 0 && last >= from:
		stretch = to / from
	case middle > from*2/3:
		move = to - from
	case middle > from/3:
		move = (to - from) / 2
	}
	for _, line := range p.lines {
		for i := range line {
			line[i][0] = line[i][0]*stretch + move
		}
	}
}

// pose reads one pose on top of the base ones.
func (r *avatarRig) pose(table map[string]map[string]json.RawMessage, name string, base ...string) (*avatarPose, error) {
	p := &avatarPose{name: name, slot: map[string]string{}, bones: map[string]*bonePose{}, energy: 1, speed: 1, smile: 1}
	for bone := range r.Bones {
		p.bones[bone] = &bonePose{v: [5]float64{size: 1, squash: 1}, stretch: 1}
	}
	for _, layer := range append(base, name) {
		if table[layer] == nil {
			return nil, fmt.Errorf("avatar: unknown pose %q", layer)
		}
		for key, raw := range table[layer] {
			var err error
			switch key {
			case "bones":
				var bones map[string]map[string]float64
				err = json.Unmarshal(raw, &bones)
				for bone, moves := range bones {
					if p.bones[bone] == nil {
						return nil, fmt.Errorf("avatar: pose %q moves the unknown bone %q", layer, bone)
					}
					for channel, value := range moves {
						if channel == "sy" {
							p.bones[bone].stretch = value
						} else {
							p.bones[bone].v[channels[channel]] = value
						}
					}
				}
			case "energy":
				err = json.Unmarshal(raw, &p.energy)
			case "speed":
				err = json.Unmarshal(raw, &p.speed)
			case "smile":
				err = json.Unmarshal(raw, &p.smile)
			default:
				var variant string
				err = json.Unmarshal(raw, &variant)
				p.slot[key] = variant
			}
			if err != nil {
				return nil, fmt.Errorf("avatar: pose %q: %w", layer, err)
			}
		}
	}
	p.speed *= r.speed
	p.energy *= r.energy
	return p, nil
}

func (a *avatar) trackOf(bone string) *avatarTrack {
	if bodyBone.MatchString(bone) {
		return &a.body
	}
	return &a.face
}

func (k *avatarTrack) start(to *avatarPose, t, gather float64) {
	k.from, k.to = k.to, to
	k.since, k.gather, k.launched = t, gather-.04*to.speed, false
}

// goal is where a bone heads now: first a little the other way, then, each at its moment, the new pose.
func (k *avatarTrack) goal(bone string, channel int, delay, t float64) float64 {
	from, to, age := k.from.bones[bone].v[channel], k.to.bones[bone].v[channel], t-k.since
	switch {
	case bone == "pupils": // the eyes lead
		return to
	case age < k.gather && channel != size:
		return from - max(-13, min(13, .14*(to-from)))
	case age < k.gather+delay/k.to.speed:
		return from
	}
	return to
}

const avatarStep = 1.0 / 120 // seconds

// pickBody chooses the body pose that goes with the face and the voice, and changes it now and then.
func (a *avatar) pickBody(face string, talking bool) string {
	key := face
	if talking && face == "neutral" {
		key = "talk"
	}
	if key != a.bodyKey {
		a.bodyKey = key
		if i := slices.Index(a.Auto[key], a.body.to.name); i >= 0 && a.t < a.bodyUntil {
			a.bodyIndex = i // it goes on as it was: starting to talk is no reason to move the arms
			return a.body.to.name
		}
		a.bodyIndex = 0
	} else if a.t < a.bodyUntil {
		return a.body.to.name
	} else {
		a.bodyIndex++
	}
	a.bodyUntil = a.t + 7 + rand.Float64()*4
	if key == "talk" {
		a.bodyUntil = a.t + 4 + rand.Float64()*2.5
	}
	options := a.Auto[key]
	return options[a.bodyIndex%len(options)]
}

// advance moves the character one step. An empty body leaves the choice to pickBody.
func (a *avatar) advance(face, body string, talking bool, voice mouthSound) error {
	level := voice.level
	a.t += avatarStep
	t, now, speed := a.t, a.now, a.speed
	if face != a.face.to.name {
		to, err := a.pose(a.Poses, face, "rest")
		if err != nil {
			return err
		}
		a.face.start(to, t, .17)
		a.blink = t + a.face.gather*.35 // the blink hides the change of face
	}
	if body == "" {
		body = a.pickBody(face, talking)
	}
	if body != a.body.to.name {
		to, err := a.pose(a.Bodies, body)
		if err != nil {
			return err
		}
		a.body.start(to, t, .22)
		for name, bone := range a.body.from.bones {
			if limbBone.MatchString(name) { // arms take the short way round, or they would spin
				turns := 360 * math.Round((to.bones[name].v[turn]-bone.v[turn])/360)
				bone.v[turn] += turns
				now[name].v[turn] += turns
			}
		}
	}

	age, bodyAge := t-a.face.since, t-a.body.since
	energy, bodyEnergy := a.face.to.energy, a.body.to.energy
	gathering, bodyGathering := age < a.face.gather, bodyAge < a.body.gather
	if !gathering && !a.face.launched {
		a.face.launched = true
		extra := a.slot["extra"]
		maps.Copy(a.slot, a.face.to.slot)
		if a.slot["extra"] == "" {
			a.slot["extra"] = extra // it leaves shrinking
		} else if a.slot["extra"] != extra {
			now["extra"].v[size] = 0
		}
		speed["head"][moveY] -= 750 * energy
		speed["head"][squash] += 2.2 * energy
		speed["eyes"][squash] += 3.2 * energy
		speed["mouth"][squash] -= 4 * energy
		speed["brows"][moveY] -= 500 * energy
	}
	if a.face.to.slot["extra"] == "" && now["extra"].v[size] < .06 {
		a.slot["extra"] = ""
	}
	if !bodyGathering && !a.body.launched {
		a.body.launched = true
		speed["body"][moveY] -= 360 * bodyEnergy
		speed["body"][squash] += .9 * bodyEnergy
	}
	for _, side := range []string{"R", "L"} { // the hand reshapes while it travels
		if bodyAge > a.body.gather+a.Motion["fore"+side].Delay+.07 {
			a.slot["hand"+side] = a.body.to.slot["hand"+side]
		}
	}

	a.usual += (level - a.usual) * avatarStep * 7
	if talking && level-a.usual > .33 && t > a.accent { // stressed syllables push head and hands
		a.accent = t + .4 + rand.Float64()*.5
		nod := 1.0
		if a.solid != nil {
			nod = .4 // there the head holds a direction for each phrase
		}
		speed["head"][moveY] += 330 * nod
		speed["head"][turn] += (rand.Float64() - .5) * 70 * nod
		speed["brows"][moveY] -= 160
		speed["body"][moveY] += 120
		for side, sign := range map[string]float64{"R": 1, "L": -1} {
			push := .25
			if a.body.to.slot["hand"+side] == "open" {
				push = 1
			}
			speed["fore"+side][turn] -= sign * 150 * push
			speed["arm"+side][turn] += sign * 35 * push
		}
	}
	if a.solid == nil && t > a.shift { // nobody stands still: the weight goes from one side to the other
		a.shift = t + 1.8 + rand.Float64()*2.6
		side := rand.Float64()*2 - 1
		a.lean["hip"], a.lean["body"], a.lean["head"] = side*1.1, -side*1.6, (rand.Float64()-.5)*4
	}
	if t > a.blink+.12 {
		a.blink = t + 1.6 + rand.Float64()*3
	}

	drag := map[string]*[5]float64{}
	for _, d := range a.drag {
		if drag[d.bone] == nil {
			drag[d.bone] = &[5]float64{}
		}
		drag[d.bone][d.channel] += max(-16, min(16, d.amount*speed[d.of][d.from]))
	}
	for _, bone := range a.order {
		motion, track := a.Motion[bone], a.trackOf(bone)
		w := 2 * math.Pi * motion.Frequency * track.to.speed
		for c := range now[bone].v {
			goal := track.goal(bone, c, motion.Delay, t)
			if bone == "head" && (c == turn || c == moveY) {
				goal += a.body.goal(bone, c, motion.Delay, t)
			}
			switch {
			case gathering && bone == "head" && c == squash:
				goal -= .095 * energy
			case gathering && bone == "head" && c == moveY:
				goal += 22 * energy
			case gathering && bone == "brows" && c == moveY:
				goal += 16 * energy
			case bodyGathering && bone == "body" && c == squash:
				goal -= .055 * bodyEnergy
			case bodyGathering && bone == "body" && c == moveY:
				goal += 20 * bodyEnergy
			}
			if c == turn {
				goal += a.lean[bone]
			}
			if d := drag[bone]; d != nil {
				goal += d[c]
			}
			speed[bone][c] += (w*w*(goal-now[bone].v[c]) - 2*motion.Damping*w*speed[bone][c]) * avatarStep
			now[bone].v[c] += speed[bone][c] * avatarStep
		}
	}

	if t >= a.blink || (gathering && age > a.face.gather*.35) {
		approach(&now["eyes"].stretch, .05, 55)
	} else {
		approach(&now["eyes"].stretch, 1, 28)
	}
	mouth, open, rate := a.slot["mouth"], a.face.to.bones["mouth"].stretch, 20.0
	if talking {
		mouth, open, rate = lipsTalking, 1, 38
	}
	a.moveLips(voice, talking)
	if mouth != a.mouth {
		if mouth != lipsTalking && !a.mouthLine(mouth) {
			now["mouth"].stretch = .2 // it opens from the line
		}
		if a.mouth == lipsTalking {
			for _, p := range a.Parts { // the line of the face starts from the closed lips
				if closed, ok := p.Shapes["closed"]; ok && p.Morph == "mouth" {
					p.curve = closed
				}
			}
		}
		a.mouth = mouth
	}
	approach(&now["mouth"].stretch, open, rate)
	for i := range a.loops {
		l, on := &a.loops[i], 0.0
		if l.pose == "" || (l.pose == face && age > a.face.gather+.25) || (l.pose == body && bodyAge > a.body.gather+.2) || (l.pose == "talk" && talking) {
			on = 1
		}
		l.gain += (on - l.gain) * avatarStep * 6
	}
	for _, p := range a.Parts {
		if goal, ok := p.Shapes[a.variant(p.Morph)]; ok {
			for i := range p.curve {
				approach(&p.curve[i], goal[i], 24)
			}
		}
	}
	if a.solid != nil {
		a.solid.advance(a, talking, level)
	}
	return nil
}

func approach(value *float64, goal, rate float64) {
	*value += (goal - *value) * (1 - math.Exp(-avatarStep*rate))
}

func (a *avatar) variant(slot string) string {
	if slot == "mouth" {
		return a.mouth
	}
	return a.slot[slot]
}

// mouthLine tells the mouths drawn with one line from the open ones.
func (a *avatar) mouthLine(variant string) bool {
	return slices.ContainsFunc(a.Parts, func(p *avatarPart) bool {
		_, ok := p.Shapes[variant]
		return ok && p.Morph == "mouth"
	})
}

// posed gives every bone where it is now, with its loops.
func (a *avatar) posed() map[string]bonePose {
	poses := make(map[string]bonePose, len(a.now))
	for name, pose := range a.now {
		poses[name] = *pose
	}
	for _, l := range a.loops {
		pose := poses[l.bone]
		pose.v[l.channel] += l.gain * l.amount * math.Sin(l.speed*a.t+l.phase)
		poses[l.bone] = pose
	}
	return poses
}

// place turns the poses into matrices. The still bone stays where it was drawn, so what hangs from it is relative to it.
func (a *avatar) place(poses map[string]bonePose, root matrix, still string) map[string]matrix {
	placed := map[string]matrix{"": root}
	for _, name := range a.order {
		if name == still {
			placed[name] = matrix{1, 0, 0, 1, 0, 0}
			continue
		}
		bone, pose := a.Bones[name], poses[name]
		parent := placed[bone.In]
		q, scale := max(.5, pose.v[squash]), max(0, pose.v[size])
		sin, cos := math.Sincos(pose.v[turn] * math.Pi / 180)
		w, h := scale/q*bone.scale[0], scale*q*pose.stretch*bone.scale[1]
		m := matrix{cos * w, sin * w, -sin * h, cos * h, 0, 0}
		pivot := m.apply(point{-bone.At[0], -bone.At[1]})
		at := parent.apply(point{pivot[0] + bone.At[0] + bone.shift[0] + pose.v[moveX], pivot[1] + bone.At[1] + bone.shift[1] + pose.v[moveY]})
		placed[name] = matrix{
			parent[0]*m[0] + parent[2]*m[1], parent[1]*m[0] + parent[3]*m[1],
			parent[0]*m[2] + parent[2]*m[3], parent[1]*m[2] + parent[3]*m[3], at[0], at[1],
		}
	}
	return placed
}

func (a *avatar) screen() *image.RGBA { return a.frame }

// draw leaves the current pose in a.frame.
func (a *avatar) draw() {
	if a.solid != nil {
		a.solid.draw(a)
		return
	}
	placed := a.place(a.posed(), matrix{a.Camera[0], 0, 0, a.Camera[0], a.Camera[1], a.Camera[2]}, "")
	copy(a.frame.Pix, a.background.Pix)
	for _, p := range a.Parts {
		if p.In != "screen" {
			a.drawPart(p, placed)
		}
	}
}

func (a *avatar) drawPart(p *avatarPart, placed map[string]matrix) {
	if p.slot != "" && a.variant(p.slot) != p.variant {
		return
	}
	if p.Morph == "mouth" && a.mouth == lipsTalking {
		a.drawLips(placed[a.Lips.In])
		return
	}
	if p.Morph != "" {
		if _, ok := p.Shapes[a.variant(p.Morph)]; !ok || p.curve[8] < 1 {
			return
		}
		c := p.curve
		line := bezier([]point{{c[0], c[1]}}, point{c[2], c[3]}, point{c[4], c[5]}, point{c[6], c[7]})
		p.lines = strokeShapes([][]point{line}, c[8])
	}
	if p.Limb != nil {
		var joints [3]point
		for i, name := range p.Limb {
			joints[i] = placed[name].apply(a.Bones[name].At)
		}
		m := placed[p.Limb[0]]
		p.lines = p.bend(joints, math.Sqrt(math.Abs(m[0]*m[3]-m[1]*m[2])))
		a.fill(a.frame, p, matrix{1, 0, 0, 1, 0, 0})
		return
	}
	a.fill(a.frame, p, placed[p.In])
}

// bend gives the skin of a limb as triangles, all turning the same way so that where it folds over itself there are no holes.
// Arm and forearm stay straight, like bones; only the elbow is round, and tighter the more it folds.
func (p *avatarPart) bend(joints [3]point, scale float64) (shapes [][]point) {
	shoulder, corner, wrist := joints[0], joints[1], joints[2]
	between := func(a, b point, t float64) point { return point{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t} }
	start := math.Atan2(corner[1]-shoulder[1], corner[0]-shoulder[0])
	angle := math.Remainder(math.Atan2(wrist[1]-corner[1], wrist[0]-corner[0])-start, 2*math.Pi)
	elbow := .02 + .1*max(0, min(1, (2.6-math.Abs(angle))/1.2)) // how much of the limb, to each side, is curved
	in, out := between(corner, shoulder, 2*elbow), between(corner, wrist, 2*elbow)
	first, last := p.Skin[0][0], p.Skin[len(p.Skin)-1][0]
	var places []float64
	for i, steps := 0, max(2, int(math.Ceil((last-first)/.05))); i <= steps; i++ {
		places = append(places, first+(last-first)*float64(i)/float64(steps))
	}
	for i := range 13 {
		if s := .5 + elbow*(float64(i)/6-1); s > first && s < last {
			places = append(places, s)
		}
	}
	for _, row := range p.Skin {
		places = append(places, row[0])
	}
	slices.Sort(places)
	var left, right point
	for i, s := range places {
		t := min(1, max(0, (s-.5+elbow)/(2*elbow)))
		at := between(between(in, corner, t), between(corner, out, t), t)
		if t == 0 {
			at = between(shoulder, corner, 2*s)
		} else if t == 1 {
			at = between(corner, wrist, 2*s-1)
		}
		row := 1
		for row < len(p.Skin)-1 && s > p.Skin[row][0] {
			row++
		}
		a, b := p.Skin[row-1], p.Skin[row]
		k := min(1, max(0, (s-a[0])/max(1e-9, b[0]-a[0])))
		k *= k * (3 - 2*k)
		l, r := a[1]+(b[1]-a[1])*k, a[2]+(b[2]-a[2])*k
		if s < .5 && math.Abs(angle) > 1 { // the forearm is in front: the upper arm ends where they meet
			room := (1-2*s)*math.Hypot(corner[0]-shoulder[0], corner[1]-shoulder[1])/scale*math.Tan((math.Pi-math.Abs(angle))/2) + 265*elbow
			if angle > 0 {
				l = max(l, -room)
				r = max(r, l)
			} else {
				r = min(r, room)
				l = min(l, r)
			}
		}
		sin, cos := math.Sincos(start + angle*t)
		nx, ny := sin*scale, -cos*scale
		nextLeft, nextRight := point{at[0] + nx*l, at[1] + ny*l}, point{at[0] + nx*r, at[1] + ny*r}
		if i > 0 {
			for _, t := range [][]point{{left, right, nextRight}, {left, nextRight, nextLeft}} {
				if (t[1][0]-t[0][0])*(t[2][1]-t[0][1]) < (t[1][1]-t[0][1])*(t[2][0]-t[0][0]) {
					t[1], t[2] = t[2], t[1]
				}
				shapes = append(shapes, t)
			}
		}
		left, right = nextLeft, nextRight
	}
	return shapes
}

func (a *avatar) fill(dst *image.RGBA, p *avatarPart, m matrix) {
	face := a.solid != nil && a.solid.face
	for _, line := range p.lines {
		for i, q := range line {
			q = m.apply(q)
			if face {
				q = a.solid.lift(q)
			}
			if i > 0 {
				a.brush.line(a.pen[0], a.pen[1], q[0], q[1])
			} else {
				a.start = q
			}
			a.pen = q
		}
		a.brush.line(a.pen[0], a.pen[1], a.start[0], a.start[1])
	}
	a.brush.paint(dst, p.color)
}

// prepare turns the description into straight lines, once.
func (p *avatarPart) prepare() error {
	rgb, err := strconv.ParseUint(strings.TrimPrefix(p.Fill+p.Stroke, "#"), 16, 32)
	if err != nil {
		return fmt.Errorf("avatar: a part of %q needs one colour, fill or stroke", p.In)
	}
	p.color = [3]byte{byte(rgb >> 16), byte(rgb >> 8), byte(rgb)}
	p.slot, p.variant, _ = strings.Cut(p.If, ":")
	switch {
	case p.Morph != "":
		return nil
	case p.Limb != nil:
		if len(p.Limb) != 3 || len(p.Skin) < 2 || len(p.Skin) > 40 {
			return fmt.Errorf("avatar: a limb of %q needs three bones and between 2 and 40 rows of skin", p.In)
		}
		for i, row := range p.Skin {
			if row[0] < -.5 || row[0] > 1.5 || (i > 0 && row[0] < p.Skin[i-1][0]) {
				return fmt.Errorf("avatar: the skin of a limb of %q is out of order", p.In)
			}
		}
		return nil
	case len(p.Oval) == 4:
		line := make([]point, 28+int(max(p.Oval[2], p.Oval[3])/5))
		for i := range line {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(len(line)))
			line[i] = point{p.Oval[0] + p.Oval[2]*cos, p.Oval[1] + p.Oval[3]*sin}
		}
		p.lines = [][]point{line}
	default:
		if p.lines, err = pathLines(p.Path); err != nil {
			return err
		}
	}
	if p.Stroke != "" {
		p.lines = strokeShapes(p.lines, p.Width)
	}
	return nil
}

// pathLines reads the part of SVG paths the characters use: M, L, C, Q and Z, absolute.
func pathLines(path string) ([][]point, error) {
	fields := strings.Fields(strings.NewReplacer("M", " M ", "L", " L ", "C", " C ", "Q", " Q ", "Z", " Z ").Replace(path))
	needs := map[string]int{"M": 1, "L": 1, "Q": 2, "C": 3, "Z": 0}
	var lines [][]point
	for i := 0; i < len(fields); {
		command := fields[i]
		i++
		count, ok := needs[command]
		if !ok || i+2*count > len(fields) || (command != "M" && lines == nil) {
			return nil, fmt.Errorf("avatar: cannot read the path %q", path)
		}
		points := make([]point, count)
		for k := range points {
			x, errX := strconv.ParseFloat(fields[i], 64)
			y, errY := strconv.ParseFloat(fields[i+1], 64)
			if errX != nil || errY != nil {
				return nil, fmt.Errorf("avatar: cannot read the path %q", path)
			}
			points[k] = point{x, y}
			i += 2
		}
		if command == "M" {
			lines = append(lines, points)
			continue
		}
		line := &lines[len(lines)-1]
		last := (*line)[len(*line)-1]
		switch command {
		case "L":
			*line = append(*line, points[0])
		case "Q":
			b, d := points[0], points[1]
			*line = bezier(*line, point{last[0] + (b[0]-last[0])*2/3, last[1] + (b[1]-last[1])*2/3}, point{d[0] + (b[0]-d[0])*2/3, d[1] + (b[1]-d[1])*2/3}, d)
		case "C":
			*line = bezier(*line, points[0], points[1], points[2])
		}
	}
	return lines, nil
}

// bezier extends a line with a curve from its last point.
func bezier(line []point, b, c, d point) []point {
	const steps = 10
	a := line[len(line)-1]
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		u := 1 - t
		var p point
		for k := range p {
			p[k] = u*u*u*a[k] + 3*u*u*t*b[k] + 3*u*t*t*c[k] + t*t*t*d[k]
		}
		line = append(line, p)
	}
	return line
}

// strokeShapes turns every segment of a line into a filled shape with round ends.
func strokeShapes(lines [][]point, width float64) (shapes [][]point) {
	for _, line := range lines {
		for i := 1; i < len(line); i++ {
			a, b := line[i-1], line[i]
			angle := math.Atan2(b[1]-a[1], b[0]-a[0])
			shape := make([]point, 0, 18)
			for _, end := range []struct {
				at    point
				start float64
			}{{b, angle - math.Pi/2}, {a, angle + math.Pi/2}} {
				for k := range 9 {
					sin, cos := math.Sincos(end.start + math.Pi*float64(k)/8)
					shape = append(shape, point{end.at[0] + width/2*cos, end.at[1] + width/2*sin})
				}
			}
			shapes = append(shapes, shape)
		}
	}
	return shapes
}

// yuv420 converts the frame to what video encoders take (BT.601). Sides must be even.
func yuv420(img *image.RGBA, out []byte) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	u, v := w*h, w*h*5/4
	for y := range h {
		row, luma := img.Pix[y*img.Stride:][:4*w], out[y*w:][:w]
		for x := range luma {
			p := row[4*x:][:3]
			luma[x] = byte((66*int(p[0]) + 129*int(p[1]) + 25*int(p[2]) + 4224) >> 8)
		}
		if y%2 != 0 {
			continue
		}
		for x := 0; x < w; x += 2 {
			p := row[4*x:][:3]
			r, g, b := int(p[0]), int(p[1]), int(p[2])
			out[u] = byte((-38*r - 74*g + 112*b + 32896) >> 8)
			out[v] = byte((112*r - 94*g - 18*b + 32896) >> 8)
			u++
			v++
		}
	}
}
