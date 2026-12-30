package main

import (
	"bytes"
	"image"
	"testing"
)

// Each room shows each feeling in its own way, and goes back to the very same picture when she calms down.
func TestRoomsFeel(t *testing.T) {
	for name, furnish := range map[string]func(*room){"val": roomVal, "cora": roomCora, "nela": roomNela, "vera": roomVera, "mora": roomMora, "noa": roomNoa} {
		r := newRoom(furnish)
		b := newBrush(standingWide, screenHigh)
		still := func() []byte {
			r.refresh()
			out := image.NewRGBA(image.Rect(0, 0, standingWide, screenHigh))
			r.draw(b, out, matrix{1, 0, 0, 1, 0, 0}, nil)
			return out.Pix
		}
		calm := still()
		seen := map[string]string{}
		for _, face := range []string{"alegre", "triste", "enojada", "asustada", "enamorada", "sorprendido", "pensando", "dormida", "picara"} {
			for range 240 {
				r.feel(face, "", 0)
			}
			felt := still()
			if bytes.Equal(felt, calm) {
				t.Errorf("%s: nothing happens with %s", name, face)
			}
			if other, is := seen[string(felt)]; is {
				t.Errorf("%s: %s is as %s", name, face, other)
			}
			seen[string(felt)] = face
			for range 600 {
				r.feel("neutral", "", 0)
			}
			if !bytes.Equal(still(), calm) {
				t.Errorf("%s: it does not calm down after %s", name, face)
			}
			r.feel("neutral", "", 0)
			if r.stale {
				t.Errorf("%s: it works when nothing is felt", name)
			}
		}
	}
}
