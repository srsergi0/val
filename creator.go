//go:build !js

package main

import (
	"bytes"
	"crypto/subtle"
	_ "embed"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

//go:embed creator.html
var creatorPage []byte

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
