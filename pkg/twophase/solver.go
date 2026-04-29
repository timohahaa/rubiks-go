package twophase

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrInvalidFacelets = errors.New("invalid facelet string")
	ErrUnsolvable      = errors.New("cube state is not solvable")
	ErrTimeout         = errors.New("solution not found within timeout/context")
)

const defaultMaxMoves = 21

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
func NewSolver(opts ...Option) (*Solver, error) {
	s := &Solver{maxMoves: defaultMaxMoves}
	for _, opt := range opts {
		opt(s)
	}
	tables, err := initTables()
	if err != nil {
		return nil, err
	}
	s.tables = tables
	return s, nil
}

// Solve finds a solution for the cube described by a 54-character facelets string.
// Respects context cancellation/deadline.
func (s *Solver) Solve(ctx context.Context, facelets string) (Solution, error) {
	cc, err := parseToCubie(facelets)
	if err != nil {
		return Solution{}, err
	}
	return s.search(ctx, cc, s.maxMoves)
}

// SolveBest iteratively finds shorter solutions until the context expires.
// Returns the shortest solution found.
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
		sol, err := s.search(ctx, cc, maxMoves)
		if err != nil {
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
		return CubieCube{}, ErrInvalidFacelets
	}
	if err := fc.Validate(); err != nil {
		return CubieCube{}, ErrInvalidFacelets
	}
	cc, err := fc.ToCubieCube()
	if err != nil {
		return CubieCube{}, ErrInvalidFacelets
	}
	if err := cc.Verify(); err != nil {
		return CubieCube{}, ErrUnsolvable
	}
	return cc, nil
}

// search performs IDA* two-phase search.
// TODO: implement the actual IDA* algorithm
func (s *Solver) search(ctx context.Context, cc CubieCube, maxMoves int) (Solution, error) {
	_ = ctx
	_ = cc
	_ = maxMoves
	return Solution{}, ErrTimeout
}

// Package-level convenience API using a lazily-initialized default solver.

var (
	defaultSolver     *Solver
	defaultSolverOnce sync.Once
	defaultSolverErr  error
)

func getDefaultSolver(maxMoves int) (*Solver, error) {
	defaultSolverOnce.Do(func() {
		defaultSolver, defaultSolverErr = NewSolver()
	})
	if defaultSolverErr != nil {
		return nil, defaultSolverErr
	}
	if maxMoves > 0 && maxMoves != defaultSolver.maxMoves {
		// Return a copy with different maxMoves but shared tables
		return &Solver{tables: defaultSolver.tables, maxMoves: maxMoves}, nil
	}
	return defaultSolver, nil
}

// Solve is a convenience function that uses a default solver.
func Solve(ctx context.Context, facelets string, maxMoves int) (Solution, error) {
	s, err := getDefaultSolver(maxMoves)
	if err != nil {
		return Solution{}, err
	}
	return s.Solve(ctx, facelets)
}

// SolveBest is a convenience function that uses a default solver.
func SolveBest(ctx context.Context, facelets string, maxMoves int) (Solution, error) {
	s, err := getDefaultSolver(maxMoves)
	if err != nil {
		return Solution{}, err
	}
	return s.SolveBest(ctx, facelets)
}
