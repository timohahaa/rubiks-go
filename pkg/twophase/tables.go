package twophase

import "sync"

const invalidMove = 0xFFFF

// Tables holds all precomputed move and pruning tables for the solver.
type Tables struct {
	// Phase 1 move tables
	TwistMove   [NumTwist][NumMoves]uint16
	FlipMove    [NumFlip][NumMoves]uint16
	UDSliceMove [NumUDSlice][NumMoves]uint16

	// Phase 2 move tables
	CornerMove [NumCornerP][NumMoves]uint16
	Edge4Move  [NumEdge4][NumMoves]uint16
	Edge8Move  [NumEdge8][NumMoves]uint16

	// Phase 1 pruning tables
	UDSliceTwistPrune [NumUDSlice * NumTwist]uint8
	UDSliceFlipPrune  [NumUDSlice * NumFlip]uint8

	// Phase 2 pruning tables
	Edge4CornerPrune [NumEdge4 * NumCornerP]uint8
	Edge4Edge8Prune  [NumEdge4 * NumEdge8]uint8
}

var (
	sharedTables     *Tables
	sharedTablesOnce sync.Once
	sharedTablesErr  error
)

// initTables returns shared tables, generating them on first call.
func initTables() (*Tables, error) {
	sharedTablesOnce.Do(func() {
		sharedTables = &Tables{}
		sharedTablesErr = sharedTables.generate()
	})
	return sharedTables, sharedTablesErr
}

// Init pre-generates and caches all move and pruning tables.
// Optional — tables are lazily initialized on first Solve() call.
func Init() error {
	_, err := initTables()
	return err
}

func (t *Tables) generate() error {
	t.generateTwistMove()
	t.generateFlipMove()
	t.generateUDSliceMove()
	t.generateCornerMove()
	t.generateEdge4Move()
	t.generateEdge8Move()

	t.generateUDSliceTwistPrune()
	t.generateUDSliceFlipPrune()
	t.generateEdge4CornerPrune()
	t.generateEdge4Edge8Prune()

	return nil
}

func (t *Tables) generateTwistMove() {
	for i := range uint16(NumTwist) {
		cc := IdentityCube()
		cc.SetTwist(i)
		for face := range 6 {
			for k := range 3 {
				cc = cc.Multiply(BaseMoves[face])
				t.TwistMove[i][face*3+k] = cc.Twist()
			}
			cc = cc.Multiply(BaseMoves[face])
		}
	}
}

func (t *Tables) generateFlipMove() {
	for i := range uint16(NumFlip) {
		cc := IdentityCube()
		cc.SetFlip(i)
		for face := range 6 {
			for k := range 3 {
				cc = cc.Multiply(BaseMoves[face])
				t.FlipMove[i][face*3+k] = cc.Flip()
			}
			cc = cc.Multiply(BaseMoves[face])
		}
	}
}

func (t *Tables) generateUDSliceMove() {
	for i := range uint16(NumUDSlice) {
		cc := IdentityCube()
		cc.SetUDSlice(i)
		for face := range 6 {
			for k := range 3 {
				cc = cc.Multiply(BaseMoves[face])
				t.UDSliceMove[i][face*3+k] = cc.UDSlice()
			}
			cc = cc.Multiply(BaseMoves[face])
		}
	}
}

func (t *Tables) generateCornerMove() {
	for i := range uint16(NumCornerP) {
		cc := IdentityCube()
		cc.SetCornerPerm(i)
		for face := range 6 {
			for k := range 3 {
				cc = cc.Multiply(BaseMoves[face])
				if k%2 == 0 && face%3 != 0 {
					t.CornerMove[i][face*3+k] = invalidMove
				} else {
					t.CornerMove[i][face*3+k] = cc.CornerPerm()
				}
			}
			cc = cc.Multiply(BaseMoves[face])
		}
	}
}

func (t *Tables) generateEdge4Move() {
	for i := range uint16(NumEdge4) {
		cc := IdentityCube()
		cc.SetEdge4(i)
		for face := range 6 {
			for k := range 3 {
				cc = cc.Multiply(BaseMoves[face])
				if k%2 == 0 && face%3 != 0 {
					t.Edge4Move[i][face*3+k] = invalidMove
				} else {
					t.Edge4Move[i][face*3+k] = cc.Edge4()
				}
			}
			cc = cc.Multiply(BaseMoves[face])
		}
	}
}

func (t *Tables) generateEdge8Move() {
	for i := range uint16(NumEdge8) {
		cc := IdentityCube()
		cc.SetEdge8(i)
		for face := range 6 {
			for k := range 3 {
				cc = cc.Multiply(BaseMoves[face])
				if k%2 == 0 && face%3 != 0 {
					t.Edge8Move[i][face*3+k] = invalidMove
				} else {
					t.Edge8Move[i][face*3+k] = cc.Edge8()
				}
			}
			cc = cc.Multiply(BaseMoves[face])
		}
	}
}

const pruneEmpty = 0xFF

func (t *Tables) generateUDSliceTwistPrune() {
	size := NumUDSlice * NumTwist
	for i := range size {
		t.UDSliceTwistPrune[i] = pruneEmpty
	}
	t.UDSliceTwistPrune[0] = 0
	count := 1
	depth := uint8(0)
	for count < size {
		for i := range size {
			if t.UDSliceTwistPrune[i] != depth {
				continue
			}
			udslice := uint16(i / NumTwist)
			twist := uint16(i % NumTwist)
			for m := range uint8(NumMoves) {
				newUDSlice := t.UDSliceMove[udslice][m]
				newTwist := t.TwistMove[twist][m]
				idx := int(newUDSlice)*NumTwist + int(newTwist)
				if t.UDSliceTwistPrune[idx] == pruneEmpty {
					t.UDSliceTwistPrune[idx] = depth + 1
					count++
				}
			}
		}
		depth++
	}
}

func (t *Tables) generateUDSliceFlipPrune() {
	size := NumUDSlice * NumFlip
	for i := range size {
		t.UDSliceFlipPrune[i] = pruneEmpty
	}
	t.UDSliceFlipPrune[0] = 0
	count := 1
	depth := uint8(0)
	for count < size {
		for i := range size {
			if t.UDSliceFlipPrune[i] != depth {
				continue
			}
			udslice := uint16(i / NumFlip)
			flip := uint16(i % NumFlip)
			for m := range uint8(NumMoves) {
				newUDSlice := t.UDSliceMove[udslice][m]
				newFlip := t.FlipMove[flip][m]
				idx := int(newUDSlice)*NumFlip + int(newFlip)
				if t.UDSliceFlipPrune[idx] == pruneEmpty {
					t.UDSliceFlipPrune[idx] = depth + 1
					count++
				}
			}
		}
		depth++
	}
}

// phase2Moves lists the indices of moves valid in phase 2.
var phase2MoveIndices = [10]uint8{
	0, 1, 2, // U, U2, U'
	9, 10, 11, // D, D2, D'
	4,  // R2
	7,  // F2
	13, // L2
	16, // B2
}

func (t *Tables) generateEdge4CornerPrune() {
	size := NumEdge4 * NumCornerP
	for i := range size {
		t.Edge4CornerPrune[i] = pruneEmpty
	}
	t.Edge4CornerPrune[0] = 0
	count := 1
	depth := uint8(0)
	for count < size {
		for i := range size {
			if t.Edge4CornerPrune[i] != depth {
				continue
			}
			edge4 := uint16(i / NumCornerP)
			corner := uint16(i % NumCornerP)
			for _, m := range phase2MoveIndices {
				newEdge4 := t.Edge4Move[edge4][m]
				newCorner := t.CornerMove[corner][m]
				if newEdge4 == invalidMove || newCorner == invalidMove {
					continue
				}
				idx := int(newEdge4)*NumCornerP + int(newCorner)
				if t.Edge4CornerPrune[idx] == pruneEmpty {
					t.Edge4CornerPrune[idx] = depth + 1
					count++
				}
			}
		}
		depth++
	}
}

func (t *Tables) generateEdge4Edge8Prune() {
	size := NumEdge4 * NumEdge8
	for i := range size {
		t.Edge4Edge8Prune[i] = pruneEmpty
	}
	t.Edge4Edge8Prune[0] = 0
	count := 1
	depth := uint8(0)
	for count < size {
		for i := range size {
			if t.Edge4Edge8Prune[i] != depth {
				continue
			}
			edge4 := uint16(i / NumEdge8)
			edge8 := uint16(i % NumEdge8)
			for _, m := range phase2MoveIndices {
				newEdge4 := t.Edge4Move[edge4][m]
				newEdge8 := t.Edge8Move[edge8][m]
				if newEdge4 == invalidMove || newEdge8 == invalidMove {
					continue
				}
				idx := int(newEdge4)*NumEdge8 + int(newEdge8)
				if t.Edge4Edge8Prune[idx] == pruneEmpty {
					t.Edge4Edge8Prune[idx] = depth + 1
					count++
				}
			}
		}
		depth++
	}
}
