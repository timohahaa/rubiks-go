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

// centerRemap maps each rotation to the face whose center occupies each
// position after the rotation. ToFaceCube hardcodes centers to home colors,
// so we fix them here for correct rotated visualization.
var centerRemap = [NumRotations][cube.NumFaces]cube.Face{
	{cube.U, cube.R, cube.F, cube.D, cube.L, cube.B}, // RotNone
	{cube.D, cube.L, cube.F, cube.U, cube.R, cube.B}, // RotZ2:     U↔D, R↔L
	{cube.B, cube.R, cube.U, cube.F, cube.L, cube.D}, // RotX:      U→F→D→B→U
	{cube.F, cube.R, cube.D, cube.B, cube.L, cube.U}, // RotXPrime: U→B→D→F→U
	{cube.L, cube.U, cube.F, cube.R, cube.D, cube.B}, // RotZ:      U→R→D→L→U
	{cube.R, cube.D, cube.F, cube.L, cube.U, cube.B}, // RotZPrime: U→L→D→R→U
}

// RotatedFaceCube applies the scramble moves and rotation, then fixes center
// colors for correct visualization.
func (s Scramble) RotatedFaceCube() cube.FaceCube {
	cc := cube.IdentityCube().ApplyMoves(s.Moves).Multiply(rotationCubes[s.Rotation])
	fc := cc.ToFaceCube()
	for i, face := range centerRemap[s.Rotation] {
		fc[i*9+4] = face
	}
	return fc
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
