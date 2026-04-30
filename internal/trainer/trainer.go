package trainer

import "github.com/timohahaa/rubiks-go/pkg/cube"

// Scramble holds a generated scramble together with its optimal solution.
type Scramble struct {
	Moves    []cube.Move
	Solution []cube.Move
}

// Trainer generates scrambles and finds optimal solutions
// for a specific substep (cross, xcross, F2L pair, etc.).
type Trainer interface {
	// Name returns the trainer name (e.g. "xcross-FR").
	Name() string

	// Solve finds the optimal solution for the given scramble.
	Solve(scramble []cube.Move) ([]cube.Move, error)

	// GenerateScramble creates a scramble whose optimal solution
	// has exactly solutionLen moves.
	GenerateScramble(solutionLen int) (Scramble, error)
}
