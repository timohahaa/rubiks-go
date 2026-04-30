package twophase

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrInvalidFacelets = errors.New("invalid facelet string")
	ErrUnsolvable      = errors.New("cube state is not solvable")
	ErrTimeout         = errors.New("solution not found within timeout/context")
)

const defaultMaxMoves = 21
const maxSearchDepth = 32

const (
	searchNotFound = -1
	searchTimeout  = -2
)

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
func (s *Solver) Solve(ctx context.Context, facelets string) (Solution, error) {
	cc, err := parseToCubie(facelets)
	if err != nil {
		return Solution{}, err
	}
	return s.solve(ctx, cc)
}

// SolveBest iteratively finds shorter solutions until the context expires.
func (s *Solver) SolveBest(ctx context.Context, facelets string) (Solution, error) {
	cc, err := parseToCubie(facelets)
	if err != nil {
		return Solution{}, err
	}

	var best Solution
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
		return Solution{}, ErrTimeout
	}
	return best, nil
}

func parseToCubie(facelets string) (CubieCube, error) {
	fc, err := ParseFaceCube(facelets)
	if err != nil {
		return CubieCube{}, fmt.Errorf("%w: %w", ErrInvalidFacelets, err)
	}
	if err := fc.Validate(); err != nil {
		return CubieCube{}, fmt.Errorf("%w: %w", ErrInvalidFacelets, err)
	}
	cc, err := fc.ToCubieCube()
	if err != nil {
		return CubieCube{}, fmt.Errorf("%w: %w", ErrInvalidFacelets, err)
	}
	if err := cc.Verify(); err != nil {
		return CubieCube{}, fmt.Errorf("%w: %w", ErrUnsolvable, err)
	}
	return cc, nil
}

func (s *Solver) solve(ctx context.Context, cc CubieCube) (Solution, error) {
	return s.solveWithMax(ctx, cc, s.maxMoves)
}

func (s *Solver) solveWithMax(ctx context.Context, cc CubieCube, maxMoves int) (Solution, error) {
	st := newSearchState(s.tables, cc, maxMoves)

	for depth := 0; depth <= maxMoves; depth++ {
		if ctx.Err() != nil {
			return Solution{}, ErrTimeout
		}
		n := st.phase1Search(ctx, 0, depth)
		if n >= 0 {
			return st.buildSolution(n), nil
		}
		if n == searchTimeout {
			return Solution{}, ErrTimeout
		}
	}
	return Solution{}, ErrTimeout
}

// searchState holds all working state for the IDA* search.
type searchState struct {
	tables   *Tables
	cube     CubieCube
	maxMoves int

	axis  [maxSearchDepth]int
	power [maxSearchDepth]int

	// Phase 1 coordinates at each depth
	twist   [maxSearchDepth]uint16
	flip    [maxSearchDepth]uint16
	udslice [maxSearchDepth]uint16

	// Phase 2 coordinates at each depth
	corner [maxSearchDepth]uint16
	edge4  [maxSearchDepth]uint16
	edge8  [maxSearchDepth]uint16

	minDist1 [maxSearchDepth]uint8
	minDist2 [maxSearchDepth]uint8
}

func newSearchState(tables *Tables, cc CubieCube, maxMoves int) *searchState {
	st := &searchState{
		tables:   tables,
		cube:     cc,
		maxMoves: maxMoves,
	}
	coord := NewCoordCube(&cc)
	st.twist[0] = coord.Twist
	st.flip[0] = coord.Flip
	st.udslice[0] = coord.UDSlice
	st.corner[0] = coord.CornerP
	st.edge4[0] = coord.Edge4
	st.edge8[0] = coord.Edge8
	st.minDist1[0] = st.phase1Cost(0)
	return st
}

func (st *searchState) phase1Cost(n int) uint8 {
	idx1 := int(st.udslice[n])*NumTwist + int(st.twist[n])
	idx2 := int(st.udslice[n])*NumFlip + int(st.flip[n])
	d1 := st.tables.UDSliceTwistPrune[idx1]
	d2 := st.tables.UDSliceFlipPrune[idx2]
	if d1 > d2 {
		return d1
	}
	return d2
}

func (st *searchState) phase2Cost(n int) uint8 {
	idx1 := int(st.edge4[n])*NumCornerP + int(st.corner[n])
	idx2 := int(st.edge4[n])*NumEdge8 + int(st.edge8[n])
	d1 := st.tables.Edge4CornerPrune[idx1]
	d2 := st.tables.Edge4Edge8Prune[idx2]
	if d1 > d2 {
		return d1
	}
	return d2
}

func (st *searchState) phase1Search(ctx context.Context, n, depth int) int {
	if ctx.Err() != nil {
		return searchTimeout
	}
	if st.minDist1[n] == 0 {
		return st.phase2Init(ctx, n)
	}
	if int(st.minDist1[n]) > depth {
		return searchNotFound
	}

	for face := range 6 {
		if n > 0 {
			prev := st.axis[n-1]
			if prev == face || prev == face+3 {
				continue
			}
		}
		for power := 1; power <= 3; power++ {
			mv := face*3 + power - 1
			st.axis[n] = face
			st.power[n] = power

			st.twist[n+1] = st.tables.TwistMove[st.twist[n]][mv]
			st.flip[n+1] = st.tables.FlipMove[st.flip[n]][mv]
			st.udslice[n+1] = st.tables.UDSliceMove[st.udslice[n]][mv]
			st.minDist1[n+1] = st.phase1Cost(n + 1)

			result := st.phase1Search(ctx, n+1, depth-1)
			if result >= 0 {
				return result
			}
			if result == searchTimeout {
				return searchTimeout
			}
		}
	}
	return searchNotFound
}

func (st *searchState) phase2Init(ctx context.Context, n int) int {
	if ctx.Err() != nil {
		return searchTimeout
	}

	// Replay phase 1 moves on the original CubieCube to get exact phase 2 state
	cc := st.cube
	var tmp CubieCube
	for i := range n {
		mv := &AllMoves[st.axis[i]*3+st.power[i]-1]
		cc.MultiplyInto(&tmp, mv)
		cc = tmp
	}
	st.corner[n] = cc.CornerPerm()
	st.edge4[n] = cc.Edge4()
	st.edge8[n] = cc.Edge8()
	st.minDist2[n] = st.phase2Cost(n)

	remaining := st.maxMoves - n
	for depth := range remaining + 1 {
		result := st.phase2Search(ctx, n, depth)
		if result >= 0 {
			return result
		}
		if result == searchTimeout {
			return searchTimeout
		}
	}
	return searchNotFound
}

func (st *searchState) phase2Search(ctx context.Context, n, depth int) int {
	if st.minDist2[n] == 0 {
		return n
	}
	if int(st.minDist2[n]) > depth {
		return searchNotFound
	}
	if ctx.Err() != nil {
		return searchTimeout
	}

	for face := range 6 {
		if n > 0 {
			prev := st.axis[n-1]
			if prev == face || prev == face+3 {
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

			st.edge4[n+1] = st.tables.Edge4Move[st.edge4[n]][mv]
			st.edge8[n+1] = st.tables.Edge8Move[st.edge8[n]][mv]
			st.corner[n+1] = st.tables.CornerMove[st.corner[n]][mv]
			st.minDist2[n+1] = st.phase2Cost(n + 1)

			result := st.phase2Search(ctx, n+1, depth-1)
			if result >= 0 {
				return result
			}
			if result == searchTimeout {
				return searchTimeout
			}
		}
	}
	return searchNotFound
}

func (st *searchState) buildSolution(length int) Solution {
	sol := Solution{Moves: make([]Move, length)}
	for i := range length {
		sol.Moves[i] = Move(st.axis[i]*3 + st.power[i] - 1)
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
func Solve(ctx context.Context, facelets string, maxMoves int) (Solution, error) {
	return getDefaultSolver(maxMoves).Solve(ctx, facelets)
}

// SolveBest is a convenience function that uses a default solver.
func SolveBest(ctx context.Context, facelets string, maxMoves int) (Solution, error) {
	return getDefaultSolver(maxMoves).SolveBest(ctx, facelets)
}
