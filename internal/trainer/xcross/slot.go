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

// canonicalSlot is the slot used internally for all solve operations.
// Other slots are reduced to this via y-rotation conjugation.
const canonicalSlot = SlotBL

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

// yPower returns k such that y^k maps this slot to canonicalSlot (BL).
// Slot cycle under y: FR→BR→BL→FL→FR.
func (s Slot) yPower() int {
	return [NumSlots]int{2, 3, 0, 1}[s] // FR→y²→BL, FL→y³→BL, BL→y⁰, BR→y¹→BL
}

// Precomputed y-rotation CubieCubes and their inverses.
// yPow[k]    = y^k   (y^0 = identity)
// yPowInv[k] = y^{-k}
var (
	yPow    [4]cube.CubieCube
	yPowInv [4]cube.CubieCube
)

func init() {
	yPow[0] = cube.IdentityCube()
	for k := 1; k < 4; k++ {
		yPow[k] = yPow[k-1].Multiply(cube.RotY)
	}
	for k := range 4 {
		yPowInv[k] = yPow[k].Inverse()
	}
}
