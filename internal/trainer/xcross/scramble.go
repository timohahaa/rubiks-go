package xcross

import "github.com/timohahaa/rubiks-go/pkg/cube"

// Scramble holds a generated xcross scramble with its metadata.
type Scramble struct {
	Moves    []cube.Move   // full scramble (all 20 cubies)
	Solution cube.Solution // optimal xcross solution
	Slot     Slot          // which slot was solved
	Rotation Rotation      // rotation prefix applied
}
