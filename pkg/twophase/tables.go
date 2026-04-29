package twophase

import "sync"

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
// Multiple Solver instances share the same tables since they are read-only after generation.
func initTables() (*Tables, error) {
	sharedTablesOnce.Do(func() {
		sharedTables = &Tables{}
		sharedTablesErr = sharedTables.generate()
	})
	return sharedTables, sharedTablesErr
}

// Init pre-generates and caches all move and pruning tables.
// Optional — tables are lazily initialized on first Solve() call.
// Safe to call multiple times.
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

// TODO: implement table generation functions

func (t *Tables) generateTwistMove()   {}
func (t *Tables) generateFlipMove()    {}
func (t *Tables) generateUDSliceMove() {}
func (t *Tables) generateCornerMove()  {}
func (t *Tables) generateEdge4Move()   {}
func (t *Tables) generateEdge8Move()   {}

func (t *Tables) generateUDSliceTwistPrune() {}
func (t *Tables) generateUDSliceFlipPrune()  {}
func (t *Tables) generateEdge4CornerPrune()  {}
func (t *Tables) generateEdge4Edge8Prune()   {}
