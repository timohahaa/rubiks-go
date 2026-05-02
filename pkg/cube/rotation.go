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

// Precomputed face remap table for all 24 cube orientations.
// orientationCPs[i] is the corner permutation identifying orientation i.
// faceRemapTable[i][face] gives the remapped face index for orientation i.
var (
	orientationCPs [24][NumCorners]Corner
	faceRemapTable [24][6]int
)

func init() {
	RotXPrime = RotX.Inverse()
	RotX2 = RotX.Multiply(RotX)
	RotYPrime = RotY.Inverse()
	RotY2 = RotY.Multiply(RotY)
	RotZPrime = RotZ.Inverse()
	RotZ2 = RotZ.Multiply(RotZ)

	// Generate all 24 orientations: 6 faces brought to U × 4 y-rotations.
	faceUp := [6]CubieCube{
		IdentityCube(),
		RotX,
		RotX2,
		RotXPrime,
		RotZ,
		RotZPrime,
	}
	idx := 0
	for _, base := range faceUp {
		rot := base
		for range 4 {
			orientationCPs[idx] = rot.CP
			for face := range 6 {
				faceRemapTable[idx][face] = remapFaceSlow(face, rot)
			}
			idx++
			rot = rot.Multiply(RotY)
		}
	}
}

// RemapMove remaps a face move through an arbitrary whole-cube rotation.
// Given rotation R, it converts move m from the standard frame to the
// rotated frame: R * M_face * R^{-1}.
//
// Uses a precomputed lookup table for all 24 cube orientations.
func RemapMove(m Move, rotation CubieCube) Move {
	face := m.Face()
	p := int(m) - face*3
	for i, cp := range orientationCPs {
		if cp == rotation.CP {
			return Move(faceRemapTable[i][face]*3 + p)
		}
	}
	newFace := remapFaceSlow(face, rotation)
	return Move(newFace*3 + p)
}

func remapFaceSlow(face int, rotation CubieCube) int {
	rotInv := rotation.Inverse()
	conj := rotation.Multiply(BaseMoves[face]).Multiply(rotInv)
	for f2 := range 6 {
		if conj.CP == BaseMoves[f2].CP {
			return f2
		}
	}
	return face
}
