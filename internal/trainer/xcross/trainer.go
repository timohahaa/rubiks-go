package xcross

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

// Trainer generates and solves xcross scrambles:
// cross (4 D-layer edges) + one F2L corner-edge pair.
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
		return errors.New("xcross: minLen must be >= 1")
	}
	if t.maxLen > absoluteMaxLen {
		return fmt.Errorf("xcross: maxLen must be <= %d", absoluteMaxLen)
	}
	if t.minLen > t.maxLen {
		return fmt.Errorf("xcross: minLen (%d) must be <= maxLen (%d)", t.minLen, t.maxLen)
	}
	if t.slot != nil {
		s := *t.slot
		if s < 0 || int(s) >= NumSlots {
			return fmt.Errorf("xcross: invalid slot %d", s)
		}
	}
	if t.rotation < RotNone || int(t.rotation) >= numRotations {
		return fmt.Errorf("xcross: invalid rotation %d", t.rotation)
	}
	if t.maxSolutions < 1 {
		return errors.New("xcross: maxSolutions must be >= 1")
	}
	return nil
}

func (t *Trainer) pickSlot() Slot {
	if t.slot != nil {
		return *t.slot
	}
	return Slot(rand.IntN(NumSlots))
}

const scrambleLen = 20

// GenerateScramble produces a random scramble whose optimal xcross
// solution length falls within the configured [minLen, maxLen] range.
// Use Solve to obtain solution(s) for the returned scramble.
func (t *Trainer) GenerateScramble() (Scramble, error) {
	tables := ensureTables()
	pt := ensurePruneTable(tables)
	slot := t.pickSlot()

	for {
		moves := randomScramble(scrambleLen)
		cc := applyScramble(moves, t.rotation)
		cc = conjugateForSlot(cc, slot)

		ce := crossEdgesCoord(&cc)
		corner := singleCornerCoord(&cc, canonicalSlot.slotCorner())
		edge := singleEdgeCoord(&cc, canonicalSlot.slotEdge())

		st := newSearchState(tables, pt, ce, corner, edge)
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
}

// Solve finds optimal xcross solutions for the given scramble.
// Returns up to maxSolutions solutions, shortest first.
func (t *Trainer) Solve(scramble Scramble) ([]cube.Solution, error) {
	tables := ensureTables()
	pt := ensurePruneTable(tables)

	cc := applyScramble(scramble.Moves, scramble.Rotation)
	cc = conjugateForSlot(cc, scramble.Slot)

	ce := crossEdgesCoord(&cc)
	corner := singleCornerCoord(&cc, canonicalSlot.slotCorner())
	edge := singleEdgeCoord(&cc, canonicalSlot.slotEdge())

	st := newSearchState(tables, pt, ce, corner, edge)
	sols, ok := st.solve(t.maxLen, t.maxSolutions)
	if !ok {
		return nil, errors.New("xcross: no solution found within maxLen")
	}

	k := scramble.Slot.yPower()
	if k != 0 {
		for i := range sols {
			for j := range sols[i].Moves {
				sols[i].Moves[j] = cube.RemapMoveByY(sols[i].Moves[j], k)
			}
		}
	}

	return sols, nil
}

// applyScramble applies the scramble moves and rotation to an identity cube.
func applyScramble(moves []cube.Move, rot Rotation) cube.CubieCube {
	cc := cube.IdentityCube()
	for _, m := range moves {
		cc = cc.Multiply(cube.AllMoves[m])
	}
	return cc.Multiply(rotationCubes[rot])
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

// randomScramble generates a random-move scramble with adjacency filtering.
func randomScramble(length int) []cube.Move {
	moves := make([]cube.Move, 0, length)
	for len(moves) < length {
		m := cube.Move(rand.IntN(cube.NumMoves))
		if len(moves) > 0 {
			prev := moves[len(moves)-1]
			if prev.Face() == m.Face() {
				continue
			}
			if len(moves) > 1 && moves[len(moves)-2].Face() == m.Face() &&
				(prev.Face() == m.Face()+3 || prev.Face()+3 == m.Face()) {
				continue
			}
		}
		moves = append(moves, m)
	}
	return moves
}

// Package-level lazy initialization of shared tables.

var (
	sharedMT     *moveTables
	sharedMTOnce sync.Once

	sharedPT     *pruneTable
	sharedPTOnce sync.Once
)

func ensureTables() *moveTables {
	sharedMTOnce.Do(func() {
		sharedMT = &moveTables{}
		sharedMT.generate()
	})
	return sharedMT
}

func ensurePruneTable(mt *moveTables) *pruneTable {
	sharedPTOnce.Do(func() {
		sc := canonicalSolved
		pt := buildPruneTable(mt, sc.CrossEdges, sc.Corner)
		sharedPT = &pt
	})
	return sharedPT
}
