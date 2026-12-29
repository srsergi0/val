//go:build !js

// Val is an animated character that speaks: it takes the voice of a call and draws, in real time, who says it.
// It knows nothing about calls. Whoever runs one starts this program and talks to it as README.md explains.
package main

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const videoFPS = 24

// run draws until in ends, and writes each picture to out as raw yuv420p.
func run(custom *avatarCustom, in io.Reader, out io.Writer) error {
	s, err := newShow(custom, time.Now())
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		lines := json.NewDecoder(bufio.NewReader(in))
		for {
			var m message
			if err := lines.Decode(&m); err == io.EOF {
				done <- nil
				return
			} else if err != nil {
				done <- fmt.Errorf("wrong message: %w", err)
				return
			}
			s.hear(m, time.Now())
		}
	}()
	picture := make([]byte, len(s.screen().Pix)*3/8)
	tick := time.NewTicker(time.Second / videoFPS)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-tick.C:
		}
		if err := s.picture(time.Now()); err != nil {
			return err
		}
		yuv420(s.screen(), picture)
		if _, err := out.Write(picture); err != nil {
			return err
		}
	}
}

// describe is what whoever runs the call needs to know before it starts.
func describe(custom *avatarCustom, out io.Writer) error {
	about := map[string]any{"faces": faces, "poses": poses}
	if custom != nil {
		about["voice"], about["instructions"] = custom.Voice, custom.instructions()
	}
	return json.NewEncoder(out).Encode(about)
}

func main() {
	folder, _ := os.UserConfigDir()
	path := flag.String("character", filepath.Join(folder, "val", "avatar.json"), "val, cora, noa, sumi, nela, nela-psx, nela-8bits, vera or the file of your own; without it, Val")
	port := flag.Int("port", 0, "of the creator; 0 takes a free one")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: val [-character name or file] describe | run | creator | design\nSee README.md.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if err := start(flag.Arg(0), *path, *port); err != nil {
		fmt.Fprintln(os.Stderr, "val:", err)
		os.Exit(1)
	}
}

func start(command, path string, port int) error {
	custom, included := characters[path]
	if command == "creator" {
		if included {
			return fmt.Errorf("%s comes with the program and cannot be changed: give the file of your own", path)
		}
		listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			return err
		}
		token := rand.Text()
		fmt.Printf("Open http://%s/creator#%s\nThe character is saved in %s\n", listener.Addr(), token, path)
		return http.Serve(listener, creator(path, token))
	}
	if command == "design" {
		if path != "vera" {
			return fmt.Errorf("only vera has a sheet of her design")
		}
		sheet, err := veraDesign()
		if err != nil {
			return err
		}
		return png.Encode(os.Stdout, sheet)
	}
	if command != "describe" && command != "run" {
		flag.Usage()
		os.Exit(2)
	}
	if !included {
		var err error
		if custom, err = readAvatar(path); err != nil {
			fmt.Fprintf(os.Stderr, "val: %s cannot be used, showing Val: %v\n", path, err)
		}
	}
	if command == "describe" {
		return describe(custom, os.Stdout)
	}
	return run(custom, os.Stdin, os.Stdout)
}
