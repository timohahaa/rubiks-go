package twophase

import "strings"

// Solution represents a sequence of moves that solves a cube.
type Solution struct {
	Moves []Move
}

func (s Solution) String() string {
	if len(s.Moves) == 0 {
		return ""
	}
	parts := make([]string, len(s.Moves))
	for i, m := range s.Moves {
		parts[i] = m.String()
	}
	return strings.Join(parts, " ")
}

func (s Solution) Len() int {
	return len(s.Moves)
}

// Apply applies the solution moves to a CubieCube and returns the result.
func (s Solution) Apply(cc CubieCube) CubieCube {
	for _, m := range s.Moves {
		cc = cc.Multiply(AllMoves[m])
	}
	return cc
}

// Inverse returns the inverse solution (applied in reverse undoes the original).
func (s Solution) Inverse() Solution {
	inv := Solution{Moves: make([]Move, len(s.Moves))}
	for i, m := range s.Moves {
		inv.Moves[len(s.Moves)-1-i] = m.Inverse()
	}
	return inv
}
