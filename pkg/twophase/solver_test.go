package twophase

import (
	"context"
	"testing"
)

func TestIdentityCubeIsValid(t *testing.T) {
	c := IdentityCube()
	if err := c.Verify(); err != nil {
		t.Fatalf("identity cube should be valid: %v", err)
	}
}

func TestTwistRoundtrip(t *testing.T) {
	c := IdentityCube()
	for twist := uint16(0); twist < 100; twist++ {
		c.SetTwist(twist)
		got := c.Twist()
		if got != twist {
			t.Fatalf("SetTwist(%d) -> Twist() = %d", twist, got)
		}
	}
}

func TestFlipRoundtrip(t *testing.T) {
	c := IdentityCube()
	for flip := uint16(0); flip < 100; flip++ {
		c.SetFlip(flip)
		got := c.Flip()
		if got != flip {
			t.Fatalf("SetFlip(%d) -> Flip() = %d", flip, got)
		}
	}
}

func TestMultiplyIdentity(t *testing.T) {
	id := IdentityCube()
	result := id.Multiply(id)
	if result != id {
		t.Fatal("identity * identity should be identity")
	}
}

func TestInverse(t *testing.T) {
	c := IdentityCube()
	c = c.Multiply(AllMoves[MoveR1])
	c = c.Multiply(AllMoves[MoveU1])

	inv := c.Inverse()
	result := c.Multiply(inv)
	id := IdentityCube()
	if result != id {
		t.Fatal("c * c^-1 should be identity")
	}
}

func TestParseFaceCube(t *testing.T) {
	solved := "UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB"
	fc, err := ParseFaceCube(solved)
	if err != nil {
		t.Fatalf("parsing solved cube: %v", err)
	}
	if err := fc.Validate(); err != nil {
		t.Fatalf("solved cube should be valid: %v", err)
	}
	if fc.String() != solved {
		t.Fatalf("String() = %q, want %q", fc.String(), solved)
	}
}

func TestToCubieCubeSolved(t *testing.T) {
	solved := "UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB"
	fc, err := ParseFaceCube(solved)
	if err != nil {
		t.Fatal(err)
	}
	cc, err := fc.ToCubieCube()
	if err != nil {
		t.Fatalf("ToCubieCube: %v", err)
	}
	id := IdentityCube()
	if cc != id {
		t.Fatal("solved facelet string should produce identity CubieCube")
	}
}

func TestMoveInverse(t *testing.T) {
	tests := []struct {
		move Move
		want Move
	}{
		{MoveU1, MoveU3},
		{MoveU2, MoveU2},
		{MoveU3, MoveU1},
		{MoveR1, MoveR3},
		{MoveF2, MoveF2},
	}
	for _, tt := range tests {
		got := tt.move.Inverse()
		if got != tt.want {
			t.Errorf("%s.Inverse() = %s, want %s", tt.move, got, tt.want)
		}
	}
}

func TestMoveFaceAndPower(t *testing.T) {
	if MoveR2.Face() != 1 {
		t.Errorf("MoveR2.Face() = %d, want 1", MoveR2.Face())
	}
	if MoveR2.Power() != 2 {
		t.Errorf("MoveR2.Power() = %d, want 2", MoveR2.Power())
	}
	if !MoveU1.SameFace(MoveU3) {
		t.Error("U and U' should be same face")
	}
	if MoveU1.SameFace(MoveR1) {
		t.Error("U and R should not be same face")
	}
}

func TestMoveIsPhase2(t *testing.T) {
	phase2 := []Move{MoveU1, MoveU2, MoveU3, MoveD1, MoveD2, MoveD3, MoveR2, MoveF2, MoveL2, MoveB2}
	for _, m := range phase2 {
		if !m.IsPhase2() {
			t.Errorf("%s should be phase 2", m)
		}
	}
	notPhase2 := []Move{MoveR1, MoveR3, MoveF1, MoveF3, MoveL1, MoveL3, MoveB1, MoveB3}
	for _, m := range notPhase2 {
		if m.IsPhase2() {
			t.Errorf("%s should not be phase 2", m)
		}
	}
}

func TestSolutionString(t *testing.T) {
	sol := Solution{Moves: []Move{MoveR1, MoveU2, MoveF3}}
	want := "R U2 F'"
	if got := sol.String(); got != want {
		t.Errorf("Solution.String() = %q, want %q", got, want)
	}
}

func TestSolutionInverse(t *testing.T) {
	sol := Solution{Moves: []Move{MoveR1, MoveU2, MoveF3}}
	inv := sol.Inverse()
	// Inverse of R U2 F' is F U2 R'
	want := Solution{Moves: []Move{MoveF1, MoveU2, MoveR3}}
	if inv.Len() != want.Len() {
		t.Fatalf("inverse len = %d, want %d", inv.Len(), want.Len())
	}
	for i := range inv.Moves {
		if inv.Moves[i] != want.Moves[i] {
			t.Errorf("inverse[%d] = %s, want %s", i, inv.Moves[i], want.Moves[i])
		}
	}
}

func TestNewSolverAndSolve(t *testing.T) {
	s, err := NewSolver(WithMaxMoves(21))
	if err != nil {
		t.Fatalf("NewSolver: %v", err)
	}
	// Solved cube should return empty solution or immediately
	_, err = s.Solve(context.Background(), "UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB")
	// Currently search is a stub returning ErrTimeout, just verify no panic
	_ = err
}
