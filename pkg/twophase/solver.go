package twophase

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

var (
	ErrInvalidFacelets = errors.New("invalid facelet string")
	ErrUnsolvable      = errors.New("cube state is not solvable")
	ErrNoSolution      = errors.New("no solution within move limit")
)

const defaultMaxMoves = 21
const maxSearchDepth = 32

const searchNotFound = -1

// Only check context cancellation at the top levels of the search tree to
// avoid per-node overhead while still responding to cancellation promptly.
const contextCheckMaxDepth = 1

func isUDFace(face int) bool { return face%3 == 0 }

// Solver holds precomputed tables and configuration for solving cubes.
type Solver struct {
	tables   *Tables
	maxMoves int
}

// Option configures a Solver.
type Option func(*Solver)

// WithMaxMoves sets the maximum solution length.
// Default is 21 (sufficient for any valid cube).
func WithMaxMoves(n int) Option {
	return func(s *Solver) {
		if n > 0 {
			s.maxMoves = n
		}
	}
}

// NewSolver creates a Solver, generating move/pruning tables.
// This may take a few seconds on first call.
func NewSolver(opts ...Option) *Solver {
	s := &Solver{maxMoves: defaultMaxMoves}
	for _, opt := range opts {
		opt(s)
	}
	s.tables = initTables()
	return s
}

// Solve finds a solution for the cube described by a 54-character facelets string.
func (s *Solver) Solve(ctx context.Context, facelets string) (cube.Solution, error) {
	cc, err := parseToCubie(facelets)
	if err != nil {
		return cube.Solution{}, err
	}
	return s.solve(ctx, cc)
}

// SolveBest iteratively finds shorter solutions until the context expires.
func (s *Solver) SolveBest(ctx context.Context, facelets string) (cube.Solution, error) {
	cc, err := parseToCubie(facelets)
	if err != nil {
		return cube.Solution{}, err
	}

	var best cube.Solution
	maxMoves := s.maxMoves

	for maxMoves > 0 {
		if ctx.Err() != nil {
			break
		}
		sol, solErr := s.solveWithMax(ctx, cc, maxMoves)
		if solErr != nil {
			break
		}
		best = sol
		maxMoves = sol.Len() - 1
	}

	if best.Len() == 0 {
		if err := ctx.Err(); err != nil {
			return cube.Solution{}, fmt.Errorf("solve: %w", err)
		}
		return cube.Solution{}, ErrNoSolution
	}
	return best, nil
}

func parseToCubie(facelets string) (cube.CubieCube, error) {
	fc, err := cube.ParseFaceCube(facelets)
	if err != nil {
		return cube.CubieCube{}, fmt.Errorf("%w: %w", ErrInvalidFacelets, err)
	}
	if err := fc.Validate(); err != nil {
		return cube.CubieCube{}, fmt.Errorf("%w: %w", ErrInvalidFacelets, err)
	}
	cc, err := fc.ToCubieCube()
	if err != nil {
		return cube.CubieCube{}, fmt.Errorf("%w: %w", ErrInvalidFacelets, err)
	}
	if err := cc.Verify(); err != nil {
		return cube.CubieCube{}, fmt.Errorf("%w: %w", ErrUnsolvable, err)
	}
	return cc, nil
}

func (s *Solver) solve(ctx context.Context, cc cube.CubieCube) (cube.Solution, error) {
	return s.solveWithMax(ctx, cc, s.maxMoves)
}

func (s *Solver) solveWithMax(ctx context.Context, cc cube.CubieCube, maxMoves int) (cube.Solution, error) {
	st := newSearchState(s.tables, cc, maxMoves)

	for depth := 0; depth <= maxMoves; depth++ {
		if err := ctx.Err(); err != nil {
			return cube.Solution{}, fmt.Errorf("solve: %w", err)
		}
		n := st.phase1Search(ctx, 0, depth)
		if n >= 0 {
			return st.buildSolution(n), nil
		}
		if err := ctx.Err(); err != nil {
			return cube.Solution{}, fmt.Errorf("solve: %w", err)
		}
	}
	return cube.Solution{}, ErrNoSolution
}

// searchState holds all working state for the IDA* search.
type searchState struct {
	tables   *Tables
	cc       cube.CubieCube
	maxMoves int

	axis  [maxSearchDepth]int
	power [maxSearchDepth]int

	// Phase 1 coordinates at each depth
	twistAt   [maxSearchDepth]uint16
	flipAt    [maxSearchDepth]uint16
	udSliceAt [maxSearchDepth]uint16

	// Phase 2 coordinates at each depth
	cornerAt [maxSearchDepth]uint16
	edge4At  [maxSearchDepth]uint16
	edge8At  [maxSearchDepth]uint16

	minDist1 [maxSearchDepth]uint8
	minDist2 [maxSearchDepth]uint8
}

func newSearchState(tables *Tables, cc cube.CubieCube, maxMoves int) *searchState {
	st := &searchState{
		tables:   tables,
		cc:       cc,
		maxMoves: maxMoves,
	}
	coord := newCoordCube(&cc)
	st.twistAt[0] = coord.twist
	st.flipAt[0] = coord.flip
	st.udSliceAt[0] = coord.udSlice
	st.cornerAt[0] = coord.cornerP
	st.edge4At[0] = coord.edge4
	st.edge8At[0] = coord.edge8
	st.minDist1[0] = st.phase1Cost(0)
	return st
}

func (st *searchState) phase1Cost(n int) uint8 {
	idx1 := int(st.udSliceAt[n])*NumTwist + int(st.twistAt[n])
	idx2 := int(st.udSliceAt[n])*NumFlip + int(st.flipAt[n])
	d1 := st.tables.UDSliceTwistPrune[idx1]
	d2 := st.tables.UDSliceFlipPrune[idx2]
	if d1 > d2 {
		return d1
	}
	return d2
}

func (st *searchState) phase2Cost(n int) uint8 {
	idx1 := int(st.edge4At[n])*NumCornerP + int(st.cornerAt[n])
	idx2 := int(st.edge4At[n])*NumEdge8 + int(st.edge8At[n])
	d1 := st.tables.Edge4CornerPrune[idx1]
	d2 := st.tables.Edge4Edge8Prune[idx2]
	if d1 > d2 {
		return d1
	}
	return d2
}

func (st *searchState) phase1Search(ctx context.Context, n, depth int) int {
	if st.minDist1[n] == 0 {
		return st.phase2Init(ctx, n)
	}
	if int(st.minDist1[n]) > depth {
		return searchNotFound
	}
	if n <= contextCheckMaxDepth && ctx.Err() != nil {
		return searchNotFound
	}

	for face := range 6 {
		if n > 0 {
			prev := st.axis[n-1]
			if prev == face || cube.AreOppositeFaces(prev, face) {
				continue
			}
		}
		for power := 1; power <= 3; power++ {
			mv := face*3 + power - 1
			st.axis[n] = face
			st.power[n] = power

			st.twistAt[n+1] = st.tables.TwistMove[st.twistAt[n]][mv]
			st.flipAt[n+1] = st.tables.FlipMove[st.flipAt[n]][mv]
			st.udSliceAt[n+1] = st.tables.UDSliceMove[st.udSliceAt[n]][mv]
			st.minDist1[n+1] = st.phase1Cost(n + 1)

			result := st.phase1Search(ctx, n+1, depth-1)
			if result >= 0 {
				return result
			}
		}
	}
	return searchNotFound
}

func (st *searchState) phase2Init(ctx context.Context, n int) int {
	cc := st.cc
	var tmp cube.CubieCube
	for i := range n {
		mv := &cube.AllMoves[st.axis[i]*3+st.power[i]-1]
		cc.MultiplyInto(&tmp, mv)
		cc = tmp
	}
	st.cornerAt[n] = cornerPerm(&cc)
	st.edge4At[n] = edge4(&cc)
	st.edge8At[n] = edge8(&cc)
	st.minDist2[n] = st.phase2Cost(n)

	remaining := st.maxMoves - n
	for depth := range remaining + 1 {
		if ctx.Err() != nil {
			return searchNotFound
		}
		result := st.phase2Search(n, depth)
		if result >= 0 {
			return result
		}
	}
	return searchNotFound
}

func (st *searchState) phase2Search(n, depth int) int {
	if st.minDist2[n] == 0 {
		return n
	}
	if int(st.minDist2[n]) > depth {
		return searchNotFound
	}

	for face := range 6 {
		if n > 0 {
			prev := st.axis[n-1]
			if prev == face || cube.AreOppositeFaces(prev, face) {
				continue
			}
		}
		for power := 1; power <= 3; power++ {
			if !isUDFace(face) && power != 2 {
				continue
			}
			mv := face*3 + power - 1
			st.axis[n] = face
			st.power[n] = power

			st.edge4At[n+1] = st.tables.Edge4Move[st.edge4At[n]][mv]
			st.edge8At[n+1] = st.tables.Edge8Move[st.edge8At[n]][mv]
			st.cornerAt[n+1] = st.tables.CornerMove[st.cornerAt[n]][mv]
			st.minDist2[n+1] = st.phase2Cost(n + 1)

			result := st.phase2Search(n+1, depth-1)
			if result >= 0 {
				return result
			}
		}
	}
	return searchNotFound
}

func (st *searchState) buildSolution(length int) cube.Solution {
	sol := cube.Solution{Moves: make([]cube.Move, length)}
	for i := range length {
		sol.Moves[i] = cube.Move(st.axis[i]*3 + st.power[i] - 1)
	}
	return sol
}

// Package-level convenience API using a lazily-initialized default solver.

var (
	defaultSolver     *Solver
	defaultSolverOnce sync.Once
)

func getDefaultSolver(maxMoves int) *Solver {
	defaultSolverOnce.Do(func() {
		defaultSolver = NewSolver()
	})
	if maxMoves > 0 && maxMoves != defaultSolver.maxMoves {
		return &Solver{tables: defaultSolver.tables, maxMoves: maxMoves}
	}
	return defaultSolver
}

// Solve is a convenience function that uses a default solver.
func Solve(ctx context.Context, facelets string, maxMoves int) (cube.Solution, error) {
	return getDefaultSolver(maxMoves).Solve(ctx, facelets)
}

// SolveBest is a convenience function that uses a default solver.
func SolveBest(ctx context.Context, facelets string, maxMoves int) (cube.Solution, error) {
	return getDefaultSolver(maxMoves).SolveBest(ctx, facelets)
}
