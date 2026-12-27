package main

import (
	"bytes"
	"maps"
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCustomAvatar(t *testing.T) {
	data, err := os.ReadFile("testdata/avatar.json") // made by creator.html
	if err != nil {
		t.Fatal(err)
	}
	custom, err := parseAvatar(data)
	if err != nil {
		t.Fatal(err)
	}
	frames := [2][]byte{}
	for i, look := range []*avatarCustom{nil, custom} {
		a, err := newAvatar(avatarVal, look)
		if err != nil {
			t.Fatal(err)
		}
		for _, face := range slices.Sorted(maps.Keys(faces)) { // it knows every face of the base character
			for range 60 {
				if err := a.advance(face, "", true, mouthSound{level: 1}); err != nil {
					t.Fatal(err)
				}
			}
			a.draw()
		}
		frames[i] = a.frame.Pix
	}
	if bytes.Equal(frames[0], frames[1]) {
		t.Fatal("the custom character looks like the default one")
	}
	for name, bad := range map[string]string{
		"not JSON":     "{",
		"empty":        "{}",
		"unknown bone": strings.Replace(string(data), `"in":"hip"`, `"in":"tail"`, 1),
		"bad colour":   strings.Replace(string(data), `"fill":"#`, `"fill":"red`, 1),
		"huge":         strings.Replace(string(data), `"scale":[`, `"scale":[99`, 1),
		"limb":         strings.Replace(string(data), `"limb":["armR"`, `"limb":["tail"`, 1),
		"limb skin":    strings.Replace(string(data), `"skin":[[`, `"skin":[[9`, 1),
		"bad path":     strings.Replace(string(data), `"d":"M`, `"d":"A`, 1),
	} {
		if _, err := parseAvatar([]byte(bad)); err == nil {
			t.Errorf("%s: it must be refused", name)
		}
	}
	if custom, err := readAvatar(filepath.Join(t.TempDir(), "avatar.json")); custom != nil || err != nil {
		t.Fatalf("without a file there is no character: %v %v", custom, err)
	}
}

// The arm keeps its shape in one piece however the elbow turns, also straight, folded flat or without length.
func TestLimbBends(t *testing.T) {
	sleeve := &avatarPart{Skin: [][3]float64{{0, -50, 50}, {1, -40, 40}}}
	for degrees := -180; degrees <= 180; degrees += 5 {
		sin, cos := math.Sincos(float64(degrees) * math.Pi / 180)
		area := 0.
		for _, s := range sleeve.bend([3]point{{0, 0}, {0, 100}, {100 * sin, 100 + 100*cos}}, 1) {
			twice := (s[1][0]-s[0][0])*(s[2][1]-s[0][1]) - (s[1][1]-s[0][1])*(s[2][0]-s[0][0])
			if !(twice >= 0) { // also catches NaN
				t.Fatalf("%d degrees: a piece is turned over: %v", degrees, s)
			}
			area += twice / 2
			for _, q := range s {
				if math.Hypot(q[0], q[1]-100) > 113 { // farther from the elbow than the ends of the limb
					t.Fatalf("%d degrees: a piece sticks out at %v", degrees, q)
				}
			}
		}
		if area < 17000 || area > 31000 {
			t.Errorf("%d degrees: strange size %.0f", degrees, area)
		}
	}
}

// Changing pose never makes an arm spin more than half a turn.
func TestArmsTakeTheShortWay(t *testing.T) {
	a, err := newAvatar(avatarVal, nil)
	if err != nil {
		t.Fatal(err)
	}
	for from := range a.Bodies {
		for to := range a.Bodies {
			for _, name := range []string{from, to} {
				if err := a.advance("neutral", name, false, mouthSound{}); err != nil {
					t.Fatal(err)
				}
			}
			for _, bone := range []string{"armR", "armL", "foreR", "foreL"} {
				if d := math.Abs(a.body.to.bones[bone].v[turn] - a.body.from.bones[bone].v[turn]); d > 180 {
					t.Errorf("%s to %s: %s turns %.0f degrees", from, to, bone, d)
				}
			}
		}
	}
}

func TestAvatarAPI(t *testing.T) {
	data, err := os.ReadFile("testdata/avatar.json")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "new", "avatar.json")
	handler := creator(path, "secret")
	do := func(method, page, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, page, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	if w := do("GET", "/creator", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"bones"`) || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("creator page: %d", w.Code)
	}
	for _, method := range []string{"GET", "POST"} {
		if w := do(method, "/api/avatar", "", string(data)); w.Code != 401 {
			t.Fatalf("%s without a token: %d", method, w.Code)
		}
	}
	if w := do("POST", "/creator", "", ""); w.Code != 405 {
		t.Fatalf("only the page itself is open: %d", w.Code)
	}
	if w := do("POST", "/api/avatar", "secret", "{}"); w.Code != 400 {
		t.Fatalf("wrong character: %d", w.Code)
	}
	if w := do("GET", "/api/avatar", "secret", ""); w.Body.String() != "{}" {
		t.Fatalf("nothing was saved yet: %s", w.Body)
	}
	if w := do("POST", "/api/avatar", "secret", string(data)); w.Code != 204 {
		t.Fatalf("save: %d %s", w.Code, w.Body)
	}
	if w := do("GET", "/api/avatar", "secret", ""); w.Body.String() != string(data) {
		t.Fatal("it does not return what was saved")
	}
	if custom, err := readAvatar(path); err != nil || custom == nil {
		t.Fatalf("calls cannot read it: %v", err)
	}
}
