package cube

// Whole-cube rotation CubieCubes.
//
// RotX follows R (U→F→D→B→U, R/L stay).
// RotY follows U (F→R→B→L→F, U/D stay).
// RotZ follows F (U→R→D→L→U, F/B stay).

var (
	RotX = CubieCube{
		CP: [NumCorners]Corner{UBR, ULB, DBL, DRB, URF, UFL, DLF, DFR},
		CO: [NumCorners]uint8{2, 1, 2, 1, 1, 2, 1, 2},
		EP: [NumEdges]Edge{BR, UB, BL, DB, FR, UF, FL, DF, UR, UL, DL, DR},
		EO: [NumEdges]uint8{0, 1, 0, 1, 0, 1, 0, 1, 0, 0, 0, 0},
	}
	RotY = CubieCube{
		CP: [NumCorners]Corner{UFL, ULB, UBR, URF, DLF, DBL, DRB, DFR},
		CO: [NumCorners]uint8{0, 0, 0, 0, 0, 0, 0, 0},
		EP: [NumEdges]Edge{UF, UL, UB, UR, DF, DL, DB, DR, FL, BL, BR, FR},
		EO: [NumEdges]uint8{0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1},
	}
	RotZ = CubieCube{
		CP: [NumCorners]Corner{UFL, DLF, DBL, ULB, URF, DFR, DRB, UBR},
		CO: [NumCorners]uint8{1, 2, 1, 2, 2, 1, 2, 1},
		EP: [NumEdges]Edge{UL, FL, DL, BL, UR, FR, DR, BR, UF, DF, DB, UB},
		EO: [NumEdges]uint8{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	}
)

// Derived rotations, computed in init().
var (
	RotXPrime CubieCube
	RotX2     CubieCube
	RotYPrime CubieCube
	RotY2     CubieCube
	RotZPrime CubieCube
	RotZ2     CubieCube
)

func init() {
	RotXPrime = RotX.Inverse()
	RotX2 = RotX.Multiply(RotX)
	RotYPrime = RotY.Inverse()
	RotY2 = RotY.Multiply(RotY)
	RotZPrime = RotZ.Inverse()
	RotZ2 = RotZ.Multiply(RotZ)
}

// yFaceRemap maps face indices through y^k conjugation: y^k * M * y^{-k}.
// Face order: U=0, R=1, F=2, D=3, L=4, B=5.
var yFaceRemap = [4][6]int{
	{0, 1, 2, 3, 4, 5}, // k=0: identity
	{0, 2, 4, 3, 5, 1}, // k=1: R→F, F→L, L→B, B→R
	{0, 4, 5, 3, 1, 2}, // k=2: R→L, F→B, L→R, B→F
	{0, 5, 1, 3, 2, 4}, // k=3: R→B, F→R, L→F, B→L
}

// RemapMoveByY remaps a face move through y^power conjugation.
// The result is the move in the original (un-rotated) frame that
// corresponds to applying m in the y^power-rotated frame.
// power must be in [0, 3]; values outside this range are taken mod 4.
//
// This is an optimized version of RemapMove for y-rotations, using a
// precomputed table. Use RemapMove for arbitrary rotations.
func RemapMoveByY(m Move, power int) Move {
	power = ((power % 4) + 4) % 4
	if power == 0 {
		return m
	}
	face := m.Face()
	p := int(m) - face*3
	newFace := yFaceRemap[power][face]
	return Move(newFace*3 + p)
}

// RemapMove remaps a face move through an arbitrary whole-cube rotation.
// Given rotation R, it converts move m from the standard frame to the
// rotated frame: R * M_face * R^{-1}. This matches the semantics of
// RemapMoveByY.
func RemapMove(m Move, rotation CubieCube) Move {
	face := m.Face()
	p := int(m) - face*3
	newFace := remapFace(face, rotation)
	return Move(newFace*3 + p)
}

func remapFace(face int, rotation CubieCube) int {
	rotInv := rotation.Inverse()
	conj := rotation.Multiply(BaseMoves[face]).Multiply(rotInv)
	for f2 := range 6 {
		if conj.CP == BaseMoves[f2].CP {
			return f2
		}
	}
	return face
}
