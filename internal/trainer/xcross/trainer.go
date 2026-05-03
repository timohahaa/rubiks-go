package xcross

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

var (
	ErrMinLength     = errors.New("xcross: minLen must be >= 1")
	ErrMaxLength     = fmt.Errorf("xcross: maxLen must be <= %d", absoluteMaxLen)
	ErrMinExceedsMax = errors.New("xcross: minLen must be <= maxLen")
	ErrMaxSolutions  = errors.New("xcross: maxSolutions must be >= 1")
	ErrInvalidSlot   = errors.New("xcross: invalid slot")
	ErrInvalidRot    = errors.New("xcross: invalid rotation")
	ErrNoScramble    = fmt.Errorf("xcross: no suitable scramble found after %d attempts", maxScrambleAttempts)
	ErrNoSolution    = errors.New("xcross: no solution found within maxLen")
)

// Trainer generates and solves xcross scrambles:
// cross (4 D-layer edges) + one F2L corner-edge pair.
//
// The first call to GenerateScramble or Solve lazily builds shared
// move tables (~219 MB) and a pruning table (~70 MB), totalling ~290 MB
// of heap. Subsequent calls reuse the same tables.
type Trainer struct {
	slot         *Slot // nil → random slot each GenerateScramble call
	rotation     Rotation
	minLen       int
	maxLen       int
	maxSolutions int
}

// New creates an xcross Trainer with the given options.
// Returns an error if the configuration is invalid.
func New(opts ...Option) (*Trainer, error) {
	t := &Trainer{
		rotation:     RotZ2,
		minLen:       defaultMinLen,
		maxLen:       defaultMaxLen,
		maxSolutions: defaultMaxSolCount,
	}
	for _, o := range opts {
		o(t)
	}
	if err := t.validate(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Trainer) validate() error {
	if t.minLen < 1 {
		return ErrMinLength
	}
	if t.maxLen > absoluteMaxLen {
		return ErrMaxLength
	}
	if t.minLen > t.maxLen {
		return ErrMinExceedsMax
	}
	if t.slot != nil {
		s := *t.slot
		if s < 0 || int(s) >= NumSlots {
			return ErrInvalidSlot
		}
	}
	if t.rotation < RotNone || int(t.rotation) >= NumRotations {
		return ErrInvalidRot
	}
	if t.maxSolutions < 1 {
		return ErrMaxSolutions
	}
	return nil
}

func (t *Trainer) pickSlot() Slot {
	if t.slot != nil {
		return *t.slot
	}
	return Slot(rand.IntN(NumSlots))
}

const (
	scrambleLen         = 20
	maxScrambleAttempts = 100_000
)

// GenerateScramble produces a random scramble whose optimal xcross
// solution length falls within the configured [minLen, maxLen] range.
// Use Solve to obtain solution(s) for the returned scramble.
func (t *Trainer) GenerateScramble() (Scramble, error) {
	tables, pt := ensureAllTables()
	slot := t.pickSlot()

	for range maxScrambleAttempts {
		moves := cube.RandomScramble(scrambleLen)
		cc := applyScramble(moves, t.rotation)
		cc = conjugateForSlot(cc, slot)

		xe := xcrossEdgesCoord(&cc)
		corner := singleCornerCoord(&cc, canonicalSlot.slotCorner())

		st := newSearchState(tables, pt, xe, corner)
		sols, ok := st.solve(t.maxLen, 1)
		if !ok || sols[0].Len() < t.minLen {
			continue
		}

		return Scramble{
			Moves:    moves,
			Slot:     slot,
			Rotation: t.rotation,
		}, nil
	}
	return Scramble{}, ErrNoScramble
}

// Solve finds optimal xcross solutions for the given scramble.
// Returns up to maxSolutions solutions, shortest first.
func (t *Trainer) Solve(scramble Scramble) ([]cube.Solution, error) {
	tables, pt := ensureAllTables()

	cc := applyScramble(scramble.Moves, scramble.Rotation)
	cc = conjugateForSlot(cc, scramble.Slot)

	xe := xcrossEdgesCoord(&cc)
	corner := singleCornerCoord(&cc, canonicalSlot.slotCorner())

	st := newSearchState(tables, pt, xe, corner)
	sols, ok := st.solve(t.maxLen, t.maxSolutions)
	if !ok {
		return nil, ErrNoSolution
	}

	k := scramble.Slot.yPower()
	if k != 0 {
		for i := range sols {
			for j := range sols[i].Moves {
				sols[i].Moves[j] = cube.RemapMove(sols[i].Moves[j], yPow[k])
			}
		}
	}

	return sols, nil
}

// applyScramble applies the scramble moves and rotation to an identity cube.
func applyScramble(moves []cube.Move, rot Rotation) cube.CubieCube {
	return cube.IdentityCube().ApplyMoves(moves).Conjugate(rotationCubes[rot])
}

// conjugateForSlot applies y-rotation conjugation so the target slot
// maps to the canonical BL slot: S' = y^{-k} * S * y^k.
func conjugateForSlot(cc cube.CubieCube, slot Slot) cube.CubieCube {
	k := slot.yPower()
	if k == 0 {
		return cc
	}
	return yPowInv[k].Multiply(cc).Multiply(yPow[k])
}

// Package-level lazy initialization of shared tables.

var (
	sharedMT   *moveTables
	sharedPT   *pruneTable
	sharedOnce sync.Once
)

// EnsureAllTables eagerly builds the shared move and pruning tables.
// Safe to call multiple times; tables are built only once.
func EnsureAllTables() {
	ensureAllTables()
}

func ensureAllTables() (*moveTables, *pruneTable) {
	sharedOnce.Do(func() {
		sharedMT = &moveTables{}
		sharedMT.generate()
		sc := canonicalSolved
		pt := buildPruneTable(sharedMT, sc.XcrossEdges, sc.Corner)
		sharedPT = &pt
	})
	return sharedMT, sharedPT
}
