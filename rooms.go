package main

import (
	"image"
	"math"
)

// The rooms behind the characters. They follow the same rules, so that she is what is looked at: the middle is an empty
// wall, what is at the sides has little contrast with it and is large and cut by the edges, as things are two metres
// behind a person, and the little accents have a colour that she wears.
//
// They are written in the measures of the picture of a webcam, lyingWide x screenHigh. In that of a phone almost all of
// it is her, so each thing says with phone where it has to go to be seen beside her.

type roomShape struct {
	colour [3]byte
	lines  [][]point
}

type roomGlow struct {
	at   point
	wide float64
	c    vec
}

type room struct {
	shapes []roomShape
	dx, dy float64 // of what comes now, with a phone
	low    float64 // how much lower everything is with a laptop, which looks up

	dim   vec // the light that is everywhere, and the ones that add to it: only for the style that has light
	glows []roomGlow

	furnish func(*room)
	mood    [feelings]float64 // what its owner feels, from 0 to 1 (feelings.go)
	loud    float64           // her voice, if the room hears it
	hears   bool
	t       float64 // only goes on while something moves
	stale   bool
	air     tint              // what everything is seen through
	pose    func(point) point // moves what comes now
}

func newRoom(furnish func(*room)) *room {
	r := &room{low: 84, furnish: furnish, stale: true}
	r.refresh()
	return r
}

// behind is where the room is seen by the camera that a hand moves: far, so it moves less than her.
func (v actView) behind(zoom float64) matrix {
	x, y := (v.yaw-v.at[0]/roomFar)*zoom, (v.at[1]/roomFar-v.pitch)*zoom
	sin, cos := math.Sincos(v.roll)
	a, b := float64(screenWide)/2, float64(screenHigh)/2
	x, y = x-a, y-b
	return matrix{cos, -sin, sin, cos, a + x*cos + y*sin, b - x*sin + y*cos}
}

// draw paints it all. A tint, if there is one, changes each colour.
func (r *room) draw(b *brush, frame *image.RGBA, at matrix, tint func([3]byte) [3]byte) {
	for _, s := range r.shapes {
		for _, line := range s.lines {
			last := at.apply(line[len(line)-1])
			for _, p := range line {
				p = at.apply(p)
				b.line(last[0], last[1], p[0], p[1])
				last = p
			}
		}
		if tint != nil {
			s.colour = tint(s.colour)
		}
		b.paint(frame, s.colour)
	}
}

// painted is the picture of a room that does not move.
func (r *room) painted() *image.RGBA {
	frame := image.NewRGBA(image.Rect(0, 0, screenWide, screenHigh))
	r.draw(newBrush(screenWide, screenHigh), frame, matrix{1, 0, 0, 1, 0, 0}, nil)
	return frame
}

// phone moves what comes next, but only in the picture of a phone.
func (r *room) phone(dx, dy float64) {
	if !lying() {
		r.dx, r.dy = dx, dy
	}
}

// seen is where a place of the room is in the picture. The camera of a laptop looks up from the table: everything is
// lower, and what is upright gets closer as it goes up.
func (r *room) seen(p point) point {
	if !lying() {
		return point{p[0] + r.dx, p[1] + r.dy}
	}
	y := p[1] + r.low
	return point{p[0] + (p[0]-lyingWide/2)*.08*y/screenHigh, y}
}

func (r *room) glow(x, y, wide float64, c vec) {
	r.glows = append(r.glows, roomGlow{r.seen(point{x, y}), wide, c})
}

func (r *room) through(colour uint32) (c [3]byte) {
	for i, v := range ink(colour) {
		c[i] = byte(float64(v) * r.air[i] / 255)
	}
	return c
}

func (r *room) add(colour uint32, lines [][]point) {
	const left = 100 // more than what a hand moves the picture
	first, last := math.Inf(1), math.Inf(-1)
	for _, line := range lines {
		for i := range line {
			if r.pose != nil {
				line[i] = r.pose(line[i])
			}
			line[i] = r.seen(line[i])
			first, last = min(first, line[i][0]), max(last, line[i][0])
		}
	}
	if last > -left && first < float64(screenWide)+left {
		r.shapes = append(r.shapes, roomShape{r.through(colour), lines})
	}
}

// cut goes on out of the picture with what the edge cuts, for when it moves.
func cut(lines [][]point) [][]point {
	for _, line := range lines {
		for i := range line {
			if line[i][1] <= 0 {
				line[i][1] -= 200
			} else if line[i][1] >= screenHigh {
				line[i][1] += 200
			}
		}
	}
	return lines
}

// path fills an SVG path, of those of pathLines.
func (r *room) path(colour uint32, d string) { r.add(colour, cut(mustPath(d))) }

func (r *room) line(colour uint32, wide float64, d string) {
	r.add(colour, strokeShapes(mustPath(d), wide))
}

func mustPath(d string) [][]point {
	lines, err := pathLines(d)
	if err != nil {
		panic(err) // they are all in this file
	}
	return lines
}

// wall is all of one colour, and floor what goes from side to side.
func (r *room) wall(colour uint32) { r.floor(colour, 0, screenHigh) }

// ceiling is over the wall, with its moulding: only what looks up sees it.
func (r *room) ceiling(colour, edge uint32) {
	if lying() {
		for i, c := range []uint32{edge, colour} {
			y := -14 - 11*float64(i)
			r.add(c, [][]point{{{0, -200}, {lyingWide, -200}, {lyingWide, y}, {0, y}}})
		}
	}
}

func (r *room) floor(colour uint32, y, high float64) {
	r.phone(-(lyingWide-standingWide)/2, 0)
	r.box(colour, 0, y, lyingWide, high, 0)
}

// box is a rectangle with round corners.
func (r *room) box(colour uint32, x, y, w, h, round float64) {
	line := []point{{x + w, y + h}, {x, y + h}, {x, y}, {x + w, y}}
	if round > 0 {
		line = line[:0]
		for i, corner := range [4]point{{x + w - round, y + h - round}, {x + round, y + h - round}, {x + round, y + round}, {x + w - round, y + round}} {
			for k := range 7 {
				sin, cos := math.Sincos(math.Pi / 2 * (float64(i) + float64(k)/6))
				line = append(line, point{corner[0] + round*cos, corner[1] + round*sin})
			}
		}
	}
	r.add(colour, cut([][]point{line}))
}

func ovalLine(x, y, across, down float64) []point {
	line := make([]point, 12+int(max(across, down)/2.5))
	for i := range line {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(len(line)))
		line[i] = point{x + across*cos, y + down*sin}
	}
	return line
}

func (r *room) oval(colour uint32, x, y, across, down float64) {
	r.add(colour, [][]point{ovalLine(x, y, across, down)})
}

// books stand from left to right on y. Each one has its width, its height and its colour.
func (r *room) books(x, y float64, books ...[3]float64) {
	for _, b := range books {
		r.box(uint32(b[2]), x, y-b[1], b[0]-2, b[1], 2)
		x += b[0]
	}
}

// leaf goes from one point to another, and is wide in the middle.
func (r *room) leaf(colour uint32, x0, y0, x1, y1, wide float64) {
	long := math.Hypot(x1-x0, y1-y0)
	dx, dy := -(y1-y0)/long*wide, (x1-x0)/long*wide
	line := bezier([]point{{x0, y0}}, point{x0 + .2*(x1-x0) + dx, y0 + .2*(y1-y0) + dy}, point{x0 + .7*(x1-x0) + dx, y0 + .7*(y1-y0) + dy}, point{x1, y1})
	line = bezier(line, point{x0 + .7*(x1-x0) - dx, y0 + .7*(y1-y0) - dy}, point{x0 + .2*(x1-x0) - dx, y0 + .2*(y1-y0) - dy}, point{x0, y0})
	r.add(colour, [][]point{line})
}

// roomVal is the living room of someone who makes things: her sofa, her guitar and a window with hills. What she feels is
// the weather that she has.
func roomVal(r *room) {
	f := r.mood
	r.breathe([feelings]uint32{sadness: 0xdbe2ea, anger: 0xe9cfc6, fear: 0xd3d6e2, love: 0xffe4dc, sleep: 0x858eb8, mischief: 0xffeccb})
	const wood, deep, soft, pale = 0xe2bf98, 0xd9b185, 0xebcda9, 0xf3dbb9
	r.wall(0xfae7cd)
	r.ceiling(0xfdf3e2, 0xf0d8b6)
	r.floor(0xefd0a8, 540, 100)
	r.floor(pale, 528, 12)
	// the window
	r.phone(-210, -24)
	r.box(soft, 34, 44, 262, 286, 10)
	air := r.air
	r.air = tint{255, 255, 255}
	valWeather(r)
	r.air = air
	r.box(soft, 159, 58, 12, 258, 0)
	r.box(wood, 22, 326, 286, 14, 4)
	// the sofa, with a cushion of the colour of her hat
	r.phone(-290, 0)
	r.box(deep, 30, 586, 16, 34, 4)
	r.box(deep, 330, 586, 16, 34, 4)
	r.box(soft, -40, 398, 392, 170, 34)
	r.box(wood, -40, 492, 386, 62, 18)
	r.box(deep, 140, 492, 4, 62, 0)
	r.box(wood, -40, 554, 400, 38, 8)
	r.box(soft, 316, 452, 66, 142, 28)
	r.path(0xa9c4ab, "M190 424 Q234 414 276 418 Q284 456 280 498 Q236 506 196 500 Q186 460 190 424 Z")
	r.line(0x98b69c, 4, "M208 432 L262 488 M262 430 L210 488")
	// a shelf with the plant
	r.phone(-548, -60)
	r.box(wood, 806, 232, 296, 13, 4)
	r.box(deep, 838, 245, 10, 20, 0)
	r.box(deep, 1060, 245, 10, 20, 0)
	r.path(soft, "M838 186 L894 186 L886 232 L846 232 Z")
	r.line(0xa9c4ab, 5, "M866 188 C866 160 868 140 874 122")
	low := 62*f[sadness] + 40*f[sleep] - 10*f[joy] - 14*f[wonder] + 3*f[fear]*r.wave(9, 0) // the leaves
	r.leaf(0xa9c4ab, 866, 176, 818, 118+low, 20)
	r.leaf(0xb7cfb4, 868, 160, 922, 98+low, 20)
	r.leaf(0xa9c4ab, 873, 128, 856-10*f[sadness], 74+.9*low, 16)
	r.books(934, 232, [3]float64{20, 72, deep}, [3]float64{26, 84, soft}, [3]float64{18, 66, 0x9fb0c8}, [3]float64{24, 78, wood})
	r.oval(0xefc88a, 1056, 210, 22, 22)
	r.oval(soft, 1056, 210, 10, 10)
	// her guitar, against the wall
	r.phone(-640, 0)
	r.rising(3, 966, 470, 210, 1.5*f[joy], func(i int, x, y, size float64) {
		r.note([]uint32{0xe3825f, 0x9fb0c8, 0xd9a24f}[i], x, y, size)
	})
	r.move(1000, 592, .05*f[joy]*r.wave(1.6, 0)+.02*f[anger]*r.wave(11, 0)-.10*f[sadness], 1, 0, -9*f[joy]*math.Abs(r.wave(1.6, 0))) // it dances alone
	r.path(deep, "M992 330 L1008 330 L1010 436 L990 436 Z")
	r.box(0xc79c6d, 986, 296, 28, 38, 5)
	r.path(0xe3a86b, "M1000 416 C1032 412 1046 432 1042 456 C1039 474 1044 484 1056 500 C1078 532 1062 592 1000 592 C938 592 922 532 944 500 C956 484 961 474 958 456 C954 432 968 412 1000 416 Z")
	r.oval(0xc1874c, 1000, 484, 20, 20)
	r.box(0xc1874c, 976, 540, 48, 9, 3)
	r.line(0xf6dcb4, 2, "M996 334 L996 542 M1004 334 L1004 542")
	r.rest()
}

// valWeather is what is seen through the window, inside its frame: from 48, 58 to 282, 316.
func valWeather(r *room) {
	f := r.mood
	sky := r.hue(0xfdf5e6, [feelings]uint32{joy: 0xc4e6f0, sadness: 0xb4c0ca, anger: 0x655673, fear: 0x9298ad, love: 0xf8b9ab, wonder: 0xcfeaf6, doubt: 0xeef0e6, sleep: 0x2c3763, mischief: 0xf9d694})
	r.box(sky, 48, 58, 234, 258, 4)
	for i := range 9 { // the stars
		x, y := 64+float64(i*71%200), 74+float64(i*47%110)
		r.oval(0xfdf3cf, x, y, f[sleep]*(2.4+.8*r.wave(.5, float64(i))), f[sleep]*(2.4+.8*r.wave(.5, float64(i))))
	}
	for i, c := range []uint32{0xf08a72, 0xf7c668, 0x8fc6a4, 0x86aede} { // the rainbow grows from the left
		if f[joy] > .02 {
			var arc []point
			for k := range 21 {
				sin, cos := math.Sincos(math.Pi * (1 + .98*min(1, f[joy])*float64(k)/20))
				arc = append(arc, point{165 + (104-9*float64(i))*cos, 262 + (134-9*float64(i))*sin})
			}
			r.stroke(c, 9, arc...)
		}
	}
	x, y := 222.0, 122+74*f[love]+88*f[mischief]+20*f[sadness]-10*f[joy]-30*f[sleep]
	size := 30 + 5*f[joy] + 8*f[love] + 7*f[wonder]*(1+.5*r.wave(1.5, 0))
	sun := r.hue(0xfbdfae, [feelings]uint32{joy: 0xffcf5e, sadness: 0xdcdccb, anger: 0xc79a86, fear: 0xc9c6b6, love: 0xf4795f, wonder: 0xffd873, sleep: 0xf6f0cf, mischief: 0xf6a94e})
	r.rays(sun, 5, x, y, size+7, size+7+13*max(f[joy], f[wonder]), .5*r.t, 10)
	r.oval(sun, x, y, size, size)
	if f[sleep] > .03 { // the moon is a sun with a piece less
		r.oval(sky, x+42-28*f[sleep], y-22+14*f[sleep], 25*f[sleep], 25*f[sleep])
	}
	if f[wonder] > .3 { // a shooting star
		p := r.lap(.75, 0)
		tail := min(1, 4*p*(1-p)) * f[wonder]
		r.stroke(0xffffff, 4*tail, point{62 + 130*p, 74 + 66*p}, point{62 + 130*p + 34*tail, 74 + 66*p + 17*tail})
		r.oval(0xffffff, 62+130*p+34*tail, 74+66*p+17*tail, 5*tail, 5*tail)
	}
	for i := range 3 {
		r.heart(0xfde7e0, 84+34*float64(i), 176-22*float64(i%2)+5*r.wave(.5, float64(i)), f[love]*(10+3*float64(i%2)+1.5*r.wave(1.2, float64(i))))
	}
	// the clouds
	much := max(f[sadness], f[anger], .8*f[doubt], .8*f[fear])
	cloud := r.hue(0xffffff, [feelings]uint32{sadness: 0x8c9bab, anger: 0x3f3650, fear: 0x737a92, doubt: 0xd8ddd8})
	if much > .03 {
		for i, c := range [3]point{{112, 108}, {206, 92}, {160, 134}} {
			cx := c[0] + 12*r.wave(.12, 2*float64(i))
			r.oval(cloud, cx, c[1], 38*much, 17*much)
			r.oval(cloud, cx-12, c[1]-11*much, 20*much, 16*much)
			r.oval(cloud, cx+12, c[1]-8*much, 17*much, 13*much)
		}
	}
	if wet := max(f[sadness], .8*f[anger]); wet > .05 {
		for i := range 16 {
			p := r.lap(1.3, float64(i)*.37)
			rx, ry := 62+float64(i*53%208), 118+176*p
			r.stroke(r.hue(0xe8f0f6, [feelings]uint32{sadness: 0xe3edf5, anger: 0xa79dc0}), 2.6*wet, point{rx, ry}, point{rx - 4, ry + 15*wet})
		}
	}
	if f[anger] > .5 && r.lap(.8, 0) < .22 {
		r.shape(0xffe27a, point{218, 104}, point{194, 168}, point{212, 166}, point{200, 226}, point{238, 152}, point{220, 154}, point{234, 104})
	}
	r.path(r.hue(0xe3e2c0, [feelings]uint32{joy: 0xd9e6ae, sadness: 0xa9b3a6, anger: 0x6d6472, fear: 0x9a9f9f, love: 0xe9a893, sleep: 0x3f4d74, mischief: 0xe6c480}), "M48 236 C96 196 140 200 184 232 C220 212 254 206 282 220 L282 316 L48 316 Z")
	r.path(r.hue(0xd3d8b0, [feelings]uint32{joy: 0xbcd792, sadness: 0x95a496, anger: 0x574f60, fear: 0x848c8c, love: 0xd98f80, sleep: 0x33406a, mischief: 0xd6b06c}), "M48 276 C110 236 190 252 282 282 L282 316 L48 316 Z")
}

// roomCora has few things, each one chosen, and a cactus: nobody has to water it. She keeps her calm, and it makes the scenes.
func roomCora(r *room) {
	f := r.mood
	r.breathe([feelings]uint32{sadness: 0xe2dace, anger: 0xffcdb4, fear: 0xd8cfc6, love: 0xffd8d2, sleep: 0x8f87ab, mischief: 0xf6dcae})
	const low, mid, deep, cream, wine = 0xf9c84d, 0xf0b63f, 0xdf9c31, 0xffe9ad, 0xb5553a
	r.wall(0xffd45c)
	r.ceiling(0xffe08a, 0xf5c040)
	r.floor(low, 566, 74)
	// a print, crooked on purpose
	r.phone(-200, -30)
	r.move(80, 60, .13*f[wonder]*(1+.3*r.wave(1.2, 0))+.09*f[mischief]+.02*f[anger]*r.wave(12, 0)-.06*f[sadness], 1, 0, 0) // and crooked still
	r.path(deep, "M70 66 L286 54 L302 328 L86 340 Z")
	r.path(cream, "M82 78 L275 67 L290 317 L97 328 Z")
	r.oval(mid, 222, 128, 30, 30)
	r.path(wine, "M94 226 C98 180 122 152 150 150 C182 150 208 176 212 219 Z")
	r.path(0xf08a4a, "M160 222 C164 190 186 172 208 171 C234 170 262 188 278 215 Z")
	r.path(deep, "M94 226 L283 215 L287 306 L99 316 Z")
	r.path(mid, "M95 250 C140 226 200 276 285 240 L287 306 L99 316 Z")
	r.rest()
	// her armchair
	r.phone(-290, 0)
	r.line(deep, 13, "M66 566 L48 634 M306 566 L324 634")
	r.path(mid, "M58 566 C36 470 48 402 110 396 L262 396 C324 402 336 470 314 566 Z")
	r.path(deep, "M96 520 C92 470 104 438 134 436 L238 436 C268 438 280 470 276 520 Z")
	r.box(0xe9ab38, 88, 506, 196, 60, 22)
	r.box(mid, 26, 470, 62, 104, 28)
	r.box(mid, 284, 470, 62, 104, 28)
	// the lamp
	r.phone(-650, -70)
	r.move(968, -10, .07*f[joy]*r.wave(.7, 0)+.05*f[anger]*r.wave(3.5, 0)+.11*f[wonder]*r.wave(.9, 0)+.015*f[fear]*r.wave(9, 0), 1, 0, 0)
	r.box(deep, 966, 0, 5, 118, 0)
	r.path(wine, "M968 104 C1030 104 1064 142 1070 190 L866 190 C872 142 906 104 968 104 Z")
	on := 1.0
	if f[fear] > .4 && r.lap(2.3, 0)*r.lap(3.7, 0) > .45 {
		on = .3 // it fails, of course
	}
	beam := blend(0xffd45c, r.hue(0xffdf82, [feelings]uint32{joy: 0xffeb9e, sadness: 0xfad873, anger: 0xffb469, love: 0xffc3a0, wonder: 0xfff0b0, sleep: 0xffd45c}), on)
	r.path(r.hue(cream, [feelings]uint32{sleep: 0xd9b25a, love: 0xffe0d0}), "M910 190 L1026 190 C1020 212 994 222 968 222 C942 222 916 212 910 190 Z")
	r.path(beam, "M890 226 L1046 226 L1126 404 L810 404 Z")
	r.rest()
	// the sideboard, with the records and the cactus
	r.phone(-540, 0)
	r.box(deep, 846, 560, 14, 80, 0)
	r.box(deep, 1088, 560, 14, 80, 0)
	r.box(mid, 806, 404, 372, 168, 10)
	r.box(deep, 806, 404, 372, 12, 6)
	r.box(0xe9ab38, 822, 430, 158, 126, 6)
	r.box(0xe9ab38, 992, 430, 158, 126, 6)
	r.oval(deep, 964, 492, 7, 7)
	r.oval(deep, 1008, 492, 7, 7)
	r.phone(-548, 0)
	coraCactus(r)
	r.phone(-540, 0)
	r.box(cream, 1000, 336, 68, 68, 2)
	r.oval(wine, 1034, 370, 24, 24)
	r.oval(cream, 1034, 370, 7, 7)
	r.path(0xf08a4a, "M1052 340 L1118 332 L1126 402 L1070 404 Z")
}

// coraCactus feels everything too much.
func coraCactus(r *room) {
	f := r.mood
	hop := -26 * f[wonder] * math.Abs(r.wave(1.1, 0))
	hop -= 9 * f[joy] * math.Abs(r.wave(1.5, 0))
	lean := .62*f[sadness] + .72*f[sleep] - .34*f[mischief] + .20*f[doubt]*r.wave(.35, 0) + .16*f[joy]*r.wave(1.5, 0) + .05*f[anger]*r.wave(12, 0) + .06*f[fear]*r.wave(14, 0)
	if !lying() {
		lean += .6 * f[mischief] // away from her head, or it would not be seen
	}
	tall := 1 + .22*f[wonder] + .10*f[joy] + .12*f[anger] - .58*f[fear] - .10*f[sadness]
	skin := r.hue(0x9fa84c, [feelings]uint32{joy: 0x9dba45, sadness: 0xa7a068, anger: 0xc4603a, fear: 0xb5b878, love: 0xc58f5c, sleep: 0x8f9a55})
	hot, pink := uint32(0xf08a4a), uint32(0xe8566a)

	r.move(884, 356, lean, 1, 0, hop)
	top := 354 - 86*tall
	for i := range 12 { // its spines, for when it is angry
		if y := top + 12 + float64(i/2)*13; f[anger] > .05 && y < 350 {
			way := float64(i%2*2 - 1)
			r.stroke(0x7a2d22, 3, point{884 + 14*way, y}, point{884 + (16+15*f[anger])*way, y - 5})
		}
	}
	arm := 30*f[joy] + 34*f[wonder] + 20*f[anger] - 44*f[sadness] - 40*f[sleep] + 8*f[mischief]
	wave := 7 * f[joy] * r.wave(3, 0)
	y := 354 - 30*tall
	r.stroke(skin, 17, point{900, y}, point{922, y}, point{922 + wave, y - 30 - arm})
	r.stroke(skin, 17, point{868, y + 10}, point{848, y + 10}, point{848 + wave, y - 14 - arm})
	r.box(skin, 868, top, 32, 354-top, 16)
	bloom := 9 + 5*f[joy] - 9*f[love] - 6*f[fear]
	if fall := f[sadness]; fall < .5 {
		r.oval(hot, 884, top-2, bloom, .8*bloom)
	}
	r.oval(hot, 922+wave, y-40-arm, 9*f[joy], 8*f[joy])
	r.oval(pink, 848+wave, y-24-arm, 9*f[joy], 8*f[joy])
	r.heart(pink, 884, top-10, f[love]*(20+3*r.wave(1.3, 0)))
	r.rest()
	r.path(0xd08a3c, "M852 352 L916 352 L908 404 L860 404 Z")
	if f[sadness] > .5 { // its flower, on the floor
		r.oval(hot, 934, 398, 9, 5)
	}
	r.rising(3, 884, 250, 130, 13*f[love], func(i int, x, y, size float64) { r.heart(pink, x, y, size) })
	for i := range 3 {
		if r.lap(.5, 0) > .2+.2*float64(i) {
			r.oval(0xb5553a, 862+22*float64(i), 236, 6*f[doubt], 6*f[doubt])
		}
	}
	if f[sleep] > .3 {
		for i := range 2 {
			p := r.lap(.3, .5*float64(i))
			x, y, k := 926+16*p, 300-70*p, f[sleep]*(8+9*p)*min(1, 5*(1-p))
			if k > 1 {
				r.stroke(0xffe9ad, 4, point{x - k, y - k}, point{x + k, y - k}, point{x + k, y - k}, point{x - k, y + k}, point{x - k, y + k}, point{x + k, y + k})
			}
		}
	}
}

// roomNela is where she listens: the records, a good speaker and nothing that makes noise. Her prints are the sound of the
// moment: that of the voice, and of what it makes her feel.
func roomNela(r *room) {
	r.hears = true
	f := r.mood
	r.breathe([feelings]uint32{sadness: 0xdde3ee, anger: 0xffdcd4, fear: 0xd9dce8, love: 0xffe6e4, sleep: 0x8d95bb})
	const pale, soft, mid, deep, navy, rose = 0xdadfea, 0xcdd4e2, 0xbac3d6, 0x9ba6be, 0x5b6481, 0xf6b9ac
	r.wall(0xe9ecf3)
	r.ceiling(0xf6f7fa, 0xd5dbe7)
	r.floor(pale, 572, 68)
	// three prints that are one sound
	r.phone(-235, -40)
	for i, x := range []float64{40, 146, 252} {
		r.box(mid, x, 78, 90, 128, 3)
		r.box(0xf6f7fa, x+6, 84, 78, 116, 1)
		for k := range 5 {
			n := 5*i + k
			high, up := nelaSound(r, n, k)
			colour := uint32(deep)
			if n == 7 {
				colour = 0xef8d7c
			}
			colour = r.hue(colour, [feelings]uint32{joy: 0xf2a65a, sadness: 0x8b9cc4, anger: 0xe0473d, love: 0xf0788c, wonder: 0xef8d7c, mischief: 0x9a7fc4})
			r.box(colour, x+17+12*float64(k), 142-high/2-up, 7, high, 3.5)
		}
	}
	// the sideboard with the record player
	r.phone(-290, 0)
	r.box(deep, 36, 596, 12, 44, 0)
	r.box(deep, 326, 596, 12, 44, 0)
	r.box(mid, -20, 432, 384, 166, 8)
	r.box(deep, -20, 432, 384, 10, 4)
	r.box(soft, 0, 456, 172, 128, 4)
	r.books(6, 584, [3]float64{13, 112, deep}, [3]float64{9, 114, rose}, [3]float64{12, 110, navy}, [3]float64{10, 114, 0xf6f7fa}, [3]float64{14, 112, deep}, [3]float64{9, 110, mid}, [3]float64{12, 114, navy}, [3]float64{10, 112, 0xf6f7fa}, [3]float64{13, 110, deep}, [3]float64{9, 113, rose}, [3]float64{12, 112, mid}, [3]float64{14, 114, deep})
	r.box(soft, 186, 456, 164, 128, 4)
	r.box(deep, 254, 474, 28, 6, 3)
	r.box(navy, 50, 400, 196, 32, 7)
	r.oval(0x3d4460, 134, 400, 72, 10)
	r.oval(rose, 134, 399, 20, 3)
	r.rising(4, 150, 384, 170, 1.5*f[joy], func(i int, x, y, size float64) {
		r.note([]uint32{navy, 0xef8d7c, deep, 0xf2a65a}[i], x+20*float64(i%2), y, size)
	})
	r.line(deep, 5, "M226 400 L226 378 L176 393")
	r.box(deep, 276, 296, 72, 136, 8)
	beat := 5*r.loud + 4*f[joy]*math.Abs(r.wave(1.5, 0)) + 5*f[anger]*math.Abs(r.wave(6, 0)) + 4*f[love]*max(0, r.wave(1.2, 0))
	r.oval(navy, 312, 384, 25+beat, 25+beat)
	r.oval(deep, 312, 384, 9+beat, 9+beat)
	r.oval(navy, 312, 328, 13, 13)
	// the lamp that bends over the armchair
	r.phone(-640, -30)
	r.line(deep, 6, "M1104 640 L1104 210")
	r.move(1104, 210, -.34*f[sadness]-.42*f[sleep]+.10*f[joy]*r.wave(.75, 0)+.16*f[wonder]+.02*f[fear]*r.wave(12, 0)+.03*f[anger]*r.wave(9, 0)-.14*f[mischief], 1, 0, 0) // it bends its head
	r.line(deep, 6, "M1104 214 L1104 210 C1104 96 1026 60 948 92")
	r.path(rose, "M900 158 C900 108 928 86 954 86 C980 86 1006 108 1006 158 Z")
	r.oval(r.hue(0xfdf0e6, [feelings]uint32{joy: 0xfff0b4, sleep: 0xd09a92, love: 0xffd3d3}), 953, 158, 53, 8)
	r.rest()
	// the armchair, with the headphones on its arm
	r.phone(-600, 0)
	r.box(mid, 836, 350, 250, 280, 62)
	r.box(soft, 862, 480, 200, 90, 26)
	r.box(deep, 802, 454, 74, 200, 32)
	r.box(deep, 1046, 454, 74, 200, 32)
	r.path(rose, "M920 412 Q970 402 1016 410 Q1026 452 1018 496 Q970 504 926 496 Q914 452 920 412 Z")
	r.line(navy, 7, "M811 466 C800 400 878 400 867 466")
	r.oval(navy, 811, 474, 12, 21)
	r.oval(navy, 867, 474, 12, 21)
}

// nelaSound is how tall one of the fifteen bars of the prints is, and how much over the middle. k is its place in its print.
func nelaSound(r *room, n, k int) (high, up float64) {
	f, late := r.mood, float64(n)
	rest := []float64{18, 40, 66, 34, 14, 26, 58, 80, 46, 22, 38, 62, 30, 16, 8}[n]
	felt := [feelings]float64{
		joy:      24 + 76*math.Abs(r.wave(1.5, .8*late)),
		sadness:  9 + 7*r.wave(.3, .5*late),
		anger:    []float64{30, 104}[n%2] - 22*math.Abs(r.wave(8, late)),
		fear:     8 + 16*math.Abs(r.wave(9, 2.1*late)),
		love:     []float64{36, 58, 62, 58, 36}[k] + 6*r.wave(1.2, 0),
		wonder:   []float64{7, 7, 100, 7, 7}[k],
		doubt:    30 + 24*r.wave(.6, .7*late),
		sleep:    6 + 2*r.wave(.25, 0),
		mischief: 14 + 19*float64(k),
	}
	all := 0.0
	for i, much := range f {
		all += much
		high += much * felt[i]
	}
	high = high/max(1, all) + rest*(1-min(1, all))
	high += r.loud * 60 * (r.wave(2.6, 1.7*late) + .35)
	return max(5, min(108, high)), f[love] * []float64{12, 6, -8, 6, 12}[k] // together they are a heart
}

// roomVera is her office, high over the city, with everything filed. She has it all under control: it is the clock that
// loses its head, and the binders do what she would like to.
func roomVera(r *room) {
	f := r.mood
	r.breathe([feelings]uint32{sadness: 0xdae2e6, anger: 0xffd6c6, fear: 0xd6d9e0, love: 0xffe5dd, sleep: 0x828bb0, mischief: 0xffeccd})
	const pale, soft, mid, deep, dark, gold, cream = 0xdbe8e2, 0xc3d8d0, 0xa9c6bd, 0x86aaa1, 0x5f857f, 0xf0bd72, 0xfbf3e4
	r.wall(0xd3e3dc)
	r.ceiling(0xe6efea, 0xbfd3cb)
	// the window
	r.phone(-215, 0)
	r.box(soft, -20, 2, 350, 484, 0)
	air := r.air
	r.air = tint{255, 255, 255}
	veraCity(r)
	r.air = air
	r.box(soft, 146, 14, 12, 458, 0)
	r.box(cream, -20, 472, 362, 16, 3)
	// a plant on the floor before it
	r.phone(-260, 0)
	r.line(dark, 6, "M250 566 C250 500 246 450 238 410 M252 560 C262 500 282 470 306 446 M248 560 C236 510 216 486 190 470")
	low := 70*f[sadness] + 40*f[sleep] - 10*f[joy] - 16*f[wonder] + 3*f[fear]*r.wave(9, 0)
	r.leaf(deep, 246, 470, 150, 408+low, 34)
	r.leaf(dark, 246, 452, 226-30*f[sadness], 322+low, 34)
	r.leaf(deep, 262, 470, 340, 384+low, 32)
	r.leaf(dark, 236, 520, 130, 498+.6*low, 28)
	r.leaf(dark, 264, 514, 356, 474+.6*low, 28)
	r.path(gold, "M196 552 L306 552 L294 660 L208 660 Z")
	r.box(0xe2aa5c, 190, 546, 122, 18, 5)
	// the clock
	r.phone(-545, -40)
	r.move(830, 92, .14*f[anger]*r.wave(13, 0)+.08*f[joy]*r.wave(1.4, 0), 1+.10*f[wonder]+.06*f[love]*r.wave(1.2, 0), 4*f[anger]*r.wave(17, 0), 0)
	bell := r.hue(cream, [feelings]uint32{anger: 0xe2604a, love: 0xf3a3a0, wonder: gold})
	if ring := max(f[anger], f[wonder]); ring > .05 { // it is an alarm clock when it has to be
		r.oval(bell, 804, 58, 14*ring, 14*ring)
		r.oval(bell, 856, 58, 14*ring, 14*ring)
	}
	r.oval(bell, 830, 92, 42, 42)
	r.oval(r.hue(0xfffdfb, [feelings]uint32{anger: 0xffe3d6, love: 0xffe9e6}), 830, 92, 35, 35)
	hand := func(long, angle float64) {
		sin, cos := math.Sincos(angle)
		r.stroke(dark, 5, point{830, 92}, point{830 + long*sin, 92 - long*cos})
	}
	still := 1 - min(1, f[wonder]) // at twelve
	hand(24, 6*f[fear]*r.wave(.45, 0)+.5*f[doubt]*r.wave(1, 0)-.9*f[mischief])
	hand(20, still*2*math.Pi/3*1.1+2.5*f[fear]*r.wave(.3, 0)+1.1*f[sleep])
	r.heart(0xe8566a, 830, 92, 15*f[love])
	r.rest()
	// the shelves, one with each year in its place
	r.phone(-530, 0)
	for _, y := range []float64{226, 404} {
		r.box(deep, 806, y, 350, 13, 3)
		r.box(pale, 806, y+13, 350, 5, 0)
	}
	r.phone(-640, 0)
	out := 2
	if !lying() {
		out = 1 // the third one is not seen
	}
	for i, c := range []uint32{mid, mid, 0xe9a996, mid, mid} {
		x := 924 + 43*float64(i)
		late := float64(i)
		up := 26*f[joy]*max(0, r.wave(1.1, .9*late)) + 9*f[anger]*math.Abs(r.wave(5, 2*late)) + 20*f[wonder]*math.Abs(r.wave(1.3, 0))
		lean := .055*f[sadness]*(late+1) + .04*f[sleep]*(late+1) + .02*f[fear]*r.wave(11, 2*late)
		if i == out { // one of them always wants to go out
			up += 34 * f[mischief]
			lean -= .10 * f[mischief]
		}
		r.move(x+39, 226, lean, 1, 0, -up)
		r.box(c, x, 104, 39, 122, 4)
		r.box(cream, x+9, 122, 21, 34, 2)
		r.oval(deep, x+19.5, 200, 6, 6)
		r.heart(0xe8566a, x+19.5, 139, f[love]*(8+1.5*r.wave(1.2, late)))
		r.rest()
	}
	r.phone(-530, 0)
	r.books(822, 404, [3]float64{24, 104, dark}, [3]float64{30, 118, mid}, [3]float64{20, 96, gold}, [3]float64{28, 110, deep})
	r.path(0xe9a996, "M930 400 L952 306 L972 311 L952 404 Z")
	r.box(cream, 1002, 318, 104, 86, 3)
	r.box(0xf5c5ba, 1011, 327, 86, 68, 0)
	r.path(0xe9a996, "M1011 395 L1040 352 L1060 376 L1074 360 L1097 395 Z")
	// the cabinet
	r.phone(-530, 0)
	r.box(deep, 816, 500, 340, 160, 6)
	r.box(dark, 806, 490, 350, 13, 4)
	for _, x := range []float64{830, 988} {
		r.box(mid, x, 518, 146, 130, 4)
		r.box(cream, x+53, 536, 40, 16, 2)
		r.box(dark, x+55, 566, 36, 6, 3)
	}
	r.box(cream, 846, 446, 44, 44, 6)
	r.line(cream, 7, "M890 458 C908 456 908 480 890 478")
	r.box(0xe9a996, 960, 474, 118, 16, 3)
	r.box(cream, 970, 460, 100, 14, 3)
}

// veraCity is what is seen from her window, up to 316, 472.
func veraCity(r *room) {
	f := r.mood
	r.box(r.hue(0xfdf1dd, [feelings]uint32{joy: 0xfde3c4, sadness: 0xc9d3d8, anger: 0xe59a80, fear: 0xb4b5c6, love: 0xf9c4c0, wonder: 0xfff7dc, doubt: 0xf3eee2, sleep: 0x333c66, mischief: 0xf8cf9a}), -20, 14, 336, 458, 0)
	for i := range 8 {
		size := f[sleep] * (2.6 + .8*r.wave(.5, float64(i)))
		r.oval(0xfdf3cf, 28+float64(i*83%270), 34+float64(i*41%110), size, size)
	}
	y := 138 + 90*f[sadness] + 60*f[love] + 60*f[mischief] - 20*f[joy] - 40*f[sleep]
	r.oval(r.hue(0xfbd9a5, [feelings]uint32{joy: 0xffc65c, sadness: 0xe3dfd2, anger: 0xd9543c, love: 0xf2806c, sleep: 0xf6f0cf}), 226, y, 38+8*f[wonder], 38+8*f[wonder])
	for i, at := range [3]point{{272, 96}, {92, 84}, {196, 62}} { // fireworks
		p := r.lap(.75, .37*float64(i))
		if out := 54 * f[joy] * math.Sqrt(p); out > 4 && p < .9 {
			r.rays([]uint32{0xe8604c, 0x5f857f, 0xe0912f}[i], 4.5*(1-p)+1, at[0], at[1], .55*out, out, float64(i), 11)
		}
	}
	r.path(r.hue(0xf3dccb, [feelings]uint32{sadness: 0xb3bfc6, anger: 0xc07a6c, fear: 0x9d9db3, love: 0xf0b3ac, sleep: 0x4a4f7c, mischief: 0xe8bd94}), "M0 250 L36 250 L36 206 L84 206 L84 270 L112 270 L112 176 L130 156 L148 176 L148 290 L186 290 L186 226 L236 226 L236 300 L262 300 L262 252 L316 252 L316 472 L0 472 Z")
	near := r.hue(0xe6c4b8, [feelings]uint32{sadness: 0x9aa8b2, anger: 0x9c5a54, fear: 0x86869f, love: 0xdf968f, sleep: 0x3b3f69, mischief: 0xd7a27e})
	r.path(near, "M0 342 L52 342 L52 296 L98 296 L98 372 L150 372 L150 322 L204 322 L204 386 L240 386 L240 340 L290 340 L290 398 L316 398 L316 472 L0 472 Z")
	window := func(i int, x, y float64) {
		on := 1.0 // somebody is there
		late := float64(i)
		on -= f[sleep] * float64(min(1, i*7%5%2)) // almost all have gone
		if r.lap(1.7, .29*late) < .5 {
			on -= .9 * f[fear]
		}
		on -= f[joy] * (.5 + .5*r.wave(1.1, .8*late))
		r.box(blend(near, r.hue(0xfdf1dd, [feelings]uint32{joy: 0xffe08a, sleep: 0xffd97a, love: 0xffe4d6, anger: 0xffc08a}), max(0, on)), x, y, 8, 11, 0)
	}
	for i := range 12 {
		window(i, 62+float64(i%2)*18, 310+float64(i/2)*24)
		window(i+12, 162+float64(i%2)*18, 336+float64(i/2)*22)
	}
	if f[sadness] > .05 {
		for i := range 20 {
			p := r.lap(1.2, float64(i)*.37)
			rx, ry := 14+float64(i*67%290), 24+400*p
			r.stroke(0xe9f1f5, 2.6*f[sadness], point{rx, ry}, point{rx - 4, ry + 17*f[sadness]})
		}
	}
}

// roomSumi is in greys: each one is how much is left there of the colour of the wall, which changes with her mood.
func roomSumi(r *room) {
	const soft, mid, deep, light = 0xf0f0f0, 0xe0e0e0, 0xcccccc, 0xf8f8f8
	r.wall(0xffffff)
	r.ceiling(0xf0f0f0, 0xd8d8d8)
	// dots of a printed page, smaller as they go up
	var dots [][]point
	for row := range 21 { // the first ones are under the picture
		for col := range 48 {
			size := min(8.4, 11.76-.56*float64(row))
			dots = append(dots, ovalLine(12+24*float64(col)+12*float64(row%2), 748-18*float64(row), size, size))
		}
	}
	r.add(soft, dots)
	// the round window, with a branch
	r.phone(-150, -60)
	r.oval(mid, 178, 214, 146, 146)
	r.oval(light, 178, 214, 128, 128)
	r.line(deep, 9, "M62 268 C112 252 150 226 186 176 C200 156 226 142 262 138")
	r.line(deep, 5, "M142 236 C172 244 200 240 226 222 M186 176 C182 152 186 134 196 118")
	for _, at := range []point{{196, 116}, {228, 220}, {262, 138}, {112, 250}, {160, 210}, {212, 152}} {
		for k := range 5 {
			sin, cos := math.Sincos(2 * math.Pi * (float64(k)/5 + .05))
			r.oval(mid, at[0]+9*cos, at[1]+9*sin, 7, 7)
		}
		r.oval(deep, at[0], at[1], 4, 4)
	}
	r.path(mid, "M172 86 L184 86 L184 342 L172 342 Z")
	r.path(mid, "M50 208 L306 208 L306 220 L50 220 Z")
	// the shelf of comics, and the cat that brings luck
	r.phone(-290, 0)
	r.box(deep, -10, 520, 368, 14, 3)
	r.books(14, 520, [3]float64{22, 84, deep}, [3]float64{22, 84, mid}, [3]float64{22, 84, deep}, [3]float64{22, 84, deep}, [3]float64{22, 84, mid}, [3]float64{22, 84, deep}, [3]float64{30, 96, mid}, [3]float64{16, 76, deep})
	r.path(mid, "M248 520 C226 486 238 452 262 444 C246 424 246 402 254 382 L272 394 Q286 390 300 394 L318 382 C326 402 326 424 310 444 C334 452 346 486 324 520 Z")
	r.line(mid, 24, "M326 470 C346 452 346 426 338 404")
	r.line(deep, 4, "M266 414 Q271 408 276 414 M296 414 Q301 408 306 414 M286 422 L286 426")
	r.box(deep, 260, 442, 52, 8, 4)
	r.oval(deep, 286, 456, 8, 8)
	// lanterns
	r.phone(-530, -14)
	for _, l := range [][3]float64{{846, 118, 1}, {1030, 208, 1.25}} {
		x, y, k := l[0], l[1], l[2]
		r.box(deep, x-1.5, 0, 3, y, 0)
		r.oval(mid, x, y+58*k, 62*k, 58*k)
		for _, h := range []float64{-36, -18, 0, 18, 36} {
			half := 62 * k * math.Sqrt(1-h*h/58/58)
			r.box(soft, x-half+3, y+(58+h)*k-1.5, 2*half-6, 3, 1)
		}
		r.box(deep, x-26*k, y-6*k, 52*k, 13*k, 3)
		r.box(deep, x-26*k, y+109*k, 52*k, 13*k, 3)
		r.line(deep, 3, map[bool]string{true: "M846 240 L846 276", false: "M1030 358 L1030 404"}[x < 900])
	}
	// a low table with the ink and the brushes
	r.phone(-540, 0)
	r.box(deep, 800, 528, 350, 14, 3)
	r.box(mid, 826, 542, 16, 100, 0)
	r.box(mid, 1094, 542, 16, 100, 0)
	r.path(mid, "M868 462 L926 462 L920 528 L874 528 Z")
	r.line(deep, 7, "M882 462 L868 392 M898 462 L900 376 M912 462 L934 398")
	r.leaf(deep, 868, 398, 860, 358, 9)
	r.leaf(deep, 900, 382, 902, 340, 9)
	r.leaf(deep, 934, 404, 948, 366, 9)
	r.path(deep, "M1002 528 L1008 496 Q1008 486 1020 486 L1020 474 L1050 474 L1050 486 Q1062 486 1062 496 L1068 528 Z")
}

// roomNoa is only what each thing is made of: the lights say what is seen of it. Her television says what she does not,
// and lights the room with it.
func roomNoa(r *room) {
	f := r.mood
	const wood, dark = 0x6b4a3a, 0x33262c
	r.wall(0x5c545a)
	r.ceiling(0x4a434a, 0x30242a)
	r.dim = vec{.42, .38, .46}.times(1 - .30*f[sleep] - .22*f[fear])
	r.floor(0x30242a, 548, 14)
	r.floor(0x3f3034, 562, 78)
	// the window: it is night, and the street light gets in
	r.phone(-200, 0)
	r.glow(190, 230, 300, vec{.72, .56, .34}.times(1-.45*f[sleep]-.35*f[fear]-.25*f[sadness]))
	r.box(dark, 56, 40, 262, 388, 0)
	r.box(0x9c7c58, 70, 54, 234, 360, 0)
	r.path(0x6c5546, "M70 330 L112 330 L112 268 L150 268 L150 346 L196 346 L196 236 L240 236 L240 310 L304 310 L304 414 L70 414 Z")
	r.box(dark, 181, 54, 12, 360, 0)
	r.box(dark, 70, 218, 234, 12, 0)
	r.box(wood, 40, 424, 294, 16, 0)
	r.path(0x7a2226, "M22 24 L98 24 C102 180 84 320 44 470 L18 470 Z") // the curtain
	r.path(0x5e181e, "M56 24 L74 24 C76 190 62 330 38 470 L30 470 C50 330 60 190 56 24 Z")
	r.box(dark, 10, 18, 340, 10, 0)
	// a chest with candles
	r.phone(-300, 0)
	flame := max(0, 1-f[sleep]-.85*f[fear]) * (1 + .5*f[anger] + .15*(f[anger]+f[fear]+f[love])*r.wave(5, 0))
	r.glow(306, 440, 95, vec{.55, .36, .12}.times(flame))
	r.box(wood, 120, 494, 226, 150, 0)
	r.box(0x855d48, 112, 482, 242, 14, 0)
	r.box(dark, 134, 530, 198, 4, 0)
	r.box(0xd9cbb0, 292, 446, 16, 36, 0)
	r.box(0xd9cbb0, 316, 458, 14, 24, 0)
	if flame > .1 {
		r.leaf(0xffd27a, 300, 448, 300, 448-24*flame, 7)
		r.leaf(0xffd27a, 323, 460, 323, 460-22*flame, 6)
	}
	// posters
	r.phone(-540, -20)
	r.box(0x8f2f30, 806, 58, 126, 172, 0)
	r.path(0x1f181c, "M824 178 C824 100 914 100 914 178 L900 164 L886 184 L869 166 L852 184 L838 164 Z")
	r.path(0x1f181c, "M832 132 L836 92 L858 112 Z M906 132 L902 92 L880 112 Z")
	r.path(r.hue(0xe2a23c, [feelings]uint32{anger: 0xff3a28, mischief: 0xf6ff6a, sleep: 0x3a2c22}), "M846 140 L862 146 L846 150 Z M892 140 L876 146 L892 150 Z")
	r.box(0xc9b48f, 838, 200, 62, 8, 0)
	r.box(0x4d5a68, 958, 86, 104, 136, 0)
	r.oval(0xc9c4b0, 1010, 146, 34, 34)
	r.oval(0x4d5a68, 1024, 138, 28, 28)
	// the television, with a game waiting
	r.phone(-664, -40)
	noaGlow(r)
	r.box(wood, 800, 508, 352, 140, 0)
	r.box(0x855d48, 790, 494, 370, 16, 0)
	r.box(dark, 818, 528, 150, 96, 0)
	r.books(828, 624, [3]float64{14, 70, 0x8f2f30}, [3]float64{14, 70, 0x4d5a68}, [3]float64{14, 70, 0xc9b48f}, [3]float64{14, 70, 0x4d5a68}, [3]float64{14, 70, 0x8f2f30}, [3]float64{14, 70, 0x855d48}, [3]float64{14, 70, 0xc9b48f})
	r.box(0x4a4046, 880, 306, 236, 188, 8)
	r.box(0x2a2228, 896, 322, 168, 146, 10)
	noaScreen(r)
	r.oval(0x8a7c80, 1090, 348, 11, 11)
	r.oval(0x8a7c80, 1090, 384, 11, 11)
	r.box(0x8a7c80, 1078, 418, 24, 4, 0)
	r.box(0x8a7c80, 1078, 430, 24, 4, 0)
	r.box(0x8a8288, 814, 474, 58, 20, 0)
	r.oval(0xc0433c, 862, 482, 4, 4)
}

// roomMora is where she draws: shapes of paper on the wall joined by lines, her sketches and her pencils. The shapes act
// what she feels, as in the first lesson of an animator, and her portrait makes her faces.
func roomMora(r *room) {
	f := r.mood
	r.breathe([feelings]uint32{sadness: 0xdfe3ee, anger: 0xffdcd6, fear: 0xdcdcea, love: 0xffe6ec, sleep: 0x918fbb})
	const pale, soft, mid, deep, grey, white = 0xe9e2f3, 0xdcd2ec, 0xc9bbe0, 0xa997cb, 0xcfc8da, 0xfdfbff
	const lilac, blue, sky, teal, mint, orange, peach = 0xc9a4e2, 0xa3b8fa, 0xd6dffc, 0x8fe3d8, 0xc9f3ec, 0xf9c587, 0xfddfb9
	r.wall(0xf3eef9)
	r.ceiling(white, soft)
	r.floor(pale, 578, 62)
	// the shapes, each one with two tones
	r.phone(-195, 0)
	moraShapes(r)
	// a table with her pencils, a lamp and paper
	r.phone(-262, 0)
	r.line(deep, 9, "M36 512 L20 640 M318 512 L334 640")
	r.box(mid, -20, 498, 376, 18, 4)
	r.box(white, 22, 484, 128, 7, 1)
	r.box(sky, 14, 491, 128, 7, 1)
	r.line(0xf0609f, 8, "M262 440 L252 388")
	r.line(blue, 8, "M276 440 L277 374")
	r.line(orange, 8, "M290 440 L303 392")
	r.box(teal, 244, 430, 64, 68, 6)
	r.box(mint, 244, 430, 24, 68, 6)
	r.oval(lilac, 194, 472, 26, 26)
	r.path(0xe3cff1, "M176 454 C169 464 171 478 179 487 C188 495 202 497 212 490 Z")
	// her sketches, pinned
	r.phone(-582, -36)
	for i, x := range []float64{838, 974} {
		y := 74 + 22*float64(i)
		r.box(soft, x+5, y+6, 118, 148, 2)
		r.box(white, x, y, 118, 148, 2)
		r.oval([]uint32{0xf0609f, teal}[i], x+59, y+9, 6, 6)
	}
	moraPortrait(r, blue)
	r.line(blue, 3, "M1006 168 L1032 128 L1058 168 Z M1000 196 L1064 196 M1000 208 L1044 208")
	r.oval(peach, 1032, 155, 9, 9)
	// a shelf with toy blocks
	r.phone(-545, 0)
	r.box(mid, 812, 372, 344, 14, 4)
	r.box(orange, 838, 312, 60, 60, 4)
	r.path(peach, "M842 312 L898 312 L838 372 L838 316 Z")
	r.move(868, 300, .24*f[mischief]+.10*f[joy]*r.wave(1.5, 0)-.02*f[anger]*r.wave(12, 0), 1, 0, -34*f[wonder]*math.Abs(r.wave(1.1, 0))-12*f[joy]*math.Abs(r.wave(1.5, 0)))
	r.path(teal, "M838 312 L898 312 L868 262 Z")
	r.path(mint, "M838 312 L868 312 L868 262 Z")
	r.move(948, 338, .5*f[doubt]*r.wave(.4, 0)+.5*f[sadness], 1, 0, -26*f[joy]*math.Abs(r.wave(1.5, .6))-3*f[fear]*math.Abs(r.wave(9, 0)))
	r.oval(blue, 948, 338, 34, 34)
	r.path(sky, "M924 314 C937 302 958 303 971 315 C983 328 984 349 972 362 Z")
	r.rest()
	r.path(lilac, "M1004 372 L1004 322 C1004 300 1022 282 1044 282 C1066 282 1084 300 1084 322 L1084 372 L1062 372 L1062 330 C1062 320 1054 312 1044 312 C1034 312 1026 320 1026 330 L1026 372 Z")
	// the drawers for the paper, and a plant
	r.phone(-545, 0)
	r.box(mid, 852, 470, 304, 180, 8)
	r.box(deep, 844, 460, 312, 14, 4)
	for i := range 3 {
		y := 486 + 50*float64(i)
		r.box(pale, 866, y, 276, 42, 4)
		r.box([]uint32{peach, mint, sky}[i], 866, y, 70, 42, 4)
		r.oval(deep, 1004, y+21, 6, 6)
	}
	r.leaf(0x7fcfc0, 900, 416, 862, 392, 13)
	r.leaf(teal, 902, 418, 890, 388, 13)
	r.leaf(0x7fcfc0, 906, 418, 940, 390, 13)
	r.path(0xf58ab4, "M878 412 L930 412 L922 460 L886 460 Z")
	r.path(0xfbb9d2, "M878 412 L900 412 L902 460 L886 460 Z")
}

func moraShapes(r *room) {
	f := r.mood
	const grey = 0xcfc8da
	centre := point{178, 212}
	at := [4]point{{110, 93}, {84, 224}, {262, 208}, {167, 344}} // a rectangle, a circle, a rhombus and a pill
	var to [4]point
	var turn, size [4]float64
	for i, c := range at {
		late := 1.4 * float64(i)
		orbit := .9 * f[doubt] * r.wave(.22, 0) // they try another order
		sin, cos := math.Sincos(orbit)
		x, y := c[0]-centre[0], c[1]-centre[1]
		together := 1 - .30*f[fear]
		to[i] = point{
			centre[0] + together*(x*cos-y*sin) + 4*f[anger]*r.wave(13, 3*late) + 2.5*f[fear]*r.wave(15, 2*late),
			centre[1] + together*(x*sin+y*cos) + 3*f[anger]*r.wave(11, late) + (30+9*float64(i%3))*f[sadness] + 10*f[sleep]*(1+r.wave(.25, late)) - 24*f[joy]*math.Abs(r.wave(1.3, late)),
		}
		way := float64(i%2*2 - 1)
		turn[i] = .16*f[joy]*r.wave(1.3, late) + .20*way*f[sadness] + .10*way*f[anger] + .13*way*f[sleep]
		size[i] = 1 + .22*f[wonder]*(1+.4*r.wave(1.4, late)) - .18*f[fear] - .06*f[sleep] + .05*f[love]*r.wave(1.2, 0)
	}
	turn[2] += .5 * math.Pi * f[mischief] * (1 + .15*r.wave(.6, 0))
	turn[0] -= .16 * f[mischief]
	link := func(a, b, c point) { r.stroke(grey, 3, a, a, b, b, c, c) }
	link(to[0], point{to[1][0], to[0][1]}, to[1])
	link(to[1], point{to[2][0], to[1][1]}, to[2])
	link(to[2], point{to[2][0], to[3][1]}, to[3])
	link(to[2], point{to[2][0], to[0][1]}, to[0])

	red, dull, rose := uint32(0xe5484a), uint32(0xa9b3cd), uint32(0xf07a9c)
	tone := func(c uint32, pale float64) uint32 {
		return r.hue(c, [feelings]uint32{anger: blend(red, 0xffffff, pale), sadness: blend(dull, 0xffffff, pale), love: blend(rose, 0xffffff, pale)})
	}
	put := func(i int) { r.move(at[i][0], at[i][1], turn[i], size[i], to[i][0]-at[i][0], to[i][1]-at[i][1]) }
	put(0)
	r.box(tone(0xe3cff1, .35), 20, 56, 180, 74, 3)
	r.box(tone(0xc9a4e2, 0), 82, 56, 118, 74, 3)
	put(1)
	if f[anger] > .05 { // it gets spines
		for i := range 14 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / 14)
			far := 62 + 24*f[anger]
			r.shape(red, point{84 + 58*cos - 13*sin, 224 + 58*sin + 13*cos}, point{84 + far*cos, 224 + far*sin}, point{84 + 58*cos + 13*sin, 224 + 58*sin - 13*cos})
		}
	}
	if round := 62 * (1 - f[love]); round > 2 {
		var half []point
		for i := range 25 {
			sin, cos := math.Sincos(math.Pi * (float64(i)/24 - .25))
			half = append(half, point{84 + round*cos, 224 + round*sin})
		}
		r.oval(tone(0xd6dffc, .35), 84, 224, round, round)
		r.shape(tone(0xa3b8fa, 0), half...)
	}
	r.heart(rose, 84, 224, 66*f[love]*(1+.06*r.wave(1.2, 0)))
	put(2)
	r.shape(tone(0xc9f3ec, .35), point{262, 150}, point{318, 208}, point{206, 208})
	r.shape(tone(0x8fe3d8, 0), point{206, 208}, point{318, 208}, point{262, 266})
	put(3)
	r.box(tone(0xfddfb9, .35), 92, 318, 150, 52, 26)
	r.path(tone(0xf9c587, 0), "M170 318 L216 318 C251 318 251 370 216 370 L170 370 Z")
	r.rest()
}

// moraPortrait is a sketch of herself.
func moraPortrait(r *room, blue uint32) {
	f := r.mood
	r.line(blue, 3, "M868 150 C868 118 926 118 926 150 C926 192 868 192 868 150 Z M866 146 C884 140 910 140 928 146 M914 122 C912 102 936 102 934 120 C933 130 922 130 914 122 Z")
	eyes := 1 - min(1, f[love])
	for _, side := range [2]float64{-1, 1} {
		x := 896 + 14*side
		open := 5 * (f[wonder] + .8*f[fear] + .5*f[doubt])
		up := 3 * (f[joy] - f[sleep])
		if eyes > .1 {
			r.stroke(blue, 3+open, point{x - 3, 158}, point{x, 158 - up}, point{x + 3, 158})
		}
		r.heart(0xf07a9c, x, 158, 8*f[love])
		if f[anger] > .05 {
			r.stroke(blue, 3*f[anger], point{x - 6, 150 + 3*side}, point{x + 6, 150 - 3*side})
		}
		if side > 0 && f[mischief] > .05 {
			r.stroke(blue, 3*f[mischief], point{x - 6, 147}, point{x, 143}, point{x + 6, 145})
		}
		r.oval(0xfbb9d2, 896+21*side, 168, 5*max(f[joy], f[love]), 4*max(f[joy], f[love]))
	}
	smile := 4 + 7*f[joy] + 4*f[love] + 5*f[mischief] - 12*f[sadness] - 11*f[anger] - 9*f[fear] - 4*f[doubt] - 3*f[sleep]
	if gape := f[wonder]; gape > .5 {
		r.oval(blue, 896, 176, 5*gape, 6*gape)
		return
	}
	mouth := make([]point, 9)
	for i := range mouth {
		u := float64(i)/4 - 1
		mouth[i] = point{896 + 9*u, 173 + smile*(2./3-u*u) - 3*f[mischief]*u}
	}
	r.stroke(blue, 3, mouth...)
	r.oval(0x6fa0f0, 912, 170+12*r.lap(.8, 0), 3*f[sadness], 4*f[sadness])
}

func noaGlow(r *room) {
	f := r.mood
	c := rgb(r.hue(0x3d858a, [feelings]uint32{joy: 0xd9a63c, sadness: 0x3a5fa8, anger: 0xe03426, fear: 0x9aa4a4, love: 0xe0568c, wonder: 0xe6f0e0, doubt: 0x3f8fc4, sleep: 0x14121c, mischief: 0x8a48d0}))
	much := 1 + .55*(f[joy]+f[anger]+f[love]+f[mischief]) + .5*f[wonder] + .25*f[anger]*r.wave(3, 0) + .12*f[love]*r.wave(1.2, 0) + .12*f[joy]*r.wave(2, 0)
	if f[fear] > .2 { // it fails
		much *= .55 + .9*r.lap(7.3, 0)*r.lap(4.1, 0)
	}
	r.glow(980, 395, 230, vec(c).times(much/255))
}

// noaIcons are drawn with large pixels, one for each feeling.
var noaIcons = [feelings][7]string{
	joy:      {"...#...", "...#...", "#######", ".#####.", "..###..", ".##.##.", ".#...#."},
	sadness:  {"...#...", "...#...", "..###..", ".#####.", ".#####.", ".#####.", "..###.."},
	anger:    {".#####.", "#######", "#..#..#", "#######", ".#####.", ".#.#.#.", ".#.#.#."},
	love:     {".......", ".##.##.", "#######", "#######", ".#####.", "..###..", "...#..."},
	wonder:   {"..###..", "..###..", "..###..", "..###..", ".......", "..###..", "..###.."},
	doubt:    {".####..", "#...##.", "....##.", "...##..", "..##...", ".......", "..##..."},
	sleep:    {".......", "#####..", "...#...", "..#....", ".#.....", "#####..", "......."},
	mischief: {"#.....#", "##...##", "#######", "#.###.#", "#######", ".##.##.", "..###.."},
}

// noaScreen is a game that waits, until she feels something.
func noaScreen(r *room) {
	f := r.mood
	most, much := -1, .35 // what it says does not fade: it changes at once, as in an old console
	for i, m := range f {
		if m > much {
			most, much = i, m
		}
	}
	if most < 0 {
		r.box(0x8fd8d0, 904, 330, 152, 130, 14)
		r.path(0x3f8a94, "M904 446 L904 418 L936 392 L962 412 L996 374 L1056 424 L1056 446 Q1056 460 1042 460 L918 460 Q904 460 904 446 Z")
		r.box(0xf4fbea, 946, 350, 68, 9, 0)
		return
	}
	back := [feelings]uint32{0xf2b53c, 0x3f63b0, 0x7d1420, 0x8a9090, 0xf7a3c0, 0xf4fbea, 0x4a9ad0, 0x16141e, 0x5a2a92}[most]
	front := [feelings]uint32{0xfff6c4, 0xbfe0ff, 0xff6a4a, 0xf0f4f0, 0xd9285e, 0xc0433c, 0xf4fbea, 0x5a5480, 0xf6ff6a}[most]
	r.box(back, 904, 330, 152, 130, 14)
	if most == fear { // no signal
		for i := range 60 {
			x, y := math.Floor(r.lap(5.3, .618*float64(i))*15), math.Floor(r.lap(7.7, .381*float64(i)*float64(i%7+1))*12)
			r.box([]uint32{front, 0x3a3e40}[i%2], 906+10*x, 336+10*y, 10, 6, 0)
		}
		return
	}
	const cell = 12.0
	hop := 0.0
	if most == joy || most == wonder {
		hop = -8 * math.Round(math.Abs(r.wave(1.5, 0)))
	} else if most == love {
		hop = -4 * math.Round(math.Abs(r.wave(1.2, 0)))
	} else if most == anger {
		hop = 4 * math.Round(r.wave(5, 0))
	}
	for y, row := range noaIcons[most] {
		for x, on := range row {
			if on == '#' {
				r.box(front, 938+cell*float64(x), 354+cell*float64(y)+hop, cell+.5, cell+.5, 0)
			}
		}
	}
}
