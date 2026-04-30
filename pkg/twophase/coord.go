// Package twophase implements Kociemba's two-phase algorithm for solving
// Rubik's cube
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
// Value 0 means all four UD-slice edges are in their home positions (8..11).
func (c *CubieCube) UDSlice() uint16 {
	var coord uint16
	seen := 0
	for j := range NumEdges {
		if c.EP[j] >= FR && c.EP[j] <= BR {
			seen++
		} else if seen > 0 {
			coord += cnk(uint16(j), uint16(seen-1))
		}
	}
	return coord
}

// SetUDSlice sets the edge permutation to place FR/FL/BL/BR at the positions
// determined by the UDSlice coordinate. Other edges keep identity order.
func (c *CubieCube) SetUDSlice(coord uint16) {
	sliceEdges := [4]Edge{FR, FL, BL, BR}
	otherEdges := [8]Edge{UR, UF, UL, UB, DR, DF, DL, DB}

	var occupied [NumEdges]bool

	// Place slice edges using combinatorial decoding
	seen := 3
	for j := NumEdges - 1; j >= 0; j-- {
		v := cnk(uint16(j), uint16(seen))
		if int(coord)-int(v) < 0 {
			c.EP[j] = sliceEdges[seen]
			occupied[j] = true
			seen--
		} else {
			coord -= v
		}
	}

	// Fill remaining positions with non-slice edges
	x := 0
	for j := range NumEdges {
		if !occupied[j] {
			c.EP[j] = otherEdges[x]
			x++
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
	var corners [8]Corner
	for i := range 8 {
		corners[i] = Corner(i)
	}
	n := 8
	coeffs := [7]int{}
	for i := 1; i < 8; i++ {
		coeffs[i-1] = int(coord) % (i + 1)
		coord /= uint16(i + 1)
	}
	for i := 6; i >= 0; i-- {
		idx := i + 1 - coeffs[i]
		c.CP[i+1] = corners[idx]
		copy(corners[idx:n-1], corners[idx+1:n])
		n--
	}
	c.CP[0] = corners[0]
}

// Edge4 returns the UD-slice edge permutation coordinate (0..23).
// Encodes the permutation of edges FR, FL, BL, BR within positions 8..11
// using Lehmer code. Only meaningful when these edges are in the slice (phase 2).
func (c *CubieCube) Edge4() uint16 {
	var coord uint16
	for j := 3; j > 0; j-- {
		var s uint16
		for i := 0; i < j; i++ {
			if c.EP[8+i] > c.EP[8+j] {
				s++
			}
		}
		coord = uint16(j) * (coord + s)
	}
	return coord
}

// SetEdge4 sets the UD-slice edge permutation from the coordinate.
func (c *CubieCube) SetEdge4(coord uint16) {
	edges := [4]Edge{FR, FL, BL, BR}
	n := 4
	coeffs := [3]int{}
	for i := 1; i < 4; i++ {
		coeffs[i-1] = int(coord) % (i + 1)
		coord /= uint16(i + 1)
	}
	var perm [4]Edge
	for i := 2; i >= 0; i-- {
		idx := i + 1 - coeffs[i]
		perm[i+1] = edges[idx]
		copy(edges[idx:n-1], edges[idx+1:n])
		n--
	}
	perm[0] = edges[0]
	copy(c.EP[8:], perm[:])
}

// Edge8 returns the non-UD-slice edge permutation coordinate (0..40319).
// Encodes the permutation of edges UR..DB within positions 0..7
// using Lehmer code. Only meaningful in phase 2.
func (c *CubieCube) Edge8() uint16 {
	var coord uint16
	for j := 7; j > 0; j-- {
		var s uint16
		for i := 0; i < j; i++ {
			if c.EP[i] > c.EP[j] {
				s++
			}
		}
		coord = uint16(j) * (coord + s)
	}
	return coord
}

// SetEdge8 sets the non-UD-slice edge permutation from the coordinate.
func (c *CubieCube) SetEdge8(coord uint16) {
	edges := [8]Edge{UR, UF, UL, UB, DR, DF, DL, DB}
	n := 8
	coeffs := [7]int{}
	for i := 1; i < 8; i++ {
		coeffs[i-1] = int(coord) % (i + 1)
		coord /= uint16(i + 1)
	}
	var perm [8]Edge
	for i := 6; i >= 0; i-- {
		idx := i + 1 - coeffs[i]
		perm[i+1] = edges[idx]
		copy(edges[idx:n-1], edges[idx+1:n])
		n--
	}
	perm[0] = edges[0]
	copy(c.EP[:8], perm[:])
}

// NewCoordCube creates a CoordCube from a CubieCube by extracting all 6 coordinates.
func NewCoordCube(cc *CubieCube) CoordCube {
	return CoordCube{
		Twist:   cc.Twist(),
		Flip:    cc.Flip(),
		UDSlice: cc.UDSlice(),
		CornerP: cc.CornerPerm(),
		Edge4:   cc.Edge4(),
		Edge8:   cc.Edge8(),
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
