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

	dim   vec // the light that is everywhere, and the ones that add to it: only for the style that has light
	glows []roomGlow
}

func newRoom(furnish func(*room)) *room {
	r := &room{}
	furnish(r)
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

func (r *room) glow(x, y, wide float64, c vec) {
	r.glows = append(r.glows, roomGlow{point{x + r.dx, y + r.dy}, wide, c})
}

// light is what reaches a place.
func (r *room) light(x, y float64) vec {
	l := r.dim
	for _, g := range r.glows {
		l = l.add(g.c.times(math.Exp(-((x-g.at[0])*(x-g.at[0]) + (y-g.at[1])*(y-g.at[1])) / (g.wide * g.wide))))
	}
	return l
}

func (r *room) add(colour uint32, lines [][]point) {
	const left = 100 // more than what a hand moves the picture
	first, last := math.Inf(1), math.Inf(-1)
	for _, line := range lines {
		for i := range line {
			line[i][0], line[i][1] = line[i][0]+r.dx, line[i][1]+r.dy
			first, last = min(first, line[i][0]), max(last, line[i][0])
		}
	}
	if last > -left && first < float64(screenWide)+left {
		r.shapes = append(r.shapes, roomShape{ink(colour), lines})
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

// roomVal is the living room of someone who makes things: her sofa, her guitar and a window with hills.
func roomVal(r *room) {
	const wood, deep, soft, pale = 0xe2bf98, 0xd9b185, 0xebcda9, 0xf3dbb9
	r.wall(0xfae7cd)
	r.floor(0xefd0a8, 540, 100)
	r.floor(pale, 528, 12)
	// the window
	r.phone(-210, -24)
	r.box(soft, 34, 44, 262, 286, 10)
	r.box(0xfdf5e6, 48, 58, 234, 258, 4)
	r.oval(0xfbdfae, 222, 122, 30, 30)
	r.path(0xe3e2c0, "M48 236 C96 196 140 200 184 232 C220 212 254 206 282 220 L282 316 L48 316 Z")
	r.path(0xd3d8b0, "M48 276 C110 236 190 252 282 282 L282 316 L48 316 Z")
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
	r.leaf(0xa9c4ab, 866, 176, 818, 118, 20)
	r.leaf(0xb7cfb4, 868, 160, 922, 98, 20)
	r.leaf(0xa9c4ab, 873, 128, 856, 74, 16)
	r.books(934, 232, [3]float64{20, 72, deep}, [3]float64{26, 84, soft}, [3]float64{18, 66, 0x9fb0c8}, [3]float64{24, 78, wood})
	r.oval(0xefc88a, 1056, 210, 22, 22)
	r.oval(soft, 1056, 210, 10, 10)
	// her guitar, against the wall
	r.phone(-640, 0)
	r.path(deep, "M992 330 L1008 330 L1010 436 L990 436 Z")
	r.box(0xc79c6d, 986, 296, 28, 38, 5)
	r.path(0xe3a86b, "M1000 416 C1032 412 1046 432 1042 456 C1039 474 1044 484 1056 500 C1078 532 1062 592 1000 592 C938 592 922 532 944 500 C956 484 961 474 958 456 C954 432 968 412 1000 416 Z")
	r.oval(0xc1874c, 1000, 484, 20, 20)
	r.box(0xc1874c, 976, 540, 48, 9, 3)
	r.line(0xf6dcb4, 2, "M996 334 L996 542 M1004 334 L1004 542")
}

// roomCora has few things, each one chosen, and a cactus: nobody has to water it.
func roomCora(r *room) {
	const low, mid, deep, cream, wine = 0xf9c84d, 0xf0b63f, 0xdf9c31, 0xffe9ad, 0xb5553a
	r.wall(0xffd45c)
	r.floor(low, 566, 74)
	// a print, crooked on purpose
	r.phone(-200, -30)
	r.path(deep, "M70 66 L286 54 L302 328 L86 340 Z")
	r.path(cream, "M82 78 L275 67 L290 317 L97 328 Z")
	r.oval(mid, 222, 128, 30, 30)
	r.path(wine, "M94 226 C98 180 122 152 150 150 C182 150 208 176 212 219 Z")
	r.path(0xf08a4a, "M160 222 C164 190 186 172 208 171 C234 170 262 188 278 215 Z")
	r.path(deep, "M94 226 L283 215 L287 306 L99 316 Z")
	r.path(mid, "M95 250 C140 226 200 276 285 240 L287 306 L99 316 Z")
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
	r.box(deep, 966, 0, 5, 118, 0)
	r.path(wine, "M968 104 C1030 104 1064 142 1070 190 L866 190 C872 142 906 104 968 104 Z")
	r.path(cream, "M910 190 L1026 190 C1020 212 994 222 968 222 C942 222 916 212 910 190 Z")
	r.path(0xffdf82, "M890 226 L1046 226 L1126 404 L810 404 Z")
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
	r.path(0xd08a3c, "M852 352 L916 352 L908 404 L860 404 Z")
	r.box(0x9fa84c, 868, 268, 32, 86, 16)
	r.line(0x9fa84c, 17, "M900 324 L922 324 L922 294 M868 336 L848 336 L848 312")
	r.oval(0xf08a4a, 884, 266, 9, 7)
	r.box(cream, 1000, 336, 68, 68, 2)
	r.oval(wine, 1034, 370, 24, 24)
	r.oval(cream, 1034, 370, 7, 7)
	r.path(0xf08a4a, "M1052 340 L1118 332 L1126 402 L1070 404 Z")
}

// roomNela is where she listens: the records, a good speaker and nothing that makes noise.
func roomNela(r *room) {
	const pale, soft, mid, deep, navy, rose = 0xdadfea, 0xcdd4e2, 0xbac3d6, 0x9ba6be, 0x5b6481, 0xf6b9ac
	r.wall(0xe9ecf3)
	r.floor(pale, 572, 68)
	// three prints that are one sound
	r.phone(-235, -40)
	for i, x := range []float64{40, 146, 252} {
		r.box(mid, x, 78, 90, 128, 3)
		r.box(0xf6f7fa, x+6, 84, 78, 116, 1)
		for k := range 5 {
			high := []float64{18, 40, 66, 34, 14, 26, 58, 80, 46, 22, 38, 62, 30, 16, 8}[5*i+k]
			colour := uint32(deep)
			if 5*i+k == 7 {
				colour = 0xef8d7c
			}
			r.box(colour, x+17+12*float64(k), 142-high/2, 7, high, 3.5)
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
	r.line(deep, 5, "M226 400 L226 378 L176 393")
	r.box(deep, 276, 296, 72, 136, 8)
	r.oval(navy, 312, 384, 25, 25)
	r.oval(deep, 312, 384, 9, 9)
	r.oval(navy, 312, 328, 13, 13)
	// the lamp that bends over the armchair
	r.phone(-640, -30)
	r.line(deep, 6, "M1104 640 L1104 210 C1104 96 1026 60 948 92")
	r.path(rose, "M900 158 C900 108 928 86 954 86 C980 86 1006 108 1006 158 Z")
	r.oval(0xfdf0e6, 953, 158, 53, 8)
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

// roomVera is her office, high over the city, with everything filed.
func roomVera(r *room) {
	const pale, soft, mid, deep, dark, gold, cream = 0xdbe8e2, 0xc3d8d0, 0xa9c6bd, 0x86aaa1, 0x5f857f, 0xf0bd72, 0xfbf3e4
	r.wall(0xd3e3dc)
	// the window
	r.phone(-215, 0)
	r.box(soft, -20, -20, 350, 506, 0)
	r.box(0xfdf1dd, -20, -20, 336, 492, 0)
	r.oval(0xfbd9a5, 226, 138, 38, 38)
	r.path(0xf3dccb, "M0 250 L36 250 L36 206 L84 206 L84 270 L112 270 L112 176 L130 156 L148 176 L148 290 L186 290 L186 226 L236 226 L236 300 L262 300 L262 252 L316 252 L316 472 L0 472 Z")
	r.path(0xe6c4b8, "M0 342 L52 342 L52 296 L98 296 L98 372 L150 372 L150 322 L204 322 L204 386 L240 386 L240 340 L290 340 L290 398 L316 398 L316 472 L0 472 Z")
	for i := range 12 {
		r.box(0xfdf1dd, 62+float64(i%2)*18, 310+float64(i/2)*24, 8, 11, 0)
		r.box(0xfdf1dd, 162+float64(i%2)*18, 336+float64(i/2)*22, 8, 11, 0)
	}
	r.box(soft, 146, -20, 12, 492, 0)
	r.box(cream, -20, 472, 362, 16, 3)
	// a plant on the floor before it
	r.phone(-260, 0)
	r.line(dark, 6, "M250 566 C250 500 246 450 238 410 M252 560 C262 500 282 470 306 446 M248 560 C236 510 216 486 190 470")
	r.leaf(deep, 246, 470, 150, 408, 34)
	r.leaf(dark, 246, 452, 226, 322, 34)
	r.leaf(deep, 262, 470, 340, 384, 32)
	r.leaf(dark, 236, 520, 130, 498, 28)
	r.leaf(dark, 264, 514, 356, 474, 28)
	r.path(gold, "M196 552 L306 552 L294 660 L208 660 Z")
	r.box(0xe2aa5c, 190, 546, 122, 18, 5)
	// the clock
	r.phone(-545, -40)
	r.oval(cream, 830, 92, 42, 42)
	r.oval(0xfffdfb, 830, 92, 35, 35)
	r.line(dark, 5, "M830 92 L830 68 M830 92 L848 100")
	// the shelves, one with each year in its place
	r.phone(-530, 0)
	for _, y := range []float64{226, 404} {
		r.box(deep, 806, y, 350, 13, 3)
		r.box(pale, 806, y+13, 350, 5, 0)
	}
	r.phone(-640, 0)
	for i, c := range []uint32{mid, mid, 0xe9a996, mid, mid} {
		x := 924 + 43*float64(i)
		r.box(c, x, 104, 39, 122, 4)
		r.box(cream, x+9, 122, 21, 34, 2)
		r.oval(deep, x+19.5, 200, 6, 6)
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

// roomSumi is in greys: each one is how much is left there of the colour of the wall, which changes with her mood.
func roomSumi(r *room) {
	const soft, mid, deep, light = 0xf0f0f0, 0xe0e0e0, 0xcccccc, 0xf8f8f8
	r.wall(0xffffff)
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

// roomNoa is only what each thing is made of: the lights say what is seen of it.
func roomNoa(r *room) {
	const wood, dark = 0x6b4a3a, 0x33262c
	r.wall(0x5c545a)
	r.dim = vec{.42, .38, .46}
	r.floor(0x30242a, 548, 14)
	r.floor(0x3f3034, 562, 78)
	// the window: it is night, and the street light gets in
	r.phone(-200, 0)
	r.glow(190, 230, 300, vec{.72, .56, .34})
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
	r.glow(306, 440, 95, vec{.55, .36, .12})
	r.box(wood, 120, 494, 226, 150, 0)
	r.box(0x855d48, 112, 482, 242, 14, 0)
	r.box(dark, 134, 530, 198, 4, 0)
	r.box(0xd9cbb0, 292, 446, 16, 36, 0)
	r.box(0xd9cbb0, 316, 458, 14, 24, 0)
	r.leaf(0xffd27a, 300, 448, 300, 424, 7)
	r.leaf(0xffd27a, 323, 460, 323, 438, 6)
	// posters
	r.phone(-540, -20)
	r.box(0x8f2f30, 806, 58, 126, 172, 0)
	r.path(0x1f181c, "M824 178 C824 100 914 100 914 178 L900 164 L886 184 L869 166 L852 184 L838 164 Z")
	r.path(0x1f181c, "M832 132 L836 92 L858 112 Z M906 132 L902 92 L880 112 Z")
	r.path(0xe2a23c, "M846 140 L862 146 L846 150 Z M892 140 L876 146 L892 150 Z")
	r.box(0xc9b48f, 838, 200, 62, 8, 0)
	r.box(0x4d5a68, 958, 86, 104, 136, 0)
	r.oval(0xc9c4b0, 1010, 146, 34, 34)
	r.oval(0x4d5a68, 1024, 138, 28, 28)
	// the television, with a game waiting
	r.phone(-600, 0)
	r.glow(980, 395, 230, vec{.24, .52, .54})
	r.box(wood, 800, 508, 352, 140, 0)
	r.box(0x855d48, 790, 494, 370, 16, 0)
	r.box(dark, 818, 528, 150, 96, 0)
	r.books(828, 624, [3]float64{14, 70, 0x8f2f30}, [3]float64{14, 70, 0x4d5a68}, [3]float64{14, 70, 0xc9b48f}, [3]float64{14, 70, 0x4d5a68}, [3]float64{14, 70, 0x8f2f30}, [3]float64{14, 70, 0x855d48}, [3]float64{14, 70, 0xc9b48f})
	r.box(0x4a4046, 880, 306, 236, 188, 8)
	r.box(0x2a2228, 896, 322, 168, 146, 10)
	r.box(0x8fd8d0, 904, 330, 152, 130, 14)
	r.path(0x3f8a94, "M904 446 L904 418 L936 392 L962 412 L996 374 L1056 424 L1056 446 Q1056 460 1042 460 L918 460 Q904 460 904 446 Z")
	r.box(0xf4fbea, 946, 350, 68, 9, 0)
	r.oval(0x8a7c80, 1090, 348, 11, 11)
	r.oval(0x8a7c80, 1090, 384, 11, 11)
	r.box(0x8a7c80, 1078, 418, 24, 4, 0)
	r.box(0x8a7c80, 1078, 430, 24, 4, 0)
	r.box(0x8a8288, 814, 474, 58, 20, 0)
	r.oval(0xc0433c, 862, 482, 4, 4)
}
