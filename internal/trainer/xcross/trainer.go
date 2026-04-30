package xcross

import (
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

// Trainer generates and solves xcross scrambles:
// cross (4 D-layer edges) + one F2L corner-edge pair.
type Trainer struct {
	slot     *Slot // nil → random slot each GenerateScramble call
	rotation Rotation
	minLen   int
	maxLen   int
}

// New creates an xcross Trainer with the given options.
// Returns an error if the configuration is invalid.
func New(opts ...Option) (*Trainer, error) {
	t := &Trainer{
		rotation: RotZ2,
		minLen:   defaultMinLen,
		maxLen:   defaultMaxLen,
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
	return nil
}

func (t *Trainer) pickSlot() Slot {
	if t.slot != nil {
		return *t.slot
	}
	return Slot(rand.IntN(NumSlots))
}

// GenerateScramble produces a random scramble whose optimal xcross
// solution length falls within the configured [minLen, maxLen] range.
func (t *Trainer) GenerateScramble() (Scramble, error) {
	// TODO: implement scramble generation from pruning tables
	panic("xcross.Trainer.GenerateScramble not implemented")
}

// Solve finds the optimal xcross solution for the given scramble moves.
func (t *Trainer) Solve(scramble []cube.Move) (cube.Solution, error) {
	// TODO: implement xcross solver with custom move/pruning tables
	panic("xcross.Trainer.Solve not implemented")
}
