package main

import (
	"image"
	"image/draw"
	"math"
)

// design is the sheet of Vera to judge her proportions: all of her with the arms open, seen without perspective, first
// alone and then with her bones; and below, her hand from both sides, closed, and its bones.
func veraDesign() (*image.RGBA, error) {
	const wide, high, below = 1240, 1300, 560
	out := image.NewRGBA(image.Rect(0, 0, 2*wide, high+below))
	put := func(from *image.RGBA, x, y int) {
		draw.Draw(out, from.Bounds().Add(image.Pt(x, y)), from, image.Point{}, draw.Src)
	}
	for i := range 2 {
		v, err := veraStanding(wide, high, vec{0, 2.98}, 235)
		if err != nil {
			return nil, err
		}
		v.stand()
		if i == 1 {
			v.fade()
			v.bones()
		}
		put(v.frame, i*wide, 0)
	}
	for i, h := range []struct {
		palm   vec
		folded float64
		bones  bool
	}{{palm: vec{0, 0, 1}}, {palm: vec{0, 0, -1}}, {palm: vec{0, 0, 1}, folded: 1}, {palm: vec{0, 0, 1}, bones: true}} {
		v, err := veraStanding(2*wide/4, below, vec{2.17, 4.42}, 620)
		if err != nil {
			return nil, err
		}
		v.heldHand.palm = h.palm
		v.held[actIndex].now, v.held[actRest].now = h.folded, h.folded
		v.arm(v.flat, veraArm, v.body, v.reach(), 0, true)
		if h.bones {
			v.fade()
			v.handBones(1)
		}
		put(v.frame, i*2*wide/4, high)
	}
	return out, nil
}

// veraStanding has the arms open and looks to the front, as seen from far away.
func veraStanding(wide, high int, middle vec, zoom float64) (*vera, error) {
	v, err := newVera()
	if err != nil {
		return nil, err
	}
	v.flat = newFlatOf(wide, high)
	v.held = [actSprings]spring{}
	v.heldTurn, v.heldRed = 0, 0
	wrist := actShoulder[1].add(vec{2})
	for i := range 3 {
		v.held[actWrist+i].now = wrist[i]
	}
	v.held[actWrist+4].now = -1
	v.held[actSpread].now = .55
	v.heldHand = actHand{along: vec{1}, palm: vec{0, 0, 1}}
	v.flat.begin(func(p vec) (x, y, far float64) { return p[0] - middle[0], p[1] - middle[1], 1 }, zoom, veraWall, actView{})
	return v, nil
}

func mirrored(p vec) vec { return vec{-p[0], p[1], p[2]} }

func (v *vera) stand() {
	far := veraFar
	far.hand = veraPalm
	v.legs()
	v.dress(func(body func(vec) vec) {
		v.arm(v.flat, far, func(p vec) vec { return mirrored(body(p)) }, v.reach(), 0, true)
	})
	v.arm(v.flat, veraArm, v.body, v.reach(), 0, true)
}

var (
	veraHip   = vec{.285, 2.62, 0}
	veraKnee  = vec{.300, 1.52, .02}
	veraAnkle = vec{.300, .50, 0}
	veraToe   = vec{.40, .36, .2}
)

func (v *vera) legs() {
	for side := -1.0; side <= 1; side += 2 {
		c := rgb(0x2b1c36)
		if side > 0 {
			c = rgb(0x3b2946)
		}
		at := func(p vec) vec { return vec{side * p[0], p[1], p[2]} }
		var line []vec
		var thick []float64
		for i := range 41 {
			t := float64(i) / 40
			p, wide := veraHip.to(veraKnee, 2*t), .275-.130*smooth(2*t)
			if t > .5 { // the calf
				k := 2*t - 1
				p, wide = veraKnee.to(veraAnkle, k), .145-.075*smooth(k)+.034*math.Pow(math.Sin(math.Pi*math.Pow(k, .75)), 2)
			}
			line, thick = append(line, at(p)), append(thick, wide)
		}
		v.limb(line, thick, c, c)
		v.onto = at
		v.curve(veraSkirt.bytes(), vec{.205, .52}, vec{.205, .52}, vec{.27, .485}, vec{.395, .52}, vec{.395, .52}, vec{.455, .42}, vec{.56, .345}, vec{.55, .30}, vec{.55, .30}, vec{.21, .30}, vec{.21, .30}, vec{.195, .40})
	}
}

// fade leaves the drawing pale, for what goes over it.
func (v *vera) fade() {
	for i, p := range v.frame.Pix {
		v.frame.Pix[i] = byte(255 - (255-int(p))*2/5)
	}
}

func (v *vera) bone(at func(vec) vec, wide float64, places ...vec) {
	v.onto = at
	for i := 1; i < len(places); i++ {
		v.line(wide, 0, ink(0x1f6fd6), places[i-1], places[i])
	}
	for _, p := range places {
		v.ball(at(p), 1.5*wide, rgb(0xe8452c))
	}
}

func (v *vera) bones() {
	same := func(p vec) vec { return p }
	v.bone(same, .022, vec{0, 5.55}, vec{0, 5.0}, actNeck, vec{0, 4.4}, actWaist, vec{0, 2.75})
	for side := -1.0; side <= 1; side += 2 {
		at := func(p vec) vec { return vec{side * p[0], p[1], p[2]} }
		_, elbow, wrist := v.joints(&v.held)
		v.bone(at, .022, vec{0, 4.4}, actShoulder[1], elbow, wrist)
		v.bone(at, .022, vec{0, 2.75}, veraHip, veraKnee, veraAnkle, veraToe)
		v.handBones(side)
	}
}

func (v *vera) handBones(side float64) {
	at := func(p vec) vec { return vec{side * p[0], p[1], p[2]} }
	h, fingers := v.freeHand()
	for i, f := range fingers {
		from := h.wrist
		if i < 4 {
			from = h.at(.18, .55*v.build.knuckles[i][1], 0)
			v.bone(at, .007, h.wrist, from)
		}
		v.bone(at, .007, append([]vec{from}, f.line[:]...)...)
	}
}
