package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"image"
	"image/draw"
	"image/png"
	"math"
	"slices"
)

// Noa is drawn as a game of the first PlayStation: few triangles whose corners fall on whole pixels, one small painted
// texture without smoothing, and 15-bit colours with dither. It is drawn at a quarter of the size, so it costs little.
// noa/build.py makes these files, in the units of actor.go.

//go:embed noa/model.json
var noaModel []byte

//go:embed noa/texture.png
var noaTexture []byte

//go:embed noa/eyes.png
var noaEyes []byte

//go:embed noa/mouths.png
var noaMouths []byte

const (
	noaHigh  = screenHigh / 2 // each of its pixels is four of the picture
	noaZoom  = noaHigh        // pixels of one unit seen from one unit away
	roomEdge = 40             // what is painted of the room out of the picture, at each side
	roomFar  = 7.0            // the wall is behind, so it moves less than her
)

type noaMesh struct {
	Points    []vec        `json:"points"`
	UV        [][2]float32 `json:"uv"`
	Light     []float32    `json:"light"`
	Bones     [][4]float64 `json:"bones"` // how much each point follows the head, the hair, the arm of the phone and the other one
	Triangles [][3]int     `json:"triangles"`
	EyesAt    [4]int       `json:"eyesAt"` // left, top, width and height in the texture
	MouthAt   [4]int       `json:"mouthAt"`
	Faces     []string     `json:"faces"`
	Sounds    []string     `json:"sounds"`
	Sleeve    [4]float32   `json:"sleeve"`
	Hand      [4]float32   `json:"hand"`
	Sun       vec          `json:"sun"`
}

type noa struct {
	actor
	noaMesh
	wide                  int // of small
	texture, small, frame *image.RGBA
	eyes, mouths          *image.RGBA
	room                  []int32     // three numbers for each pixel
	plain                 *image.RGBA // the room without its lights
	falls                 [][]float32 // how much of each light gets to each pixel
	roomBrush             *brush
	deep                  []float32
	light                 []float32
	uv                    [][2]float32
	seen                  [][3]float32 // where each point falls, and how far
	triangles             [][3]int
	still                 int // points of the mesh; the ones behind are the free arm, built again for each pose

	drawnFace  [2]int
	drawnMouth [2]int
}

func newNoa() (*noa, error) {
	noaWide := screenWide / 2
	n := &noa{wide: noaWide, actor: newActor(actPoses, actLens{at: vec{.06, 4.78, 3.3}, zoom: 2 * noaZoom, desk: [3]float64{4.62, 3, 5.12}}), frame: image.NewRGBA(image.Rect(0, 0, 2*noaWide, 2*noaHigh)), small: image.NewRGBA(image.Rect(0, 0, noaWide, noaHigh))}
	if err := json.Unmarshal(noaModel, &n.noaMesh); err != nil {
		return nil, err
	}
	for _, f := range []struct {
		to   **image.RGBA
		data []byte
	}{{&n.texture, noaTexture}, {&n.eyes, noaEyes}, {&n.mouths, noaMouths}} {
		picture, err := png.Decode(bytes.NewReader(f.data))
		if err != nil {
			return nil, err
		}
		*f.to = image.NewRGBA(picture.Bounds())
		draw.Draw(*f.to, picture.Bounds(), picture, image.Point{}, draw.Src)
	}
	n.still, n.triangles, n.uv, n.light = len(n.Points), n.Triangles, n.UV, slices.Clone(n.Light)
	n.deep = make([]float32, noaWide*noaHigh)
	n.drawnFace, n.drawnMouth = [2]int{-1}, [2]int{-1}
	n.paintRoom()
	return n, nil
}

func (n *noa) screen() *image.RGBA { return n.frame }

var dither = [16]int32{-4, 0, -3, 1, 2, -2, 3, -1, -3, 1, -4, 0, 3, -1, 2, -2}

func (n *noa) draw() {
	view := n.view(n.t)
	n.wear()
	n.paintRoom()
	n.drawRoom(view)
	for i := range n.deep {
		n.deep[i] = 1e9
	}
	at := func(i int) float64 { return n.held[i].now }
	n.seen, n.uv, n.light, n.triangles = n.seen[:0], n.uv[:n.still], n.light[:n.still], n.triangles[:len(n.Triangles)]
	project := n.project(view)
	see := func(p vec) {
		x, y, far := project(n.onBody(p, n.held[actShoulders].now))
		n.seen = append(n.seen, [3]float32{float32(math.Round(float64(n.wide)/2 + x*noaZoom)), float32(math.Round(noaHigh/2 - y*noaZoom)), float32(far)})
	}
	// The arm of the phone goes where the camera is.
	for i, p := range n.Points {
		switch b := n.Bones[i]; {
		case b[0] > 0:
			p = spun(p, actNeck, at(actPitch), at(actYaw), at(actRoll))
		case b[1] > 0:
			hair := actLoose
			if p[1] > 5.2 {
				hair = actPitch
			}
			p = p.to(spun(p, actNeck, at(hair), at(hair+1), at(hair+2)), b[1])
		case b[2] > 0:
			if n.other != nil {
				p = vec{0, 0, 100} // behind the camera: that arm is built as the free one
			} else {
				p = spun(p, actShoulder[0], -view.at[1]/1.9, view.at[0]/1.9, 0)
			}
		}
		see(p)
	}
	n.arm(&n.actor, see)
	if n.other != nil {
		n.arm(n.other, func(p vec) { see(mirrored(p)) })
	}
	for _, t := range n.triangles {
		n.triangle(t[0], t[1], t[2])
	}
	for y := range noaHigh { // each pixel is four
		row := n.frame.Pix[2*y*n.frame.Stride:][:n.frame.Stride]
		for x, from := 0, n.small.Pix[y*n.small.Stride:]; x < n.wide; x++ {
			copy(row[8*x:8*x+4], from[4*x:4*x+4])
			copy(row[8*x+4:8*x+8], from[4*x:4*x+4])
		}
		copy(n.frame.Pix[(2*y+1)*n.frame.Stride:], row)
	}
}

// wear puts the eyes and the lips of this moment on the texture.
func (n *noa) wear() {
	put := func(from *image.RGBA, col, row int, at [4]int) {
		draw.Draw(n.texture, image.Rect(at[0], at[1], at[0]+at[2], at[1]+at[3]), from, image.Pt(col*at[2], row*at[3]), draw.Src)
	}
	face := slices.Index(n.Faces, n.face)
	if eyes := [2]int{n.shut, face}; eyes != n.drawnFace {
		put(n.eyes, eyes[0], eyes[1], n.EyesAt)
		n.drawnFace = eyes
	}
	mouth := [2]int{face, 0}
	if n.mouth != "" {
		mouth = [2]int{slices.Index(n.Sounds, n.mouth), 1 + actMoods[n.face].mouths}
	}
	if mouth != n.drawnMouth {
		put(n.mouths, mouth[0], mouth[1], n.MouthAt)
		n.drawnMouth = mouth
	}
}

// arm builds a free one: shoulder, sleeve, palm and fingers.
func (n *noa) arm(a *actor, see func(vec)) {
	from, elbow, wrist := a.joints(&a.held)
	skin := func(u, v float32) [2]float32 { return [2]float32{n.Hand[0] + u, n.Hand[1] + v} }
	hang := func(p vec, much float64) vec { p[1] -= much; return p }
	n.tube([]vec{from.to(elbow, -.14), from.to(elbow, .10), from.to(elbow, .4)}, []float64{.115, .128, .115}, 1, 6, see, .80, 1.1,
		func(u, v float32) [2]float32 { return skin(1+30*u, 5+2*v) })
	above, below := elbow.to(from, .22), elbow.to(wrist, .22)
	n.tube([]vec{hang(from.to(elbow, .20), .01), hang(from.to(elbow, .42), .02), hang(above, .02), hang(above.to(below, .5).to(elbow, .45), .02), hang(below, .03), hang(elbow.to(wrist, .62), .03), elbow.to(wrist, .86), elbow.to(wrist, .97), elbow.to(wrist, .99)},
		[]float64{.195, .22, .215, .22, .215, .205, .18, .125, .06}, 1, 7, see, .66, 1.14, func(u, v float32) [2]float32 {
			return [2]float32{n.Sleeve[0] + .5 + u*(n.Sleeve[2]-1), n.Sleeve[1] + .5 + v*(n.Sleeve[3]-1)}
		})

	h, fingers := a.freeHand()
	fore := wrist.sub(elbow).unit(vec{0, -1, 0})
	n.flat([]vec{wrist.sub(fore.times(.10)), h.at(-.04, 0, 0), h.at(.16, .02, 0), h.at(.45, 0, 0), h.at(.76, 0, 0), h.at(.94, .05, 0), h.at(1.02, .06, 0)},
		[]float64{.072, .074, .34 * h.long, .43 * h.long, .43 * h.long, .33 * h.long, .1 * h.long}, .40, h.side, 8, see, .84, 1.1,
		func(u, v float32) [2]float32 { return skin(1+30*u, 5+3*v) })
	for i, f := range fingers {
		from, to, thick := f.line[2], f.line[3], f.thick[3]
		way := to.sub(from).unit(h.along)
		line := append(f.line[:], to.add(way.times(.7*thick))) // the tip is closed
		n.flat(line, append(f.thick[:], 0), 1, h.side, 6, see, .84, 1.12, func(u, v float32) [2]float32 {
			return skin(float32(6+4*(i%4))+u, 10+9.5*v)
		})
		if f.folded > .6 {
			continue // the nail is against the palm
		}
		// The nail lies on the back, with skin around it and beyond.
		back, first := h.back(way), len(n.seen)
		side := back.cross(way)
		for _, c := range [4]vec{{0, -.52, 1}, {0, .52, 1}, {.60, -.50, .90}, {.60, .50, .90}} {
			see(from.to(to, .35+c[0]).add(side.times(c[1] * thick)).add(back.times(c[2] * thick)))
			n.light, n.uv = append(n.light, 1.9), append(n.uv, skin(14, 22))
		}
		n.triangles = append(n.triangles, [3]int{first, first + 1, first + 2}, [3]int{first + 1, first + 3, first + 2})
	}
}

func (n *noa) tube(line []vec, radius []float64, thin float64, sides int, see func(vec), low, high float64, uv func(u, v float32) [2]float32) {
	n.flat(line, radius, thin, vec{1, 0, .3}, sides, see, low, high, uv)
}

// flat is a tube with one radius along "wide" and a part of it on the other side. The light is the one of build.py.
func (n *noa) flat(line []vec, radius []float64, thin float64, wide vec, sides int, see func(vec), low, high float64, uv func(u, v float32) [2]float32) {
	first := len(n.seen)
	for i, p := range line {
		way := line[min(i+1, len(line)-1)].sub(line[max(0, i-1)]).unit(vec{0, 1, 0})
		wide = wide.sub(way.times(wide.dot(way))).unit(vec{0, 0, 1}) // carried along the line, it never spins
		other := way.cross(wide)
		for k := range sides + 1 {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / float64(sides))
			out := wide.times(-cos).add(other.times(sin * thin))
			see(p.add(out.times(radius[i])))
			n.light = append(n.light, float32(low+(high-low)*(.5+.5*out.dot(n.Sun))))
			n.uv = append(n.uv, uv(float32(k)/float32(sides), float32(i)/float32(len(line)-1)))
			if i > 0 && k < sides {
				at := first + (i-1)*(sides+1) + k
				n.triangles = append(n.triangles, [3]int{at, at + 1, at + sides + 1}, [3]int{at + 1, at + sides + 2, at + sides + 1})
			}
		}
	}
}

// triangle paints one, with its texture laid flat as that console did.
func (n *noa) triangle(i, j, k int) {
	a, b, c := n.seen[i], n.seen[j], n.seen[k]
	area := (b[0]-a[0])*(c[1]-a[1]) - (c[0]-a[0])*(b[1]-a[1])
	if area == 0 || a[2] < .4 || b[2] < .4 || c[2] < .4 {
		return
	}
	left, right := max(0, int(min(a[0], b[0], c[0]))), min(n.wide-1, int(max(a[0], b[0], c[0])))
	top, bottom := max(0, int(min(a[1], b[1], c[1]))), min(noaHigh-1, int(max(a[1], b[1], c[1])))
	// How each number changes with one pixel to the right (x) and down (y), from the first corner.
	type slope struct{ at, x, y float32 }
	bx, by, cx, cy := (c[1]-a[1])/area, (a[0]-c[0])/area, (a[1]-b[1])/area, (b[0]-a[0])/area
	plane := func(a0, b0, c0 float32) slope {
		return slope{a0, (b0-a0)*bx + (c0-a0)*cx, (b0-a0)*by + (c0-a0)*cy}
	}
	far, light := plane(a[2], b[2], c[2]), plane(n.light[i], n.light[j], n.light[k])
	u, v := plane(n.uv[i][0], n.uv[j][0], n.uv[k][0]), plane(n.uv[i][1], n.uv[j][1], n.uv[k][1])
	const almost = -1e-4 // an edge belongs to both sides: no holes
	for y := top; y <= bottom; y++ {
		dx, dy := float32(left)-a[0], float32(y)-a[1]
		wb, wc := dx*bx+dy*by, dx*cx+dy*cy
		for x := left; x <= right; x, wb, wc, dx = x+1, wb+bx, wc+cx, dx+1 {
			if wb < almost || wc < almost || wb+wc > 1-almost {
				continue
			}
			to := y*n.wide + x
			deep := far.at + far.x*dx + far.y*dy
			if deep >= n.deep[to] {
				continue
			}
			tu, tv := int(u.at+u.x*dx+u.y*dy)&255, int(v.at+v.x*dx+v.y*dy)&255
			texel := n.texture.Pix[tv*n.texture.Stride+4*tu:][:4]
			if texel[3] == 0 {
				continue // the tips of the hair
			}
			n.deep[to] = deep
			l := int32(256 * (light.at + light.x*dx + light.y*dy))
			d, pixel := dither[y&3<<2|x&3], n.small.Pix[4*to:][:4]
			for c := range 3 {
				pixel[c] = byte(max(0, min(255, int32(texel[c])*l>>8+d)) & 248)
			}
		}
	}
}

// paintRoom paints the room with its lights, larger than the picture. How far each light gets never changes.
func (n *noa) paintRoom() {
	wide, high := n.wide+2*roomEdge, noaHigh+2*roomEdge
	if n.room == nil {
		n.place, n.plain, n.room = newRoom(roomNoa), image.NewRGBA(image.Rect(0, 0, wide, high)), make([]int32, 3*wide*high)
		n.roomBrush = newBrush(wide, high)
		for _, g := range n.place.glows {
			fall := make([]float32, wide*high)
			for i := range fall {
				x, y := 2*float64(i%wide-roomEdge)-g.at[0], 2*float64(i/wide-roomEdge)-g.at[1]
				fall[i] = float32(math.Exp(-(x*x + y*y) / (g.wide * g.wide)))
			}
			n.falls = append(n.falls, fall)
		}
	} else if !n.place.refresh() {
		return
	}
	n.place.draw(n.roomBrush, n.plain, matrix{.5, 0, 0, .5, roomEdge, roomEdge}, nil)
	var glows [3][3]float32
	for g, glow := range n.place.glows {
		for c := range 3 {
			glows[g][c] = float32(glow.c[c])
		}
	}
	dim := [3]float32{float32(n.place.dim[0]), float32(n.place.dim[1]), float32(n.place.dim[2])}
	a, b, d := n.falls[0], n.falls[1], n.falls[2]
	for i := range a {
		for c := range 3 {
			light := dim[c] + a[i]*glows[0][c] + b[i]*glows[1][c] + d[i]*glows[2][c]
			n.room[3*i+c] = int32(min(251, float32(n.plain.Pix[4*i+c])*light)) // the dither adds 3
		}
	}
}

func (n *noa) drawRoom(view actView) {
	wide, high := n.wide+2*roomEdge, noaHigh+2*roomEdge
	const one = 1 << 16
	sin, cos := math.Sincos(view.roll)
	right, down := int(cos*one), int(sin*one)
	x0 := ((view.at[0]/roomFar-view.yaw)*noaZoom + float64(wide)/2 - float64(n.wide)/2*cos + noaHigh/2*sin) * one
	y0 := ((view.pitch-view.at[1]/roomFar)*noaZoom + float64(high)/2 - float64(n.wide)/2*sin - noaHigh/2*cos) * one
	for y := range noaHigh {
		u, v := int(x0)-y*down, int(y0)+y*right
		row := n.small.Pix[y*n.small.Stride:][:4*n.wide]
		for x := range n.wide {
			from := n.room[3*(max(0, min(high-1, v>>16))*wide+max(0, min(wide-1, u>>16))):][:3]
			d := dither[y&3<<2|x&3] // here and not on the wall, or it would be dragged with it
			row[4*x], row[4*x+1], row[4*x+2], row[4*x+3] = byte(max(0, from[0]+d)&248), byte(max(0, from[1]+d)&248), byte(max(0, from[2]+d)&248), 255
			u, v = u+right, v+down
		}
	}
}
