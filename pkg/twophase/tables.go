package twophase

import (
	"sync"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

const invalidMove = 0xFFFF

// Tables holds all precomputed move and pruning tables for the solver.
type Tables struct {
	// Phase 1 move tables
	TwistMove   [NumTwist][cube.NumMoves]uint16
	FlipMove    [NumFlip][cube.NumMoves]uint16
	UDSliceMove [NumUDSlice][cube.NumMoves]uint16

	// Phase 2 move tables
	CornerMove [NumCornerP][cube.NumMoves]uint16
	Edge4Move  [NumEdge4][cube.NumMoves]uint16
	Edge8Move  [NumEdge8][cube.NumMoves]uint16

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
)

// initTables returns shared tables, generating them on first call.
func initTables() *Tables {
	sharedTablesOnce.Do(func() {
		sharedTables = &Tables{}
		sharedTables.generate()
	})
	return sharedTables
}

// Init pre-generates and caches all move and pruning tables.
// Optional — tables are lazily initialized on first Solve() call.
func Init() {
	initTables()
}

func (t *Tables) generate() {
	var wg sync.WaitGroup

	wg.Add(6)
	go func() { defer wg.Done(); t.generateTwistMove() }()
	go func() { defer wg.Done(); t.generateFlipMove() }()
	go func() { defer wg.Done(); t.generateUDSliceMove() }()
	go func() { defer wg.Done(); t.generateCornerMove() }()
	go func() { defer wg.Done(); t.generateEdge4Move() }()
	go func() { defer wg.Done(); t.generateEdge8Move() }()
	wg.Wait()

	wg.Add(4)
	go func() { defer wg.Done(); t.generateUDSliceTwistPrune() }()
	go func() { defer wg.Done(); t.generateUDSliceFlipPrune() }()
	go func() { defer wg.Done(); t.generateEdge4CornerPrune() }()
	go func() { defer wg.Done(); t.generateEdge4Edge8Prune() }()
	wg.Wait()
}

func (t *Tables) generateTwistMove() {
	for i := range uint16(NumTwist) {
		cc := cube.IdentityCube()
		setTwist(&cc, i)
		var tmp cube.CubieCube
		for face := range 6 {
			for k := range 3 {
				cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
				cc = tmp
				t.TwistMove[i][face*3+k] = twist(&cc)
			}
			cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
			cc = tmp
		}
	}
}

func (t *Tables) generateFlipMove() {
	for i := range uint16(NumFlip) {
		cc := cube.IdentityCube()
		setFlip(&cc, i)
		var tmp cube.CubieCube
		for face := range 6 {
			for k := range 3 {
				cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
				cc = tmp
				t.FlipMove[i][face*3+k] = flip(&cc)
			}
			cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
			cc = tmp
		}
	}
}

func (t *Tables) generateUDSliceMove() {
	for i := range uint16(NumUDSlice) {
		cc := cube.IdentityCube()
		setUDSlice(&cc, i)
		var tmp cube.CubieCube
		for face := range 6 {
			for k := range 3 {
				cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
				cc = tmp
				t.UDSliceMove[i][face*3+k] = udSlice(&cc)
			}
			cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
			cc = tmp
		}
	}
}

func (t *Tables) generateCornerMove() {
	for i := range uint16(NumCornerP) {
		cc := cube.IdentityCube()
		setCornerPerm(&cc, i)
		var tmp cube.CubieCube
		for face := range 6 {
			for k := range 3 {
				cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
				cc = tmp
				if k%2 == 0 && face%3 != 0 {
					t.CornerMove[i][face*3+k] = invalidMove
				} else {
					t.CornerMove[i][face*3+k] = cornerPerm(&cc)
				}
			}
			cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
			cc = tmp
		}
	}
}

func (t *Tables) generateEdge4Move() {
	for i := range uint16(NumEdge4) {
		cc := cube.IdentityCube()
		setEdge4(&cc, i)
		var tmp cube.CubieCube
		for face := range 6 {
			for k := range 3 {
				cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
				cc = tmp
				if k%2 == 0 && face%3 != 0 {
					t.Edge4Move[i][face*3+k] = invalidMove
				} else {
					t.Edge4Move[i][face*3+k] = edge4(&cc)
				}
			}
			cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
			cc = tmp
		}
	}
}

func (t *Tables) generateEdge8Move() {
	for i := range uint16(NumEdge8) {
		cc := cube.IdentityCube()
		setEdge8(&cc, i)
		var tmp cube.CubieCube
		for face := range 6 {
			for k := range 3 {
				cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
				cc = tmp
				if k%2 == 0 && face%3 != 0 {
					t.Edge8Move[i][face*3+k] = invalidMove
				} else {
					t.Edge8Move[i][face*3+k] = edge8(&cc)
				}
			}
			cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
			cc = tmp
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
			udsl := uint16(i / NumTwist)
			tw := uint16(i % NumTwist)
			for m := range uint8(cube.NumMoves) {
				newUDSlice := t.UDSliceMove[udsl][m]
				newTwist := t.TwistMove[tw][m]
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
			udsl := uint16(i / NumFlip)
			fl := uint16(i % NumFlip)
			for m := range uint8(cube.NumMoves) {
				newUDSlice := t.UDSliceMove[udsl][m]
				newFlip := t.FlipMove[fl][m]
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

var phase2MoveIndices [len(cube.Phase2Moves)]uint8

func init() {
	for i, m := range cube.Phase2Moves {
		phase2MoveIndices[i] = uint8(m)
	}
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
			e4 := uint16(i / NumCornerP)
			corner := uint16(i % NumCornerP)
			for _, m := range phase2MoveIndices {
				newEdge4 := t.Edge4Move[e4][m]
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
			e4 := uint16(i / NumEdge8)
			e8 := uint16(i % NumEdge8)
			for _, m := range phase2MoveIndices {
				newEdge4 := t.Edge4Move[e4][m]
				newEdge8 := t.Edge8Move[e8][m]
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
