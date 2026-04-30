package twophase

import (
	"context"
	"testing"
	"time"
)

func TestIdentityCubeIsValid(t *testing.T) {
	c := IdentityCube()
	if err := c.Verify(); err != nil {
		t.Fatalf("identity cube should be valid: %v", err)
	}
}

func TestCoordinateRoundtrips(t *testing.T) {
	tests := []struct {
		name string
		max  uint16
		set  func(*CubieCube, uint16)
		get  func(*CubieCube) uint16
	}{
		{"Twist", NumTwist, (*CubieCube).SetTwist, (*CubieCube).Twist},
		{"Flip", NumFlip, (*CubieCube).SetFlip, (*CubieCube).Flip},
		{"UDSlice", NumUDSlice, (*CubieCube).SetUDSlice, (*CubieCube).UDSlice},
		{"CornerPerm", NumCornerP, (*CubieCube).SetCornerPerm, (*CubieCube).CornerPerm},
		{"Edge4", NumEdge4, (*CubieCube).SetEdge4, (*CubieCube).Edge4},
		{"Edge8", NumEdge8, (*CubieCube).SetEdge8, (*CubieCube).Edge8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := IdentityCube()
			limit := min(tt.max, 200)
			for i := uint16(0); i < limit; i++ {
				tt.set(&c, i)
				got := tt.get(&c)
				if got != i {
					t.Fatalf("Set(%d) -> Get() = %d", i, got)
				}
			}
			// Always check the last valid index
			last := tt.max - 1
			tt.set(&c, last)
			got := tt.get(&c)
			if got != last {
				t.Fatalf("Set(%d) -> Get() = %d (last valid index)", last, got)
			}
		})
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

func TestNewCoordCubeIdentity(t *testing.T) {
	id := IdentityCube()
	coord := NewCoordCube(&id)
	if coord.Twist != 0 || coord.Flip != 0 || coord.UDSlice != 0 ||
		coord.CornerP != 0 || coord.Edge4 != 0 || coord.Edge8 != 0 {
		t.Fatalf("identity coords should all be 0, got %+v", coord)
	}
}


// scrambleCube applies a sequence of moves to the identity cube.
func scrambleCube(moves []Move) CubieCube {
	cc := IdentityCube()
	for _, m := range moves {
		cc = cc.Multiply(AllMoves[m])
	}
	return cc
}

var solverTestScrambles = []struct {
	name  string
	moves []Move
}{
	{"solved", nil},
	{"U", []Move{MoveU1}},
	{"R_U_F", []Move{MoveR1, MoveU1, MoveF1}},
	{"R_U_Ri_Ui_Fi_D2_B_L", []Move{
		MoveR1, MoveU1, MoveR3, MoveU3, MoveF3, MoveD2, MoveB1, MoveL1,
	}},
	{"19-move scramble", []Move{
		MoveU2, MoveF2, MoveU2, MoveF3, MoveL2, MoveB2, MoveL2, MoveF2,
		MoveU2, MoveR2, MoveL1, MoveF1, MoveL3, MoveB3, MoveU1, MoveB1,
		MoveD1, MoveR2, MoveB3,
	}},
}

func TestSolveScrambles(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode")
	}

	solver := NewSolver(WithMaxMoves(25))

	for _, tt := range solverTestScrambles {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
			defer cancel()

			id := IdentityCube()
			scrambled := scrambleCube(tt.moves)
			fc := scrambled.ToFaceCube().String()

			sol, err := solver.Solve(ctx, fc)
			if err != nil {
				t.Fatalf("Solve: %v", err)
			}

			result := sol.Apply(scrambled)
			if result != id {
				t.Fatalf("solution %q does not solve the cube", sol)
			}
			t.Logf("solved in %d moves: %s", sol.Len(), sol)
		})
	}
}

func TestSolveBest(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode")
	}

	solver := NewSolver(WithMaxMoves(25))

	for _, tt := range solverTestScrambles {
		if tt.moves == nil {
			continue
		}
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			id := IdentityCube()
			scrambled := scrambleCube(tt.moves)
			fc := scrambled.ToFaceCube().String()

			sol, err := solver.Solve(ctx, fc)
			if err != nil {
				t.Fatalf("Solve: %v", err)
			}

			best, err := solver.SolveBest(ctx, fc)
			if err != nil {
				t.Fatalf("SolveBest: %v", err)
			}

			result := best.Apply(scrambled)
			if result != id {
				t.Fatalf("SolveBest solution %q does not solve the cube", best)
			}
			if best.Len() > sol.Len() {
				t.Fatalf("SolveBest (%d moves) is longer than Solve (%d moves)", best.Len(), sol.Len())
			}
			t.Logf("Solve: %d moves, SolveBest: %d moves", sol.Len(), best.Len())
		})
	}
}

func BenchmarkInitTables(b *testing.B) {
	for b.Loop() {
		t := &Tables{}
		t.generate()
	}
}

func BenchmarkSolve(b *testing.B) {
	solver := NewSolver(WithMaxMoves(25))
	scrambled := scrambleCube([]Move{
		MoveU2, MoveF2, MoveU2, MoveF3, MoveL2, MoveB2, MoveL2, MoveF2,
		MoveU2, MoveR2, MoveL1, MoveF1, MoveL3, MoveB3, MoveU1, MoveB1,
		MoveD1, MoveR2, MoveB3,
	})
	fc := scrambled.ToFaceCube().String()
	ctx := context.Background()

	b.ResetTimer()
	for b.Loop() {
		_, err := solver.Solve(ctx, fc)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzParseFaceCube(f *testing.F) {
	f.Add("UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB")
	f.Add("")
	f.Add("XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX")
	f.Add("UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBA")
	f.Add("short")

	f.Fuzz(func(t *testing.T, s string) {
		fc, err := ParseFaceCube(s)
		if err != nil {
			return
		}
		_ = fc.Validate()
	})
}
