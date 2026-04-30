package xcross

import "github.com/timohahaa/rubiks-go/pkg/cube"

// Slot identifies one of the four F2L slots for xcross.
//
// Slot ordering here (FR=0, FL=1, BL=2, BR=3) differs from
// RubiksSolverDemo (BR=0, BL=1, FL=2, FR=3).
type Slot int

const (
	SlotFR Slot = iota
	SlotFL
	SlotBL
	SlotBR
)

const NumSlots = 4

var slotNames = [NumSlots]string{"FR", "FL", "BL", "BR"}

func (s Slot) String() string {
	if s >= 0 && int(s) < len(slotNames) {
		return slotNames[s]
	}
	return "?"
}

func (s Slot) slotEdge() cube.Edge {
	return [NumSlots]cube.Edge{cube.FR, cube.FL, cube.BL, cube.BR}[s]
}

func (s Slot) slotCorner() cube.Corner {
	return [NumSlots]cube.Corner{cube.DFR, cube.DLF, cube.DBL, cube.DRB}[s]
}
