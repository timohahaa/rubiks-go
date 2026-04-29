package twophase

// Coordinate bounds.
const (
	NumTwist   = 2187  // 3^7 corner orientations
	NumFlip    = 2048  // 2^11 edge orientations
	NumUDSlice = 495   // C(12,4) positions of FR/FL/BL/BR edges
	NumCornerP = 40320 // 8! corner permutations
	NumEdge4   = 24    // 4! UD-slice edge permutation
	NumEdge8   = 40320 // 8! non-UD-slice edge permutation
)

// CoordCube holds the coordinate-level representation used by the IDA* search.
type CoordCube struct {
	// Phase 1 coordinates
	Twist   uint16 // corner orientation: 0..2186
	Flip    uint16 // edge orientation: 0..2047
	UDSlice uint16 // position of FR,FL,BL,BR edges: 0..494

	// Phase 2 coordinates
	CornerP uint16 // corner permutation: 0..40319
	Edge4   uint16 // UD-slice edge permutation: 0..23
	Edge8   uint16 // non-UD-slice edge permutation: 0..40319
}

// Twist returns the corner orientation coordinate (0..2186).
// Encodes CO[0..6] in base 3; CO[7] is determined by the constraint sum(CO)%3==0.
func (c *CubieCube) Twist() uint16 {
	var twist uint16
	for i := range NumCorners - 1 {
		twist = twist*3 + uint16(c.CO[i])
	}
	return twist
}

// SetTwist sets the corner orientations from the twist coordinate.
func (c *CubieCube) SetTwist(twist uint16) {
	var sum uint8
	for i := NumCorners - 2; i >= 0; i-- {
		c.CO[i] = uint8(twist % 3)
		sum += c.CO[i]
		twist /= 3
	}
	c.CO[NumCorners-1] = (3 - sum%3) % 3
}

// Flip returns the edge orientation coordinate (0..2047).
// Encodes EO[0..10] in base 2; EO[11] is determined by the constraint sum(EO)%2==0.
func (c *CubieCube) Flip() uint16 {
	var flip uint16
	for i := range NumEdges - 1 {
		flip = flip*2 + uint16(c.EO[i])
	}
	return flip
}

// SetFlip sets the edge orientations from the flip coordinate.
func (c *CubieCube) SetFlip(flip uint16) {
	var sum uint8
	for i := NumEdges - 2; i >= 0; i-- {
		c.EO[i] = uint8(flip & 1)
		sum += c.EO[i]
		flip >>= 1
	}
	c.EO[NumEdges-1] = (2 - sum%2) % 2
}

// UDSlice returns the UDSlice coordinate (0..494).
// Encodes which 4 of the 12 edge positions hold FR, FL, BL, BR (without ordering).
func (c *CubieCube) UDSlice() uint16 {
	var coord uint16
	k := 3
	for i := NumEdges - 1; i >= 0; i-- {
		if c.EP[i] >= FR && c.EP[i] <= BR {
			coord += cnk(uint16(i), uint16(k))
			k--
		}
	}
	return coord
}

// SetUDSlice sets the edge permutation to place FR/FL/BL/BR at the positions
// determined by the UDSlice coordinate. Other edges keep identity order.
func (c *CubieCube) SetUDSlice(coord uint16) {
	udSliceEdges := [4]Edge{FR, FL, BL, BR}
	otherEdges := [8]Edge{UR, UF, UL, UB, DR, DF, DL, DB}

	// Mark which positions are UD-slice
	var isSlice [NumEdges]bool
	k := 3
	for i := NumEdges - 1; i >= 0; i-- {
		v := cnk(uint16(i), uint16(k))
		if coord >= v {
			isSlice[i] = true
			coord -= v
			k--
		}
	}

	sliceIdx := 0
	otherIdx := 0
	for i := range NumEdges {
		if isSlice[i] {
			c.EP[i] = udSliceEdges[sliceIdx]
			sliceIdx++
		} else {
			c.EP[i] = otherEdges[otherIdx]
			otherIdx++
		}
	}
}

// CornerPerm returns the corner permutation coordinate (0..40319).
func (c *CubieCube) CornerPerm() uint16 {
	var coord uint16
	for i := NumCorners - 1; i > 0; i-- {
		var count uint16
		for j := i - 1; j >= 0; j-- {
			if c.CP[j] > c.CP[i] {
				count++
			}
		}
		coord = (coord + count) * uint16(i)
	}
	return coord
}

// SetCornerPerm sets the corner permutation from the coordinate.
func (c *CubieCube) SetCornerPerm(coord uint16) {
	c.CP = [NumCorners]Corner{0, 1, 2, 3, 4, 5, 6, 7}
	for i := range NumCorners - 1 {
		k := int(coord) % (NumCorners - i)
		coord /= uint16(NumCorners - i)
		// Rotate elements from position i to i+k
		if k > 0 {
			tmp := c.CP[i+k]
			copy(c.CP[i+1:i+k+1], c.CP[i:i+k])
			c.CP[i] = tmp
		}
	}
}

// cnk computes "n choose k" for small values.
func cnk(n, k uint16) uint16 {
	if k > n {
		return 0
	}
	if k == 0 || k == n {
		return 1
	}
	if k > n-k {
		k = n - k
	}
	var result uint16 = 1
	for i := uint16(0); i < k; i++ {
		result = result * (n - i) / (i + 1)
	}
	return result
}
