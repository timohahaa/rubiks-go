package xcross

import "github.com/timohahaa/rubiks-go/pkg/cube"

// Slot identifies one of the four F2L slots for xcross.
type Slot int

const (
	SlotFR Slot = iota
	SlotFL
	SlotBL
	SlotBR
)

var slotNames = [4]string{"FR", "FL", "BL", "BR"}

func (s Slot) String() string {
	if s >= 0 && int(s) < len(slotNames) {
		return slotNames[s]
	}
	return "?"
}

// slotEdge returns the F2L edge for this slot.
func (s Slot) slotEdge() cube.Edge {
	return [4]cube.Edge{cube.FR, cube.FL, cube.BL, cube.BR}[s]
}

// slotCorner returns the F2L corner for this slot.
func (s Slot) slotCorner() cube.Corner {
	return [4]cube.Corner{cube.DFR, cube.DLF, cube.DBL, cube.DRB}[s]
}

// Trainer solves and generates scrambles for the xcross substep:
// white cross (4 D-layer edges) + one F2L corner-edge pair.
type Trainer struct {
	slot Slot
}

// New creates an xcross Trainer for the given F2L slot.
func New(slot Slot) *Trainer {
	return &Trainer{slot: slot}
}

func (t *Trainer) Name() string {
	return "xcross-" + t.slot.String()
}

func (t *Trainer) Solve(_ []cube.Move) ([]cube.Move, error) {
	// TODO: implement xcross solver with custom move/pruning tables
	panic("xcross.Trainer.Solve not implemented")
}

func (t *Trainer) GenerateScramble(_ int) ([]cube.Move, []cube.Move, error) {
	// TODO: implement scramble generation from pruning table
	panic("xcross.Trainer.GenerateScramble not implemented")
}
