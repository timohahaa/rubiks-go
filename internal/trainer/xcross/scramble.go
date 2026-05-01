package xcross

import "github.com/timohahaa/rubiks-go/pkg/cube"

// Scramble holds a generated xcross scramble with its metadata.
type Scramble struct {
	Moves    []cube.Move // full scramble moves
	Slot     Slot        // which F2L slot to solve
	Rotation Rotation    // cube orientation / cross color
}
