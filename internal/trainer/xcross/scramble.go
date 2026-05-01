package xcross

import (
	"strings"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

// Scramble holds a generated xcross scramble with its metadata.
type Scramble struct {
	Moves    []cube.Move // full scramble moves (standard WCA frame, used internally)
	Slot     Slot        // which F2L slot to solve
	Rotation Rotation    // cube orientation / cross color
}

// String returns the scramble in the rotated frame with the rotation prepended.
// The user should physically rotate the cube first, then apply the face moves.
func (s Scramble) String() string {
	parts := make([]string, 0, len(s.Moves)+1)
	if s.Rotation != RotNone {
		parts = append(parts, s.Rotation.String())
	}
	for _, m := range s.Moves {
		parts = append(parts, cube.RemapMove(m, rotationCubes[s.Rotation].Inverse()).String())
	}
	return strings.Join(parts, " ")
}
