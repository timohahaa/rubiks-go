package twophase

import (
	"context"
	"testing"
	"time"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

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

func TestNewCoordCubeIdentity(t *testing.T) {
	id := cube.IdentityCube()
	coord := newCoordCube(&id)
	if coord.twist != 0 || coord.flip != 0 || coord.udSlice != 0 ||
		coord.cornerP != 0 || coord.edge4 != 0 || coord.edge8 != 0 {
		t.Fatalf("identity coords should all be 0, got %+v", coord)
	}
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

func TestSolve(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode")
	}

	solver := NewSolver(WithMaxMoves(25))

	for _, tt := range solverTestScrambles {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
			defer cancel()

			id := cube.IdentityCube()
			scrambled := cube.IdentityCube().ApplyMoves(tt.moves)
			fc := scrambled.ToFaceCube().String()

			sol, err := solver.Solve(ctx, fc)
			if err != nil {
				t.Fatalf("Solve: %v", err)
			}
			if result := sol.Apply(scrambled); result != id {
				t.Fatalf("solution %q does not solve the cube", sol)
			}
			t.Logf("%d moves: %s", sol.Len(), sol)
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
			ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
			defer cancel()

			id := cube.IdentityCube()
			scrambled := cube.IdentityCube().ApplyMoves(tt.moves)
			fc := scrambled.ToFaceCube().String()

			best, err := solver.SolveBest(ctx, fc)
			if err != nil {
				t.Fatalf("SolveBest: %v", err)
			}
			if result := best.Apply(scrambled); result != id {
				t.Fatalf("solution %q does not solve the cube", best)
			}

			sol, err := solver.Solve(ctx, fc)
			if err != nil {
				t.Fatalf("Solve: %v", err)
			}
			if best.Len() > sol.Len() {
				t.Fatalf("SolveBest (%d moves) is longer than Solve (%d moves)", best.Len(), sol.Len())
			}
			t.Logf("%d moves: %s", best.Len(), best)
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
	scrambled := cube.IdentityCube().ApplyMoves([]cube.Move{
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

