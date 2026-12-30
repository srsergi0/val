package main

import (
	"image"
	"math"
)

// blocks is the style of old consoles: the same solids as triangles, in a small picture that is then enlarged. With a
// palette it is an 8-bit one: a few flat colours, and lines where one thing covers another. Without it, it is the first
// PlayStation: corners on whole pixels, light from corner to corner, 15-bit colours with dither, and the face painted
// on a small texture.
type blocks struct {
	wide, high, scale int
	palette           []tint
	corners           int // the most that a solid has along each side
	sides             int // of an arm
	small, frame      *image.RGBA
	deep              []float32
	owner             []int   // what is at each pixel, as a place in things
	things            []paint // drawn so far in this picture; the first one is the wall
	layer             float32 // what is in a later one covers all that was before
	project           func(vec) (x, y, far float64)
	zoom              float64
	paper             *pen // the texture of the face
	grain             [grainSize * grainSize]float32

	world  []vec
	seen   [][3]float32
	light  []float32
	uv     [][2]float32
	places []vec
}

const (
	grainSize = 32
	paperSize = 80
	facing    = .4 // nearer than this to the lens, nothing is drawn
)

var blockSun = vec{-.45, .55, .70}

func newBlocks(scale, corners, sides int, palette []tint) *blocks {
	b := &blocks{wide: screenWide / scale, high: screenHigh / scale, scale: scale, corners: corners, sides: sides, palette: palette, paper: newPen(paperSize, paperSize)}
	b.small, b.frame = image.NewRGBA(image.Rect(0, 0, b.wide, b.high)), image.NewRGBA(image.Rect(0, 0, screenWide, screenHigh))
	b.deep, b.owner = make([]float32, b.wide*b.high), make([]int, b.wide*b.high)
	for i := range b.grain { // threads: they change across, and hardly along
		x, y := float64(i%grainSize), float64(i/grainSize)
		b.grain[i] = float32(1 + .09*noise(1.1*x, 3) + .05*noise(.9*x+.35*y, 8))
	}
	return b
}

// paint is how a thing is coloured: a colour with light, and perhaps a picture on it.
type paint struct {
	base    tint
	shades  [3][3]byte // of the palette: dark, normal and lit
	line    [3]byte    // where something of the same colour covers it
	dark    bool
	joint   [3]float64 // where it has no line, because it comes out of what is behind: a place and how far around
	low     float32    // the light where the sun does not come, and what the sun adds
	more    float32
	texture *image.RGBA
	threads bool
}

func (b *blocks) nearest(c tint) [3]byte {
	best, least := c, math.Inf(1)
	for _, p := range b.palette {
		if d := vec(p).sub(vec(c)); d.dot(d) < least {
			best, least = p, d.dot(d)
		}
	}
	return best.bytes()
}

func brightness(c tint) float64 { return .3*c[0] + .59*c[1] + .11*c[2] }

func (b *blocks) colour(c tint) paint {
	dark := brightness(c) < 90
	p := paint{base: c, low: .82, more: .24, threads: dark, dark: dark}
	if dark { // what is almost black needs more light to have a shape
		p.low, p.more = .75, 1.15
	}
	if b.palette != nil {
		p.shades = [3][3]byte{b.nearest(c.mix(rgb(0x8c3f4c), .32)), b.nearest(c), b.nearest(c.mix(rgb(0xfff4e8), .5))}
		p.line = p.shades[0]
		if dark {
			p.shades[0], p.shades[2] = b.nearest(c.mix(tint{}, .45)), b.nearest(c.mix(rgb(0x7f8ec8), .28))
			p.line = b.nearest(c.mix(rgb(0x7f8ec8), .55))
		}
	}
	return p
}

func (b *blocks) begin(project func(vec) (x, y, far float64), zoom float64, wall tint, _ actView) {
	b.project, b.zoom, b.things, b.layer = project, zoom/float64(b.scale), append(b.things[:0], paint{}), 0
	low, high := wall.mix(rgb(0x6f7fa8), .42), wall.mix(rgb(0xb9c6e6), .25)
	plain := b.nearest(wall.mix(low, .5))
	for y := range b.high {
		t := float64(y) / float64(b.high)
		c := high.mix(low, t)
		for x := range b.wide {
			i := y*b.wide + x
			b.deep[i], b.owner[i] = 1e9, 0
			pixel := b.small.Pix[4*i:][:4]
			pixel[3] = 255
			if b.palette != nil {
				copy(pixel, plain[:])
				continue
			}
			d := dither[y&3<<2|x&3]
			for k := range 3 {
				pixel[k] = byte(max(0, min(255, int32(c[k])+d)) & 248)
			}
		}
	}
}

// cover starts what goes over all that was drawn before.
func (b *blocks) cover() {
	b.layer++
	b.world, b.seen, b.light, b.uv = b.world[:0], b.seen[:0], b.light[:0], b.uv[:0]
}

func (b *blocks) corner(p vec, light float64, u, v float64) {
	x, y, far := b.project(p)
	x, y = float64(b.wide)/2+x*b.zoom, float64(b.high)/2-y*b.zoom
	if b.palette == nil {
		x, y = math.Round(x), math.Round(y)
	}
	b.seen = append(b.seen, [3]float32{float32(x), float32(y), float32(far)})
	b.light = append(b.light, float32(light))
	b.uv = append(b.uv, [2]float32{float32(u), float32(v)})
}

// grid draws a surface of rows and columns. way is 1 for its outer face and -1 for the inner one.
func (b *blocks) grid(rows, cols int, at func(row, col int) vec, uv func(row, col int) (u, v float64), way float64, with paint) {
	b.things = append(b.things, with)
	first := len(b.seen)
	b.world = b.world[:0]
	for i := range rows * cols {
		b.world = append(b.world, at(i/cols, i%cols))
	}
	for i, p := range b.world {
		row, col := i/cols, i%cols
		get := func(row, col int) vec { return b.world[row*cols+col] }
		across := get(row, min(cols-1, col+1)).sub(get(row, max(0, col-1)))
		if vec(get(row, 0)).sub(get(row, cols-1)).length() < 1e-6 && (col == 0 || col == cols-1) { // it goes all around
			across = get(row, 1).sub(get(row, cols-2))
		}
		along := get(min(rows-1, row+1), col).sub(get(max(0, row-1), col))
		normal := across.cross(along).times(-way).unit(vec{0, 1, 0})
		u, v := uv(row, col)
		b.corner(p, max(0, normal.dot(blockSun)), u, v)
	}
	for row := range rows - 1 {
		for col := range cols - 1 {
			i := first + row*cols + col
			b.triangle(i, i+1, i+cols, way > 0, &with)
			b.triangle(i+1, i+cols+1, i+cols, way > 0, &with)
		}
	}
}

// fewer chooses which rows or columns of a solid are used, always with the first and the last.
func fewer(n, most int) func(i int) int {
	return func(i int) int { return (i*(n-1) + (most-1)/2) / (most - 1) }
}

func (b *blocks) sheet(m *sheet, at func(vec) vec, way float64, with paint, uv func(p vec, row, col float64) (u, v float64)) {
	rows, cols := min(m.rows, b.corners), min(m.cols, b.corners)
	row, col := fewer(m.rows, rows), fewer(m.cols, cols)
	place := func(r, c int) vec { return m.points[row(r)*m.cols+col(c)] }
	b.grid(rows, cols, func(r, c int) vec { return at(place(r, c)) }, func(r, c int) (float64, float64) {
		return uv(place(r, c), float64(r)/float64(rows-1), float64(c)/float64(cols-1))
	}, way, with)
}

func threads(_ vec, row, col float64) (u, v float64) { return 3 * grainSize * col, grainSize * row }

func (b *blocks) solid(m *sheet, at func(vec) vec, c tint, inside bool) {
	b.cover()
	way, with := 1.0, b.colour(c)
	if inside {
		way, with.low, with.more = -1, .7*with.low, 0
	}
	b.sheet(m, at, way, with, threads)
}

func (b *blocks) hem(*sheet, int, func(vec) vec, tint) {} // the light and the lines already tell one from the other

func (b *blocks) ball(at vec, r float64, c tint) {
	b.cover()
	rows, cols := min(9, b.corners/2+1), min(13, b.corners)
	b.grid(rows, cols, func(row, col int) vec {
		sin, cos := math.Sincos(math.Pi * float64(row) / float64(rows-1))
		s, k := math.Sincos(2 * math.Pi * float64(col) / float64(cols-1))
		return at.add(vec{r * sin * s, r * cos, r * sin * k})
	}, func(int, int) (float64, float64) { return 0, 0 }, 1, b.colour(c))
}

func (b *blocks) limb(line []vec, radius []float64, c, _ tint) {
	b.cover()
	few := min(len(line), max(6, b.corners/2))
	pick := fewer(len(line), few)
	b.places = b.places[:0]
	var thick []float64
	for i := range few {
		b.places, thick = append(b.places, line[pick(i)]), append(thick, radius[pick(i)])
	}
	last, with := b.places[few-1], b.colour(c)
	x, y, far := b.project(line[0])
	with.joint = [3]float64{float64(b.wide)/2 + x*b.zoom, float64(b.high)/2 - y*b.zoom, 1.7 * radius[0] * b.zoom / max(facing, far)}
	b.tube(append(b.places, last.add(last.sub(b.places[few-2]).unit(vec{}).times(.01))), append(thick, .01), 1, vec{1, 0, .3}, b.sides, with)
}

// tube has at each place one radius along wide, and a part of it on the other side.
func (b *blocks) tube(line []vec, radius []float64, thin float64, wide vec, sides int, with paint) {
	var across, other [16]vec
	for i := range line {
		way := line[min(i+1, len(line)-1)].sub(line[max(0, i-1)]).unit(vec{0, 1, 0})
		wide = wide.sub(way.times(wide.dot(way))).unit(vec{0, 0, 1}) // carried along the line, it never spins
		across[i], other[i] = wide, way.cross(wide).times(thin)
	}
	b.grid(len(line), sides+1, func(row, col int) vec {
		sin, cos := math.Sincos(2 * math.Pi * float64(col) / float64(sides))
		return line[row].add(across[row].times(cos).add(other[row].times(sin)).times(radius[row]))
	}, func(row, col int) (float64, float64) {
		return threads(vec{}, float64(row)/float64(len(line)-1), float64(col)/float64(sides))
	}, 1, with)
}

func (b *blocks) hand(n *actor, at func(vec) vec, colours handInk) {
	project := b.project
	b.project = func(p vec) (x, y, far float64) { return project(at(p)) }
	defer func() { b.project = project }()
	h, fingers := n.freeHand()
	_, elbow, wrist := n.joints(&n.held)
	fore := wrist.sub(elbow).unit(vec{0, -1, 0})
	skin := b.colour(tintOf(colours.skin))
	b.cover()
	b.tube([]vec{wrist.sub(fore.times(.10)), h.at(-.04, 0, 0), h.at(.16, .02, 0), h.at(.45, 0, 0), h.at(.76, 0, 0), h.at(.94, .05, 0), h.at(1.02, .06, 0)},
		[]float64{.072, .074, .34 * h.long, .43 * h.long, .43 * h.long, .33 * h.long, .1 * h.long}, .40, h.side, 8, skin)
	for _, f := range fingers {
		from, to, thick := f.line[2], f.line[3], f.thick[3]
		way := to.sub(from).unit(h.along)
		b.tube(append(f.line[:], to.add(way.times(.7*thick))), append(f.thick[:], 0), 1, h.side, 6, skin)
		if f.folded > .6 || b.palette != nil {
			continue // the nail is against the palm, or smaller than a pixel
		}
		back, first := h.back(way), len(b.seen)
		side := back.cross(way)
		for _, c := range [4]vec{{.05, -.52, 1}, {.05, .52, 1}, {.60, -.50, .90}, {.60, .50, .90}} {
			b.corner(from.to(to, .35+c[0]).add(side.times(c[1]*thick)).add(back.times(c[2]*thick)), .7, 0, 0)
		}
		nail := b.colour(tintOf(colours.nail))
		for _, front := range [2]bool{true, false} {
			b.triangle(first, first+1, first+2, front, &nail)
			b.triangle(first+1, first+3, first+2, front, &nail)
		}
	}
}

func (b *blocks) head(h drawnHead) {
	b.cover()
	with := b.colour(h.skin)
	if b.palette != nil {
		b.sheet(h.front, h.at, 1, with, threads)
		h.dots(&dots{b, len(b.things) - 1, h.at})
		return
	}
	// The face is painted from the front, and the solid wears it.
	low, high := h.front.points[0], h.front.points[0]
	for _, p := range h.front.points {
		for k := range p {
			low[k], high[k] = min(low[k], p[k]), max(high[k], p[k])
		}
	}
	size := paperSize / max(high[0]-low[0], high[1]-low[1])
	place := func(p vec, _, _ float64) (u, v float64) { return (p[0] - low[0]) * size, (high[1] - p[1]) * size }
	b.paper.begin(0)
	b.paper.shape([]point{{0, 0}, {paperSize, 0}, {paperSize, paperSize}, {0, paperSize}})
	b.paper.paint(b.paper.frame, h.skin.bytes())
	h.lines(b.paper, func(p vec) (point, float64) { u, v := place(p, 0, 0); return point{u, v}, size })
	with.texture = b.paper.frame
	b.sheet(h.front, h.at, 1, with, place)
	with.texture = nil
	b.sheet(h.nose, h.at, 1, with, threads)
}

// triangle paints one if it is seen from its front.
func (b *blocks) triangle(i, j, k int, front bool, with *paint) {
	p, q, r := b.seen[i], b.seen[j], b.seen[k]
	area := (q[0]-p[0])*(r[1]-p[1]) - (r[0]-p[0])*(q[1]-p[1])
	if area == 0 || area > 0 != front || p[2] < facing || q[2] < facing || r[2] < facing {
		return
	}
	left, right := max(0, int(min(p[0], q[0], r[0]))), min(b.wide-1, int(max(p[0], q[0], r[0])))
	top, bottom := max(0, int(min(p[1], q[1], r[1]))), min(b.high-1, int(max(p[1], q[1], r[1])))
	// How each number changes with one pixel to the right (x) and down (y), from the first corner.
	type slope struct{ at, x, y float32 }
	qx, qy, rx, ry := (r[1]-p[1])/area, (p[0]-r[0])/area, (p[1]-q[1])/area, (q[0]-p[0])/area
	plane := func(p0, q0, r0 float32) slope {
		return slope{p0, (q0-p0)*qx + (r0-p0)*rx, (q0-p0)*qy + (r0-p0)*ry}
	}
	far, light := plane(p[2], q[2], r[2]), plane(b.light[i], b.light[j], b.light[k])
	u, v := plane(b.uv[i][0], b.uv[j][0], b.uv[k][0]), plane(b.uv[i][1], b.uv[j][1], b.uv[k][1])
	cover := -10 * b.layer // layers are never compared with each other: the last one is always nearer
	base := [3]float32{float32(with.base[0]), float32(with.base[1]), float32(with.base[2])}
	const almost = -1e-4 // an edge belongs to both sides: no holes
	for y := top; y <= bottom; y++ {
		dx, dy := float32(left)-p[0], float32(y)-p[1]
		wq, wr := dx*qx+dy*qy, dx*rx+dy*ry
		for x := left; x <= right; x, wq, wr, dx = x+1, wq+qx, wr+rx, dx+1 {
			if wq < almost || wr < almost || wq+wr > 1-almost {
				continue
			}
			to := y*b.wide + x
			deep := far.at + far.x*dx + far.y*dy + cover
			if deep >= b.deep[to] {
				continue
			}
			b.deep[to], b.owner[to] = deep, len(b.things)-1
			sun, pixel := light.at+light.x*dx+light.y*dy, b.small.Pix[4*to:][:4]
			if b.palette != nil {
				// Between two shades there is a chequered band.
				sun += .025 * float32(1-2*((x+y)&1))
				shade := 1
				if with.more == 0 || sun < .13 {
					shade = 0
				} else if sun > .93 {
					shade = 2
				}
				copy(pixel, with.shades[shade][:])
				continue
			}
			l := with.low + with.more*sun
			tu, tv := int(u.at+u.x*dx+u.y*dy), int(v.at+v.x*dx+v.y*dy)
			colour := base
			if with.texture != nil {
				texel := with.texture.Pix[max(0, min(paperSize-1, tv))*with.texture.Stride+4*max(0, min(paperSize-1, tu)):][:3]
				colour = [3]float32{float32(texel[0]), float32(texel[1]), float32(texel[2])}
			} else if with.threads {
				l *= b.grain[tv&(grainSize-1)*grainSize+tu&(grainSize-1)]
			}
			d := dither[y&3<<2|x&3]
			for c := range 3 {
				pixel[c] = byte(max(0, min(255, int32(colour[c]*l)+d)) & 248)
			}
		}
	}
}

func (b *blocks) screen() *image.RGBA { return b.frame }

func (b *blocks) end() {
	if b.palette != nil {
		b.lines()
	}
	for y := range b.high { // each pixel is a square of them
		from, first := b.small.Pix[y*b.small.Stride:][:4*b.wide], y*b.scale*b.frame.Stride
		row := b.frame.Pix[first:][:b.frame.Stride]
		for x := range b.wide {
			for k := range b.scale {
				copy(row[4*(x*b.scale+k):], from[4*x:4*x+4])
			}
		}
		for k := 1; k < b.scale; k++ {
			copy(b.frame.Pix[first+k*b.frame.Stride:], row)
		}
	}
}

// lines tells one thing from another of the same colour: the one behind gets a line along the border.
func (b *blocks) lines() {
	for y := range b.high {
		for x := range b.wide {
			i := y*b.wide + x
			for _, j := range [2]int{i + 1, i + b.wide} {
				if j == i+1 && x == b.wide-1 || j >= len(b.owner) || b.owner[i] == b.owner[j] || b.owner[i] == 0 || b.owner[j] == 0 {
					continue
				}
				behind := i
				if b.deep[j] > b.deep[i] {
					behind = j
				}
				with, front := &b.things[b.owner[behind]], &b.things[b.owner[i+j-behind]]
				if with.dark == front.dark && math.Hypot(float64(x)-front.joint[0], float64(y)-front.joint[1]) >= front.joint[2] {
					copy(b.small.Pix[4*behind:], with.line[:])
				}
			}
		}
	}
}

// dots paints on a face, pixel by pixel.
type dots struct {
	b    *blocks
	face int
	at   func(vec) vec
}

// place tells which pixel a place of the face falls on.
func (d *dots) place(p vec) (x, y float64) {
	x, y, _ = d.b.project(d.at(p))
	return float64(d.b.wide)/2 + x*d.b.zoom, float64(d.b.high)/2 - y*d.b.zoom
}

// put paints one, if there is face there.
func (d *dots) put(x, y int, colour [3]byte) {
	b := d.b
	if x >= 0 && y >= 0 && x < b.wide && y < b.high && b.owner[y*b.wide+x] == d.face {
		copy(b.small.Pix[4*(y*b.wide+x):], colour[:])
	}
}

// stamp paints a small drawing with its middle at a place. A mirrored one looks to the other side, and a narrow one,
// for what is seen from a side, has one column less.
func (d *dots) stamp(x, y float64, rows []string, mirrored, narrow bool, colours map[byte][3]byte) {
	wide := len(rows[0])
	skip := -1
	if narrow && wide > 2 {
		skip = wide / 2
		wide--
	}
	left, top := int(math.Round(x-float64(wide)/2)), int(math.Round(y-float64(len(rows))/2))
	for j, row := range rows {
		i := 0
		for k := range len(row) {
			if k == skip {
				continue
			}
			at := i
			if mirrored {
				at = wide - 1 - i
			}
			if c, ok := colours[row[k]]; ok {
				d.put(left+at, top+j, c)
			}
			i++
		}
	}
}
