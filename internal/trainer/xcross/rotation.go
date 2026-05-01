package xcross

import "github.com/timohahaa/rubiks-go/pkg/cube"

// Rotation specifies the cube orientation, determining which face the cross
// is solved on. The solver always works in the canonical D-cross frame;
// the rotation string is prepended to the solution output.
//
// Standard scramble orientation: White=U, Green=F (WCA convention).
// Without rotation the solver targets D-face cross (Yellow).
type Rotation int

const (
	RotNone   Rotation = iota // D-face cross (Yellow). No rotation prefix.
	RotZ2                     // U-face cross (White). z2 flips U→D, keeps F=Green.
	RotX                      // F-face cross (Green). x brings F→D.
	RotXPrime                 // B-face cross (Blue). x' brings B→D.
	RotZ                      // R-face cross (Red). z brings R→D.
	RotZPrime                 // L-face cross (Orange). z' brings L→D.
)

const numRotations = 6

var rotationNames = [numRotations]string{"", "z2", "x", "x'", "z", "z'"}

func (r Rotation) String() string {
	if r >= 0 && int(r) < len(rotationNames) {
		return rotationNames[r]
	}
	return "?"
}

// rotationCubes maps each Rotation to its CubieCube representation.
// Used to conjugate the scrambled state into the D-cross frame:
//
//	solver_input = scrambled.Multiply(rotationCubes[rotation])
var rotationCubes [numRotations]cube.CubieCube

// rotationFaceRemap maps standard-frame face indices to the rotated frame
// for each Rotation. Used to convert scramble notation so the user can apply
// moves after physically rotating the cube.
// Face order: U=0, R=1, F=2, D=3, L=4, B=5.
var rotationFaceRemap = [numRotations][6]int{
	{0, 1, 2, 3, 4, 5}, // RotNone:  identity
	{3, 4, 2, 0, 1, 5}, // RotZ2:    U↔D, R↔L
	{2, 1, 3, 5, 4, 0}, // RotX:     U→F→D→B→U
	{5, 1, 0, 2, 4, 3}, // RotXPrime:U→B→D→F→U
	{1, 3, 2, 4, 0, 5}, // RotZ:     U→R→D→L→U
	{4, 0, 2, 1, 3, 5}, // RotZPrime:U→L→D→R→U
}

// remapMove converts a move from standard frame to the rotated frame.
func remapMove(m cube.Move, rot Rotation) cube.Move {
	if rot == RotNone {
		return m
	}
	face := m.Face()
	power := int(m) - face*3
	return cube.Move(rotationFaceRemap[rot][face]*3 + power)
}

func init() {
	rotationCubes[RotNone] = cube.IdentityCube()
	rotationCubes[RotZ2] = cube.RotZ2
	rotationCubes[RotX] = cube.RotX
	rotationCubes[RotXPrime] = cube.RotXPrime
	rotationCubes[RotZ] = cube.RotZ
	rotationCubes[RotZPrime] = cube.RotZPrime
}
