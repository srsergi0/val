package main

import (
	"encoding/json"
	"syscall/js"
	"time"
)

// In a browser there is no input or output: the page (web/index.html) calls valTell with each line it would have
// written to "run", valPick with the name of a character, and valDraw to have the picture of this moment.
func main() {
	s, err := newShow(nil, time.Now())
	if err != nil {
		panic(err)
	}
	js.Global().Set("valTell", js.FuncOf(func(_ js.Value, args []js.Value) any {
		var m message
		if err := json.Unmarshal([]byte(args[0].String()), &m); err != nil {
			return err.Error()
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
		s = picked
		return nil
	}))
	js.Global().Set("valDraw", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if err := s.picture(time.Now()); err != nil {
			return err.Error()
		}
		js.CopyBytesToJS(args[0], s.screen().Pix)
		return nil
	}))
	js.Global().Call("valReady")
	select {}
}
