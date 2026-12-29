package main

import (
	_ "embed"
	"math"
)

// The characters that come with the program. They share the engine, the poses and the movements: a look is the shape and
// the colours of one, and its file has what it changes of avatar_val.json, above all the face.

//go:embed avatar_cora.json
var avatarCora []byte

type look struct {
	face []byte // what it changes of avatar_val.json
	zoom float64

	// What goes behind or on a side is darker, which is all the shading there is.
	skinTint, skinSide, neckTint, noseTint, handTint, handLine tint
	hairTint, hairSide, hairBack                               tint
	clothTint, clothLine, clothNear, clothInner, collarTint    tint
	hatTint, hatBand, hatRib, goldTint, goldLine               tint

	headWide, jaw float64
	boxy          [3]float64 // the squareness of the head: from the front, from the side and from above
	reach         float64    // to each side of its middle, what must fit in the picture
	noseAt, nose  vec
	torso         [][3]float64
	collar        [][3]float64

	hairRows  []float64
	hairLoose int        // the first row that moves
	edge      [3]float64 // where the hair starts, how much it opens below, and where it ends, in degrees
	hem       [][2]float64
	hairAt    func(degrees, y float64) vec

	dressed bool // with hat, label and trousers; without them, all its clothes are one piece
}

var lookVal = &look{
	zoom:     .32,
	skinTint: rgb(0xfcbc9e), skinSide: rgb(0xf5a88b), neckTint: rgb(0xe99a80), noseTint: rgb(0xee8377), handTint: rgb(0xf9b498), handLine: rgb(0xe08f75),
	hairTint: rgb(0xe65c2a), hairSide: rgb(0xd65222), hairBack: rgb(0xb8431b),
	clothTint: rgb(0x1f3f7c), clothLine: rgb(0x162d60), clothNear: rgb(0x264a8d), clothInner: rgb(0x12244d), collarTint: rgb(0x19346b),
	collar:  [][3]float64{{932, 98, 92}, {938, 104, 98}, {1006, 107, 101}, {1022, 100, 94}},
	hatTint: rgb(0x2a9180), hatBand: rgb(0x1d7667), hatRib: rgb(0x17604f), goldTint: rgb(0xdc9826), goldLine: rgb(0xb87b22),
	headWide: 296, jaw: .035, boxy: [3]float64{5, 6, 4.5}, reach: 290, noseAt: vec{561, 672, 0}, nose: vec{38, 52, 34},
	torso:    [][3]float64{{1000, 66, 50}, {1004, 96, 72}, {1012, 122, 84}, {1030, 142, 94}, {1060, 156, 101}, {1100, 161, 104}, {1290, 162, 106}, {1330, 158, 104}, {1348, 144, 96}},
	hairRows: []float64{172, 176, 192, 222, 268, 328, 400, 470, 540, 610, 680, 750, 820, 890, 950, 1004}, hairLoose: 7,
	edge: [3]float64{-24, 20, -250},
	hem:  [][2]float64{{-24, 296}, {-21, 352}, {-16, 392}, {-9, 420}, {0, 437}, {12, 445}, {28, 449}, {44, 453}, {58, 458}, {74, 466}, {84, 471}},
	hairAt: func(degrees, y float64) vec {
		k := 1 + .2*(y-480)/540
		if y < 480 {
			k = rounded((480-y)/309, 2.7)
		}
		dx, dz := around(degrees, 346*k+.01, 290*k+.01, 4)
		return vec{506 + dx + (y-300)*-.02, y, dz - 6}
	},
	dressed: true,
}

// Cora's hair is a speech balloon: round, with a point.
var lookCora = &look{
	face: avatarCora, zoom: .32,
	skinTint: rgb(0xfcbc9e), skinSide: rgb(0xf5a88b), neckTint: rgb(0xe99a80), noseTint: rgb(0xee8377), handTint: rgb(0xf9b498), handLine: rgb(0xe08f75),
	hairTint: rgb(0xf0452c), hairSide: rgb(0xe03c25), hairBack: rgb(0xd23520),
	clothTint: rgb(0x6a1236), clothLine: rgb(0x5a0e2d), clothNear: rgb(0x7a1842), clothInner: rgb(0x5a0e2d), collarTint: rgb(0x600f30),
	collar:   [][3]float64{{932, 98, 92}, {938, 104, 98}, {1006, 107, 101}, {1022, 100, 94}},
	headWide: 296, jaw: .05, boxy: [3]float64{3.4, 4, 3.4}, reach: 345, noseAt: vec{561, 672, 0}, nose: vec{38, 52, 34},
	torso:    [][3]float64{{1000, 66, 50}, {1004, 92, 72}, {1012, 114, 84}, {1030, 132, 94}, {1060, 146, 101}, {1100, 155, 104}, {1290, 188, 118}, {1500, 214, 126}, {1900, 240, 130}},
	hairRows: []float64{61, 65, 77, 97, 125, 162, 206, 258, 316, 378, 442, 505, 565, 625, 682, 735, 783, 825, 860, 888}, hairLoose: 11,
	edge: [3]float64{-26, 6, -262},
	hem:  [][2]float64{{-38, 760}, {-28, 660}, {-17, 560}, {-6, 490}, {5, 460}, {18, 440}, {32, 430}, {48, 430}, {62, 440}, {76, 462}, {92, 520}},
	hairAt: func(degrees, y float64) vec {
		k := max(.62, rounded((y-500)/450, 2.2))
		if y < 500 {
			k = rounded((500-y)/440, 2)
		}
		dx, dz := around(degrees, 392*k+.01, 318*k+.01, 2.6)
		point := math.Exp(-math.Pow((degrees+78)/19, 2)) * math.Pow(max(0, (y-690)/198), 1.5)
		behind := 62 * max(0, (-156-degrees)/106) * min(1, max(0, (y-300)/250)) // round also behind the ear
		return vec{520 + dx - 190*point + behind, y + 185*point, dz - 6 + 30*point}
	},
}

// characters by name. Val has nothing to change.
var characters = map[string]*avatarCustom{
	"val": nil,
	"cora": {Name: "Cora", Speed: .95, Energy: .9, look: lookCora,
		Manner: "calm and quick-witted, with dry humour and few words, but warm: when something matters or surprises you, let it show"},
	"noa": {Name: "Noa", other: func() (character, error) { return newNoa() },
		Manner: "a woman of 25, sly and unhurried, who had already guessed what you were going to ask: short sentences, teasing but loyal, and serious as soon as it matters"},
	"sumi": {Name: "Sumi", other: func() (character, error) { return newSumi() },
		Manner: "a woman of 25, deadpan and laconic: few words, dry jokes said with a straight face, and a tenderness that slips out when it matters"},
	"vera": {Name: "Vera", other: func() (character, error) { return newVera() },
		Manner: "an executive secretary of 28 who has everything under control: warm and clear, she gets to the point, repeats names, dates and amounts to make sure, always says what happens next, and has a light touch of humour"},
	"nela":       nelaIn(func() canvas { return newFlat() }, 5),
	"nela-psx":   nelaIn(func() canvas { return newBlocks(2, 10, 7, nil) }, actHold),
	"nela-8bits": nelaIn(func() canvas { return newBlocks(4, 26, 10, nelaPalette) }, 15),
}

// nelaIn is Nela in one of the styles: only the drawing and the rhythm of her poses change.
func nelaIn(style func() canvas, beat int) *avatarCustom {
	return &avatarCustom{Name: "Nela", other: func() (character, error) { return newNela(style(), beat) },
		Manner: "a born listener, as her ears say: serene and curious, she repeats in few words what matters of what she heard, asks one good question at a time, and is amused by small things"}
}
