package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"syscall/js"
	"time"
)

// In a browser there is no input or output: the page (web/index.html) calls valTell with each line it would have
// written to "run", valPick with the name of a character, and valDraw to have the picture of this moment.
// valAbout gives what "describe" says of a character. To have several faces at once, the last argument of valTell, valPick
// and valDraw says which one, by any name; without it, it is the first. valPick makes it and valDrop forgets it.
// With "-horizontal" as an argument it draws for a webcam. TinyGo gives no arguments: there, set valHorizontal = true before.
func main() {
	if slices.Contains(os.Args, "-horizontal") || js.Global().Get("valHorizontal").Truthy() {
		screenWide = lyingWide
	}
	s, err := newShow(nil, time.Now())
	if err != nil {
		panic(err)
	}
	shows := map[string]*show{"": s}
	which := func(args []js.Value, last int) string {
		if len(args) > last {
			return args[last].String()
		}
		return ""
	}
	js.Global().Set("valTell", js.FuncOf(func(_ js.Value, args []js.Value) any {
		var m message
		if err := json.Unmarshal([]byte(args[0].String()), &m); err != nil {
			return err.Error()
		}
		s := shows[which(args, 1)]
		if s == nil {
			return "no such face"
		}
		s.hear(m, time.Now())
		return nil
	}))
	js.Global().Set("valPick", js.FuncOf(func(_ js.Value, args []js.Value) any {
		custom, ok := characters[args[0].String()]
		if !ok {
			return "unknown character"
		}
		picked, err := newShow(custom, time.Now())
		if err != nil {
			return err.Error()
		}
		shows[which(args, 1)] = picked
		return nil
	}))
	js.Global().Set("valDrop", js.FuncOf(func(_ js.Value, args []js.Value) any {
		delete(shows, args[0].String())
		return nil
	}))
	js.Global().Set("valAbout", js.FuncOf(func(_ js.Value, args []js.Value) any {
		var about strings.Builder
		if err := describe(characters[args[0].String()], &about); err != nil {
			return err.Error()
		}
		return about.String()
	}))
	js.Global().Set("valDraw", js.FuncOf(func(_ js.Value, args []js.Value) any {
		s := shows[which(args, 1)]
		if s == nil {
			return "no such face"
		}
		if err := s.picture(time.Now()); err != nil {
			return err.Error()
		}
		js.CopyBytesToJS(args[0], s.screen().Pix)
		return nil
	}))
	js.Global().Call("valReady")
	select {}
}
