package twophase

import (
	"context"
	"testing"
	"time"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

func TestIdentityCubeIsValid(t *testing.T) {
	c := cube.IdentityCube()
	if err := c.Verify(); err != nil {
		t.Fatalf("identity cube should be valid: %v", err)
	}
}

func TestCoordinateRoundtrips(t *testing.T) {
	tests := []struct {
		name string
		max  uint16
		set  func(*cube.CubieCube, uint16)
		get  func(*cube.CubieCube) uint16
	}{
		{"Twist", NumTwist, setTwist, twist},
		{"Flip", NumFlip, setFlip, flip},
		{"UDSlice", NumUDSlice, setUDSlice, udSlice},
		{"CornerPerm", NumCornerP, setCornerPerm, cornerPerm},
		{"Edge4", NumEdge4, setEdge4, edge4},
		{"Edge8", NumEdge8, setEdge8, edge8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := cube.IdentityCube()
			limit := min(tt.max, 200)
			for i := uint16(0); i < limit; i++ {
				tt.set(&c, i)
				got := tt.get(&c)
				if got != i {
					t.Fatalf("Set(%d) -> Get() = %d", i, got)
				}
			}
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
	id := cube.IdentityCube()
	result := id.Multiply(id)
	if result != id {
		t.Fatal("identity * identity should be identity")
	}
}

func TestInverse(t *testing.T) {
	c := cube.IdentityCube()
	c = c.Multiply(cube.AllMoves[cube.MoveR1])
	c = c.Multiply(cube.AllMoves[cube.MoveU1])

	inv := c.Inverse()
	result := c.Multiply(inv)
	id := cube.IdentityCube()
	if result != id {
		t.Fatal("c * c^-1 should be identity")
	}
}

func TestParseFaceCube(t *testing.T) {
	solved := "UUUUUUUUURRRRRRRRRFFFFFFFFFDDDDDDDDDLLLLLLLLLBBBBBBBBB"
	fc, err := cube.ParseFaceCube(solved)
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
	fc, err := cube.ParseFaceCube(solved)
	if err != nil {
		t.Fatal(err)
	}
	cc, err := fc.ToCubieCube()
	if err != nil {
		t.Fatalf("ToCubieCube: %v", err)
	}
	id := cube.IdentityCube()
	if cc != id {
		t.Fatal("solved facelet string should produce identity CubieCube")
	}
}

func TestMoveInverse(t *testing.T) {
	tests := []struct {
		move cube.Move
		want cube.Move
	}{
		{cube.MoveU1, cube.MoveU3},
		{cube.MoveU2, cube.MoveU2},
		{cube.MoveU3, cube.MoveU1},
		{cube.MoveR1, cube.MoveR3},
		{cube.MoveF2, cube.MoveF2},
	}
	for _, tt := range tests {
		got := tt.move.Inverse()
		if got != tt.want {
			t.Errorf("%s.Inverse() = %s, want %s", tt.move, got, tt.want)
		}
	}
}

func TestMoveFaceAndPower(t *testing.T) {
	if cube.MoveR2.Face() != 1 {
		t.Errorf("MoveR2.Face() = %d, want 1", cube.MoveR2.Face())
	}
	if cube.MoveR2.Power() != 2 {
		t.Errorf("MoveR2.Power() = %d, want 2", cube.MoveR2.Power())
	}
	if !cube.MoveU1.SameFace(cube.MoveU3) {
		t.Error("U and U' should be same face")
	}
	if cube.MoveU1.SameFace(cube.MoveR1) {
		t.Error("U and R should not be same face")
	}
}

func TestMoveIsPhase2(t *testing.T) {
	phase2 := []cube.Move{cube.MoveU1, cube.MoveU2, cube.MoveU3, cube.MoveD1, cube.MoveD2, cube.MoveD3, cube.MoveR2, cube.MoveF2, cube.MoveL2, cube.MoveB2}
	for _, m := range phase2 {
		if !m.IsPhase2() {
			t.Errorf("%s should be phase 2", m)
		}
	}
	notPhase2 := []cube.Move{cube.MoveR1, cube.MoveR3, cube.MoveF1, cube.MoveF3, cube.MoveL1, cube.MoveL3, cube.MoveB1, cube.MoveB3}
	for _, m := range notPhase2 {
		if m.IsPhase2() {
			t.Errorf("%s should not be phase 2", m)
		}
	}
}

func TestSolutionString(t *testing.T) {
	sol := cube.Solution{Moves: []cube.Move{cube.MoveR1, cube.MoveU2, cube.MoveF3}}
	want := "R U2 F'"
	if got := sol.String(); got != want {
		t.Errorf("Solution.String() = %q, want %q", got, want)
	}
}

func TestSolutionInverse(t *testing.T) {
	sol := cube.Solution{Moves: []cube.Move{cube.MoveR1, cube.MoveU2, cube.MoveF3}}
	inv := sol.Inverse()
	want := cube.Solution{Moves: []cube.Move{cube.MoveF1, cube.MoveU2, cube.MoveR3}}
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
	id := cube.IdentityCube()
	coord := newCoordCube(&id)
	if coord.twist != 0 || coord.flip != 0 || coord.udSlice != 0 ||
		coord.cornerP != 0 || coord.edge4 != 0 || coord.edge8 != 0 {
		t.Fatalf("identity coords should all be 0, got %+v", coord)
	}
}

// scrambleCube applies a sequence of moves to the identity cube.
func scrambleCube(moves []cube.Move) cube.CubieCube {
	cc := cube.IdentityCube()
	for _, m := range moves {
		cc = cc.Multiply(cube.AllMoves[m])
	}
	return cc
}

var solverTestScrambles = []struct {
	name  string
	moves []cube.Move
}{
	{"solved", nil},
	{"U", []cube.Move{cube.MoveU1}},
	{"R_U_F", []cube.Move{cube.MoveR1, cube.MoveU1, cube.MoveF1}},
	{"R_U_Ri_Ui_Fi_D2_B_L", []cube.Move{
		cube.MoveR1, cube.MoveU1, cube.MoveR3, cube.MoveU3, cube.MoveF3, cube.MoveD2, cube.MoveB1, cube.MoveL1,
	}},
	{"19-move scramble", []cube.Move{
		cube.MoveU2, cube.MoveF2, cube.MoveU2, cube.MoveF3, cube.MoveL2, cube.MoveB2, cube.MoveL2, cube.MoveF2,
		cube.MoveU2, cube.MoveR2, cube.MoveL1, cube.MoveF1, cube.MoveL3, cube.MoveB3, cube.MoveU1, cube.MoveB1,
		cube.MoveD1, cube.MoveR2, cube.MoveB3,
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

			id := cube.IdentityCube()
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

			id := cube.IdentityCube()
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
	scrambled := scrambleCube([]cube.Move{
		cube.MoveU2, cube.MoveF2, cube.MoveU2, cube.MoveF3, cube.MoveL2, cube.MoveB2, cube.MoveL2, cube.MoveF2,
		cube.MoveU2, cube.MoveR2, cube.MoveL1, cube.MoveF1, cube.MoveL3, cube.MoveB3, cube.MoveU1, cube.MoveB1,
		cube.MoveD1, cube.MoveR2, cube.MoveB3,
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
		fc, err := cube.ParseFaceCube(s)
		if err != nil {
			return
		}
		_ = fc.Validate()
	})
}
