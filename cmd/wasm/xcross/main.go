//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/timohahaa/rubiks-go/internal/trainer/xcross"
	"github.com/timohahaa/rubiks-go/pkg/cube"
)

var trainer *xcross.Trainer

type scrambleJSON struct {
	Display  string `json:"display"`  // human-readable (rotated frame, with rotation prefix)
	RawMoves string `json:"rawMoves"` // WCA-frame moves for Solve round-trip
	Slot     int    `json:"slot"`
	SlotName string `json:"slotName"`
	Rotation int    `json:"rotation"`
	Facelets string `json:"facelets"`
}

func initTrainer(_ js.Value, args []js.Value) any {
	if len(args) < 1 {
		return errorResult("initTrainer requires an options object")
	}
	opts := args[0]

	var options []xcross.Option

	if slot := opts.Get("slot"); !slot.IsUndefined() && slot.Int() >= 0 {
		options = append(options, xcross.WithSlot(xcross.Slot(slot.Int())))
	}
	if rot := opts.Get("rotation"); !rot.IsUndefined() {
		options = append(options, xcross.WithRotation(xcross.Rotation(rot.Int())))
	}
	if minLen := opts.Get("minLength"); !minLen.IsUndefined() {
		options = append(options, xcross.WithMinLength(minLen.Int()))
	}
	if maxLen := opts.Get("maxLength"); !maxLen.IsUndefined() {
		options = append(options, xcross.WithMaxLength(maxLen.Int()))
	}
	if maxSol := opts.Get("maxSolutions"); !maxSol.IsUndefined() {
		options = append(options, xcross.WithMaxSolutions(maxSol.Int()))
	}

	t, err := xcross.New(options...)
	if err != nil {
		return errorResult(err.Error())
	}
	trainer = t
	return successResult("ok")
}

func generateScramble(_ js.Value, _ []js.Value) any {
	if trainer == nil {
		return errorResult("trainer not initialized — call initTrainer first")
	}

	scr, err := trainer.GenerateScramble()
	if err != nil {
		return errorResult(err.Error())
	}

	fc := scr.RotatedFaceCube()

	rawParts := make([]string, len(scr.Moves))
	for i, m := range scr.Moves {
		rawParts[i] = m.String()
	}

	data := scrambleJSON{
		Display:  scr.String(),
		RawMoves: joinStrings(rawParts, " "),
		Slot:     int(scr.Slot),
		SlotName: scr.Slot.String(),
		Rotation: int(scr.Rotation),
		Facelets: fc.String(),
	}

	b, _ := json.Marshal(data)
	return successResult(string(b))
}

func solve(_ js.Value, args []js.Value) any {
	if trainer == nil {
		return errorResult("trainer not initialized — call initTrainer first")
	}
	if len(args) < 1 {
		return errorResult("solve requires a scramble JSON string")
	}

	var raw scrambleJSON
	if err := json.Unmarshal([]byte(args[0].String()), &raw); err != nil {
		return errorResult("invalid scramble JSON: " + err.Error())
	}

	moves, err := parseMoves(raw.RawMoves)
	if err != nil {
		return errorResult("invalid scramble moves: " + err.Error())
	}

	scr := xcross.Scramble{
		Moves:    moves,
		Slot:     xcross.Slot(raw.Slot),
		Rotation: xcross.Rotation(raw.Rotation),
	}

	sols, err := trainer.Solve(scr)
	if err != nil {
		return errorResult(err.Error())
	}

	solStrs := make([]string, len(sols))
	for i, s := range sols {
		solStrs[i] = s.String()
	}

	b, _ := json.Marshal(solStrs)
	return successResult(string(b))
}

func parseMoves(s string) ([]cube.Move, error) {
	if s == "" {
		return nil, nil
	}
	tokens := splitMoves(s)
	moves := make([]cube.Move, 0, len(tokens))
	for _, tok := range tokens {
		m, ok := moveFromString(tok)
		if !ok {
			continue
		}
		moves = append(moves, m)
	}
	return moves, nil
}

func splitMoves(s string) []string {
	var tokens []string
	var cur []byte
	for i := range len(s) {
		if s[i] == ' ' {
			if len(cur) > 0 {
				tokens = append(tokens, string(cur))
				cur = cur[:0]
			}
		} else {
			cur = append(cur, s[i])
		}
	}
	if len(cur) > 0 {
		tokens = append(tokens, string(cur))
	}
	return tokens
}

var moveMap = map[string]cube.Move{
	"U": cube.MoveU1, "U2": cube.MoveU2, "U'": cube.MoveU3,
	"R": cube.MoveR1, "R2": cube.MoveR2, "R'": cube.MoveR3,
	"F": cube.MoveF1, "F2": cube.MoveF2, "F'": cube.MoveF3,
	"D": cube.MoveD1, "D2": cube.MoveD2, "D'": cube.MoveD3,
	"L": cube.MoveL1, "L2": cube.MoveL2, "L'": cube.MoveL3,
	"B": cube.MoveB1, "B2": cube.MoveB2, "B'": cube.MoveB3,
}

func moveFromString(s string) (cube.Move, bool) {
	m, ok := moveMap[s]
	return m, ok
}

func joinStrings(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for _, p := range parts[1:] {
		result += sep + p
	}
	return result
}

func successResult(data string) js.Value {
	obj := js.Global().Get("Object").New()
	obj.Set("ok", true)
	obj.Set("data", data)
	return obj
}

func errorResult(msg string) js.Value {
	obj := js.Global().Get("Object").New()
	obj.Set("ok", false)
	obj.Set("error", msg)
	return obj
}

func main() {
	js.Global().Set("initTrainer", js.FuncOf(initTrainer))
	js.Global().Set("generateScramble", js.FuncOf(generateScramble))
	js.Global().Set("solve", js.FuncOf(solve))

	// Block forever — standard Go WASM pattern.
	select {}
}
