package main

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"unicode/utf8"

	_ "embed"
)

// Anybody can have a character of their own: creator.html builds it, and it is kept in a file (see main.go).
// It only changes how the character looks: poses and movements always come from avatar_val.json.

//go:embed creator.html
var creatorPage []byte

const (
	maxAvatarBytes = 256 << 10
	maxAvatarParts = 400
)

type avatarCustom struct {
	Name   string  `json:"name"`
	Voice  string  `json:"voice"`  // Gemini voice; empty: the one of the call
	Manner string  `json:"manner"` // how it talks, for the voice AI
	Speed  float64 `json:"speed"`
	Energy float64 `json:"energy"`
	Lips   struct {
		Lip    string `json:"lip"`
		Inside string `json:"inside"`
		Tongue string `json:"tongue"`
		Teeth  string `json:"teeth"`
	} `json:"lips"`
	Parts []*avatarPart `json:"parts"`
	Bones map[string]struct {
		Scale *point `json:"scale"`
		Shift point  `json:"shift"`
	} `json:"bones"`
}

// readAvatar returns nil without an error when there is no such file.
func readAvatar(path string) (*avatarCustom, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return parseAvatar(data)
}

// parseAvatar also draws the character once, so that a wrong one is refused before any call.
func parseAvatar(data []byte) (*avatarCustom, error) {
	c := &avatarCustom{}
	if err := json.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("the character is not valid JSON: %w", err)
	}
	if utf8.RuneCountInString(c.Name) > 40 || len(c.Voice) > 40 || len(c.Manner) > 400 {
		return nil, errors.New("the character's name, voice or manner is too long")
	}
	a, err := newAvatar(avatarVal, c)
	if err != nil {
		return nil, err
	}
	a.draw()
	return c, nil
}

// apply dresses the base character.
func (c *avatarCustom) apply(rig *avatarRig) error {
	if len(c.Parts) == 0 || len(c.Parts) > maxAvatarParts {
		return fmt.Errorf("avatar: the character needs between 1 and %d parts", maxAvatarParts)
	}
	if c.Speed < .4 || c.Speed > 2 || c.Energy < .1 || c.Energy > 2 {
		return errors.New("avatar: speed or energy out of range")
	}
	for _, p := range c.Parts {
		if p == nil {
			return errors.New("avatar: empty part")
		}
		if _, ok := rig.Bones[p.In]; !ok && p.In != "screen" {
			return fmt.Errorf("avatar: a part hangs from the unknown bone %q", p.In)
		}
	}
	for name, change := range c.Bones {
		bone, ok := rig.Bones[name]
		if !ok {
			return fmt.Errorf("avatar: unknown bone %q", name)
		}
		if change.Scale != nil {
			bone.scale = *change.Scale
		}
		bone.shift = change.Shift
		for k := range bone.scale {
			if bone.scale[k] < .3 || bone.scale[k] > 3 || bone.shift[k] < -500 || bone.shift[k] > 500 {
				return fmt.Errorf("avatar: the size or place of %q is out of range", name)
			}
		}
		rig.Bones[name] = bone
	}
	rig.Parts, rig.speed, rig.energy = c.Parts, c.Speed, c.Energy
	rig.Lips.Lip, rig.Lips.Inside, rig.Lips.Tongue, rig.Lips.Teeth = c.Lips.Lip, c.Lips.Inside, c.Lips.Tongue, c.Lips.Teeth
	return nil
}

// instructions tells the voice AI who it looks like and how that character talks.
func (c *avatarCustom) instructions() string {
	text := ""
	if c.Name != "" {
		text += fmt.Sprintf("\n\nIn video calls you appear as a drawn character called %q: use that name for yourself only if you were given no other.", c.Name)
	}
	if c.Manner != "" {
		text += "\n\nYour way of talking: " + c.Manner + ". Keep to it without exaggerating, and always do what the call is for."
	}
	return text
}

// creator serves the page that makes the character. It opens without a token; reading and saving the character needs
// it, and the page takes it from its own address, after the #.
func creator(path, token string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /creator", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		_, _ = w.Write(bytes.Replace(creatorPage, []byte("/*VAL*/null"), avatarVal, 1))
	})
	mux.HandleFunc("/api/avatar", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.Method {
		case http.MethodGet:
			data, err := os.ReadFile(path)
			if os.IsNotExist(err) {
				data = []byte("{}")
			} else if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
		case http.MethodPost:
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAvatarBytes))
			if err == nil {
				_, err = parseAvatar(data)
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			// Replace it in one step: a call may be reading it.
			err = os.MkdirAll(filepath.Dir(path), 0o700)
			if err == nil {
				err = os.WriteFile(path+".tmp", data, 0o600)
			}
			if err == nil {
				err = os.Rename(path+".tmp", path)
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	return mux
}
