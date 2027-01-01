//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/Conk999/Regex-Engine/internal/visual"
)

func main() {
	js.Global().Set("visualize", js.FuncOf(func(_ js.Value, args []js.Value) any {
		v, err := visual.Build(args[0].String(), args[1].String())
		if err != nil {
			return js.ValueOf(map[string]any{"error": err.Error()})
		}
		data, err := json.Marshal(v)
		if err != nil {
			return js.ValueOf(map[string]any{"error": err.Error()})
		}
		return js.Global().Get("JSON").Call("parse", string(data))
	}))
	js.Global().Call("postMessage", "ready")
	select {}
}
