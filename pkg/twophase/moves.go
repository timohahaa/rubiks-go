package twophase

// Move represents one of the 18 possible face moves.
// Encoding: face*3 + power, where power is 0=90°, 1=180°, 2=270° (inverse).
type Move uint8

const (
	MoveU1 Move = iota
	MoveU2
	MoveU3
	MoveR1
	MoveR2
	MoveR3
	MoveF1
	MoveF2
	MoveF3
	MoveD1
	MoveD2
	MoveD3
	MoveL1
	MoveL2
	MoveL3
	MoveB1
	MoveB2
	MoveB3
)

const NumMoves = 18

var moveNames = [NumMoves]string{
	"U", "U2", "U'",
	"R", "R2", "R'",
	"F", "F2", "F'",
	"D", "D2", "D'",
	"L", "L2", "L'",
	"B", "B2", "B'",
}

func (m Move) String() string {
	if m < NumMoves {
		return moveNames[m]
	}
	return "?"
}

// Face returns which face this move operates on (0..5: U,R,F,D,L,B).
func (m Move) Face() int { return int(m) / 3 }

// Power returns the turn count: 1=90deg, 2=180deg, 3=270deg (inverse).
func (m Move) Power() int { return int(m)%3 + 1 }

// Inverse returns the inverse of this move (U->U', U2->U2, U'->U).
func (m Move) Inverse() Move {
	switch m % 3 {
	case 0:
		return m + 2
	case 2:
		return m - 2
	default:
		return m
	}
}

// IsPhase2 reports whether this move is allowed in phase 2.
func (m Move) IsPhase2() bool {
	switch m {
	case MoveU1, MoveU2, MoveU3,
		MoveD1, MoveD2, MoveD3,
		MoveR2, MoveF2, MoveL2, MoveB2:
		return true
	}
	return false
}

// SameFace reports whether two moves operate on the same face.
func (m Move) SameFace(other Move) bool {
	return m.Face() == other.Face()
}

// Phase2Moves are the allowed moves in phase 2: U, U2, U', D, D2, D', R2, F2, L2, B2.
var Phase2Moves = [10]Move{
	MoveU1, MoveU2, MoveU3,
	MoveD1, MoveD2, MoveD3,
	MoveR2,
	MoveF2,
	MoveL2,
	MoveB2,
}

// baseMoveU defines the U face move at the cubie level.
var baseMoveU = CubieCube{
	CP: [NumCorners]Corner{UBR, URF, UFL, ULB, DFR, DLF, DBL, DRB},
	CO: [NumCorners]uint8{0, 0, 0, 0, 0, 0, 0, 0},
	EP: [NumEdges]Edge{UB, UR, UF, UL, DR, DF, DL, DB, FR, FL, BL, BR},
	EO: [NumEdges]uint8{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
}

// baseMoveR defines the R face move at the cubie level.
var baseMoveR = CubieCube{
	CP: [NumCorners]Corner{DFR, UFL, ULB, URF, DRB, DLF, DBL, UBR},
	CO: [NumCorners]uint8{2, 0, 0, 1, 1, 0, 0, 2},
	EP: [NumEdges]Edge{FR, UF, UL, UB, BR, DF, DL, DB, DR, FL, BL, UR},
	EO: [NumEdges]uint8{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
}

// baseMoveF defines the F face move at the cubie level.
var baseMoveF = CubieCube{
	CP: [NumCorners]Corner{UFL, DLF, ULB, UBR, URF, DFR, DBL, DRB},
	CO: [NumCorners]uint8{1, 2, 0, 0, 2, 1, 0, 0},
	EP: [NumEdges]Edge{UR, FL, UL, UB, DR, FR, DL, DB, UF, DF, BL, BR},
	EO: [NumEdges]uint8{0, 1, 0, 0, 0, 1, 0, 0, 1, 1, 0, 0},
}

// baseMoveD defines the D face move at the cubie level.
var baseMoveD = CubieCube{
	CP: [NumCorners]Corner{URF, UFL, ULB, UBR, DLF, DBL, DRB, DFR},
	CO: [NumCorners]uint8{0, 0, 0, 0, 0, 0, 0, 0},
	EP: [NumEdges]Edge{UR, UF, UL, UB, DF, DL, DB, DR, FR, FL, BL, BR},
	EO: [NumEdges]uint8{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
}

// baseMoveL defines the L face move at the cubie level.
var baseMoveL = CubieCube{
	CP: [NumCorners]Corner{URF, ULB, DBL, UBR, DFR, UFL, DLF, DRB},
	CO: [NumCorners]uint8{0, 1, 2, 0, 0, 2, 1, 0},
	EP: [NumEdges]Edge{UR, UF, BL, UB, DR, DF, FL, DB, FR, UL, DL, BR},
	EO: [NumEdges]uint8{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
}

// baseMoveB defines the B face move at the cubie level.
var baseMoveB = CubieCube{
	CP: [NumCorners]Corner{URF, UFL, UBR, DRB, DFR, DLF, ULB, DBL},
	CO: [NumCorners]uint8{0, 0, 1, 2, 0, 0, 2, 1},
	EP: [NumEdges]Edge{UR, UF, UL, BR, DR, DF, DL, BL, FR, FL, UB, DB},
	EO: [NumEdges]uint8{0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 1, 1},
}

// BaseMoves contains the 6 basic clockwise face moves as CubieCubes.
var BaseMoves = [6]CubieCube{
	baseMoveU,
	baseMoveR,
	baseMoveF,
	baseMoveD,
	baseMoveL,
	baseMoveB,
}

// AllMoves contains all 18 move CubieCubes (U, U2, U', R, R2, R', ...).
// Computed on init from BaseMoves.
var AllMoves [NumMoves]CubieCube

func init() {
	for face := range 6 {
		m1 := BaseMoves[face]
		m2 := m1.Multiply(m1)
		m3 := m2.Multiply(m1)
		AllMoves[face*3+0] = m1
		AllMoves[face*3+1] = m2
		AllMoves[face*3+2] = m3
	}
}
