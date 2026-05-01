package cube

import "fmt"

type Corner uint8

const (
	URF Corner = iota
	UFL
	ULB
	UBR
	DFR
	DLF
	DBL
	DRB
)

const NumCorners = 8

var cornerNames = [NumCorners]string{"URF", "UFL", "ULB", "UBR", "DFR", "DLF", "DBL", "DRB"}

func (c Corner) String() string {
	if c < NumCorners {
		return cornerNames[c]
	}
	return "?"
}

type Edge uint8

const (
	UR Edge = iota
	UF
	UL
	UB
	DR
	DF
	DL
	DB
	FR
	FL
	BL
	BR
)

const NumEdges = 12

var edgeNames = [NumEdges]string{"UR", "UF", "UL", "UB", "DR", "DF", "DL", "DB", "FR", "FL", "BL", "BR"}

func (e Edge) String() string {
	if e < NumEdges {
		return edgeNames[e]
	}
	return "?"
}

// CubieCube represents the cube at the cubie level.
// CP: corner permutation — which corner is at each position.
// CO: corner orientation — twist of each corner (0, 1, or 2).
// EP: edge permutation — which edge is at each position.
// EO: edge orientation — flip of each edge (0 or 1).
type CubieCube struct {
	CP [NumCorners]Corner
	CO [NumCorners]uint8
	EP [NumEdges]Edge
	EO [NumEdges]uint8
}

// IdentityCube returns the solved cube.
func IdentityCube() CubieCube {
	var c CubieCube
	for i := range NumCorners {
		c.CP[i] = Corner(i)
	}
	for i := range NumEdges {
		c.EP[i] = Edge(i)
	}
	return c
}

// Multiply applies move m to cube c: result = c * m.
// This is the fundamental composition operation.
// Corner orientation adds mod 3, edge orientation adds mod 2.
func (c CubieCube) Multiply(m CubieCube) CubieCube {
	var result CubieCube
	for i := range NumCorners {
		result.CP[i] = c.CP[m.CP[i]]
		co := c.CO[m.CP[i]] + m.CO[i]
		if co >= 3 {
			co -= 3
		}
		result.CO[i] = co
	}
	for i := range NumEdges {
		result.EP[i] = c.EP[m.EP[i]]
		result.EO[i] = (c.EO[m.EP[i]] + m.EO[i]) & 1
	}
	return result
}

// MultiplyInto writes the result of c * m into dst without allocating.
func (c *CubieCube) MultiplyInto(dst *CubieCube, m *CubieCube) {
	for i := range NumCorners {
		dst.CP[i] = c.CP[m.CP[i]]
		co := c.CO[m.CP[i]] + m.CO[i]
		if co >= 3 {
			co -= 3
		}
		dst.CO[i] = co
	}
	for i := range NumEdges {
		dst.EP[i] = c.EP[m.EP[i]]
		dst.EO[i] = (c.EO[m.EP[i]] + m.EO[i]) & 1
	}
}

// Conjugate returns rot * c * rot^{-1}.
func (c CubieCube) Conjugate(rot CubieCube) CubieCube {
	return rot.Multiply(c).Multiply(rot.Inverse())
}

// ApplyMoves applies a sequence of moves to the cube and returns the result.
func (c CubieCube) ApplyMoves(moves []Move) CubieCube {
	for _, m := range moves {
		c = c.Multiply(AllMoves[m])
	}
	return c
}

// Inverse returns the inverse of this cube permutation.
func (c CubieCube) Inverse() CubieCube {
	var inv CubieCube
	for i := range NumCorners {
		inv.CP[c.CP[i]] = Corner(i)
	}
	for i := range NumCorners {
		inv.CO[i] = (3 - c.CO[inv.CP[i]]) % 3
	}
	for i := range NumEdges {
		inv.EP[c.EP[i]] = Edge(i)
	}
	for i := range NumEdges {
		inv.EO[i] = c.EO[inv.EP[i]]
	}
	return inv
}

// Verify checks whether this CubieCube represents a valid cube state.
// Returns an error describing the problem, or nil if valid.
func (c CubieCube) Verify() error {
	if err := c.verifyCorners(); err != nil {
		return err
	}
	if err := c.verifyEdges(); err != nil {
		return err
	}
	if err := c.verifyParity(); err != nil {
		return err
	}
	return nil
}

func (c CubieCube) verifyCorners() error {
	var seen [NumCorners]bool
	orientSum := 0
	for i := range NumCorners {
		cp := c.CP[i]
		if cp >= NumCorners {
			return fmt.Errorf("invalid corner value %d at position %d", cp, i)
		}
		if seen[cp] {
			return fmt.Errorf("duplicate corner %d", cp)
		}
		seen[cp] = true
		if c.CO[i] > 2 {
			return fmt.Errorf("invalid corner orientation %d at position %d", c.CO[i], i)
		}
		orientSum += int(c.CO[i])
	}
	if orientSum%3 != 0 {
		return fmt.Errorf("corner orientation sum %d is not divisible by 3", orientSum)
	}
	return nil
}

func (c CubieCube) verifyEdges() error {
	var seen [NumEdges]bool
	orientSum := 0
	for i := range NumEdges {
		ep := c.EP[i]
		if ep >= NumEdges {
			return fmt.Errorf("invalid edge value %d at position %d", ep, i)
		}
		if seen[ep] {
			return fmt.Errorf("duplicate edge %d", ep)
		}
		seen[ep] = true
		if c.EO[i] > 1 {
			return fmt.Errorf("invalid edge orientation %d at position %d", c.EO[i], i)
		}
		orientSum += int(c.EO[i])
	}
	if orientSum%2 != 0 {
		return fmt.Errorf("edge orientation sum %d is not even", orientSum)
	}
	return nil
}

func (c CubieCube) verifyParity() error {
	cornerParity := permutationParity8(c.CP)
	edgeParity := permutationParity12(c.EP)
	if cornerParity != edgeParity {
		return fmt.Errorf("corner parity (%d) != edge parity (%d)", cornerParity, edgeParity)
	}
	return nil
}

func permutationParity8(perm [NumCorners]Corner) int {
	parity := 0
	for i := range NumCorners {
		for j := i + 1; j < NumCorners; j++ {
			if perm[i] > perm[j] {
				parity++
			}
		}
	}
	return parity % 2
}

func permutationParity12(perm [NumEdges]Edge) int {
	parity := 0
	for i := range NumEdges {
		for j := i + 1; j < NumEdges; j++ {
			if perm[i] > perm[j] {
				parity++
			}
		}
	}
	return parity % 2
}
