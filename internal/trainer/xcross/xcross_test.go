package xcross

import (
	"testing"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

// verifySolution checks that applying scramble + rotation + solution yields
// a solved cross and the correct F2L slot.
func verifySolution(t *testing.T, scramble Scramble, sol cube.Solution) {
	t.Helper()
	cc := cube.IdentityCube()
	for _, m := range scramble.Moves {
		cc = cc.Multiply(cube.AllMoves[m])
	}
	rotCube := rotationCubes[scramble.Rotation]
	rotInv := rotCube.Inverse()
	cc = rotCube.Multiply(cc).Multiply(rotInv)
	cc = sol.Apply(cc)

	for _, e := range crossEdgeTargets {
		for i := range cube.NumEdges {
			if cc.EP[i] == e {
				if i != int(e) {
					t.Errorf("cross edge %s at position %d, want %d", e, i, int(e))
				}
				if cc.EO[i] != 0 {
					t.Errorf("cross edge %s has orientation %d, want 0", e, cc.EO[i])
				}
				break
			}
		}
	}

	corner := scramble.Slot.slotCorner()
	for i := range cube.NumCorners {
		if cc.CP[i] == corner {
			if i != int(corner) {
				t.Errorf("F2L corner %s at position %d, want %d", corner, i, int(corner))
			}
			if cc.CO[i] != 0 {
				t.Errorf("F2L corner %s has orientation %d, want 0", corner, cc.CO[i])
			}
			break
		}
	}

	edge := scramble.Slot.slotEdge()
	for i := range cube.NumEdges {
		if cc.EP[i] == edge {
			if i != int(edge) {
				t.Errorf("F2L edge %s at position %d, want %d", edge, i, int(edge))
			}
			if cc.EO[i] != 0 {
				t.Errorf("F2L edge %s has orientation %d, want 0", edge, cc.EO[i])
			}
			break
		}
	}
}

func TestSolveVerifyCross(t *testing.T) {
	slot := SlotFR
	trainer, err := New(
		WithSlot(slot),
		WithRotation(RotZ2),
		WithMinLength(4),
		WithMaxLength(8),
	)
	if err != nil {
		t.Fatal(err)
	}

	scramble, err := trainer.GenerateScramble()
	if err != nil {
		t.Fatal(err)
	}

	solutions, err := trainer.Solve(scramble)
	if err != nil {
		t.Fatal(err)
	}

	if len(solutions) == 0 {
		t.Fatal("expected at least one solution")
	}

	sol := solutions[0]
	t.Logf("Scramble: %v", scramble.Moves)
	t.Logf("Solution: %s (%d moves)", sol, sol.Len())

	if sol.Len() < 4 || sol.Len() > 8 {
		t.Fatalf("solution length %d outside [4,8]", sol.Len())
	}

	verifySolution(t, scramble, sol)
}

func TestAllSlots(t *testing.T) {
	for s := range NumSlots {
		slot := Slot(s)
		t.Run(slot.String(), func(t *testing.T) {
			trainer, err := New(
				WithSlot(slot),
				WithRotation(RotZ2),
				WithMinLength(3),
				WithMaxLength(10),
			)
			if err != nil {
				t.Fatal(err)
			}
			scramble, err := trainer.GenerateScramble()
			if err != nil {
				t.Fatal(err)
			}

			solutions, err := trainer.Solve(scramble)
			if err != nil {
				t.Fatal(err)
			}
			if len(solutions) == 0 {
				t.Fatal("expected at least one solution")
			}
			t.Logf("Slot %s: %d solutions, best=%d moves", slot, len(solutions), solutions[0].Len())

			for i, sol := range solutions {
				verifySolution(t, scramble, sol)
				if i > 0 && sol.Len() < solutions[i-1].Len() {
					t.Errorf("solutions not in non-decreasing order: sol[%d]=%d < sol[%d]=%d",
						i, sol.Len(), i-1, solutions[i-1].Len())
				}
			}
		})
	}
}

func TestMultiSolution(t *testing.T) {
	trainer, err := New(
		WithSlot(SlotBL),
		WithRotation(RotZ2),
		WithMinLength(3),
		WithMaxLength(9),
		WithMaxSolutions(20),
	)
	if err != nil {
		t.Fatal(err)
	}

	scramble, err := trainer.GenerateScramble()
	if err != nil {
		t.Fatal(err)
	}

	solutions, err := trainer.Solve(scramble)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Found %d solutions for BL slot", len(solutions))
	if len(solutions) < 2 {
		t.Skipf("only %d solution found, need at least 2 to test multi-solve", len(solutions))
	}

	for i, sol := range solutions {
		verifySolution(t, scramble, sol)
		if i > 0 && sol.Len() < solutions[i-1].Len() {
			t.Errorf("solutions not in non-decreasing order at index %d", i)
		}
	}
}

func TestSymmetryConsistency(t *testing.T) {
	trainer, err := New(
		WithSlot(SlotFR),
		WithRotation(RotZ2),
		WithMinLength(3),
		WithMaxLength(10),
		WithMaxSolutions(5),
	)
	if err != nil {
		t.Fatal(err)
	}

	scramble, err := trainer.GenerateScramble()
	if err != nil {
		t.Fatal(err)
	}

	solutions, err := trainer.Solve(scramble)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("FR slot: %d solutions", len(solutions))
	for _, sol := range solutions {
		verifySolution(t, scramble, sol)
	}
}

// TestUserWorkflow verifies that the displayed scramble+solution is equivalent
// to the internal conjugation approach.
//
// In body-fixed CubieCube terms the user workflow is:
//  1. Apply scramble moves in standard notation (body-fixed).
//  2. Apply solution moves remapped through the rotation (the user is holding
//     the cube in the rotated orientation, so observer-relative solution names
//     map back to the original body-fixed moves via remapMove).
//  3. Conjugate the result by the rotation and verify the canonical D-face
//     cross + slot are solved.
func TestUserWorkflow(t *testing.T) {
	for s := range NumSlots {
		slot := Slot(s)
		for r := range numRotations {
			rot := Rotation(r)
			name := slot.String()
			if rot != RotNone {
				name = rot.String() + "/" + name
			}
			t.Run(name, func(t *testing.T) {
				trainer, err := New(
					WithSlot(slot),
					WithRotation(rot),
					WithMinLength(3),
					WithMaxLength(10),
				)
				if err != nil {
					t.Fatal(err)
				}

				scramble, err := trainer.GenerateScramble()
				if err != nil {
					t.Fatal(err)
				}

				solutions, err := trainer.Solve(scramble)
				if err != nil {
					t.Fatal(err)
				}
				if len(solutions) == 0 {
					t.Fatal("expected at least one solution")
				}
				sol := solutions[0]
				t.Logf("Scramble: %s", scramble)
				t.Logf("Solution: %s (%d moves)", sol, sol.Len())

				// 1. Apply standard scramble moves (body-fixed).
				cc := cube.IdentityCube()
				for _, m := range scramble.Moves {
					cc = cc.Multiply(cube.AllMoves[m])
				}
				// 2. Apply remapped solution moves. The solver outputs moves
				//    in the conjugated frame; remapping them is equivalent to
				//    conjugating the solution: rot⁻¹ * sol * rot.
				for _, m := range sol.Moves {
					rm := remapMove(m, scramble.Rotation)
					cc = cc.Multiply(cube.AllMoves[rm])
				}
				// 3. Conjugate to canonical frame and verify.
				rotCube := rotationCubes[scramble.Rotation]
				rotInv := rotCube.Inverse()
				cc = rotCube.Multiply(cc).Multiply(rotInv)

				for _, e := range crossEdgeTargets {
					for i := range cube.NumEdges {
						if cc.EP[i] == e {
							if i != int(e) {
								t.Errorf("cross edge %s at position %d, want %d", e, i, int(e))
							}
							if cc.EO[i] != 0 {
								t.Errorf("cross edge %s has orientation %d, want 0", e, cc.EO[i])
							}
							break
						}
					}
				}

				corner := scramble.Slot.slotCorner()
				for i := range cube.NumCorners {
					if cc.CP[i] == corner {
						if i != int(corner) {
							t.Errorf("F2L corner %s at position %d, want %d", corner, i, int(corner))
						}
						if cc.CO[i] != 0 {
							t.Errorf("F2L corner %s has orientation %d, want 0", corner, cc.CO[i])
						}
						break
					}
				}

				edge := scramble.Slot.slotEdge()
				for i := range cube.NumEdges {
					if cc.EP[i] == edge {
						if i != int(edge) {
							t.Errorf("F2L edge %s at position %d, want %d", edge, i, int(edge))
						}
						if cc.EO[i] != 0 {
							t.Errorf("F2L edge %s has orientation %d, want 0", edge, cc.EO[i])
						}
						break
					}
				}
			})
		}
	}
}

func TestRemapMoveByY(t *testing.T) {
	tests := []struct {
		move  cube.Move
		power int
		want  cube.Move
	}{
		{cube.MoveU1, 0, cube.MoveU1},
		{cube.MoveR1, 1, cube.MoveF1},
		{cube.MoveF1, 1, cube.MoveL1},
		{cube.MoveL1, 1, cube.MoveB1},
		{cube.MoveB1, 1, cube.MoveR1},
		{cube.MoveR2, 2, cube.MoveL2},
		{cube.MoveF3, 2, cube.MoveB3},
		{cube.MoveD1, 3, cube.MoveD1},
	}
	for _, tt := range tests {
		got := cube.RemapMoveByY(tt.move, tt.power)
		if got != tt.want {
			t.Errorf("RemapMoveByY(%s, %d) = %s, want %s", tt.move, tt.power, got, tt.want)
		}
	}
}
