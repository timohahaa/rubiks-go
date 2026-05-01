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
	RotX                      // B-face cross (Blue). x brings B→D.
	RotXPrime                 // F-face cross (Green). x' brings F→D.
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

func init() {
	rotationCubes[RotNone] = cube.IdentityCube()
	rotationCubes[RotZ2] = cube.RotZ2
	rotationCubes[RotX] = cube.RotX
	rotationCubes[RotXPrime] = cube.RotXPrime
	rotationCubes[RotZ] = cube.RotZ
	rotationCubes[RotZPrime] = cube.RotZPrime
}
