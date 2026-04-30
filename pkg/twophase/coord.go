// Package twophase implements Kociemba's two-phase algorithm for solving
// Rubik's cube
package twophase

import "github.com/timohahaa/rubiks-go/pkg/cube"

// Coordinate bounds.
const (
	NumTwist   = 2187  // 3^7 corner orientations
	NumFlip    = 2048  // 2^11 edge orientations
	NumUDSlice = 495   // C(12,4) positions of FR/FL/BL/BR edges
	NumCornerP = 40320 // 8! corner permutations
	NumEdge4   = 24    // 4! UD-slice edge permutation
	NumEdge8   = 40320 // 8! non-UD-slice edge permutation
)

// coordCube holds the coordinate-level representation used by the IDA* search.
type coordCube struct {
	twist   uint16 // corner orientation: 0..2186
	flip    uint16 // edge orientation: 0..2047
	udSlice uint16 // position of FR,FL,BL,BR edges: 0..494

	cornerP uint16 // corner permutation: 0..40319
	edge4   uint16 // UD-slice edge permutation: 0..23
	edge8   uint16 // non-UD-slice edge permutation: 0..40319
}

// twist returns the corner orientation coordinate (0..2186).
// Encodes CO[0..6] in base 3; CO[7] is determined by the constraint sum(CO)%3==0.
func twist(c *cube.CubieCube) uint16 {
	var t uint16
	for i := range cube.NumCorners - 1 {
		t = t*3 + uint16(c.CO[i])
	}
	return t
}

// setTwist sets the corner orientations from the twist coordinate.
func setTwist(c *cube.CubieCube, tw uint16) {
	var sum uint8
	for i := cube.NumCorners - 2; i >= 0; i-- {
		c.CO[i] = uint8(tw % 3)
		sum += c.CO[i]
		tw /= 3
	}
	c.CO[cube.NumCorners-1] = (3 - sum%3) % 3
}

// flip returns the edge orientation coordinate (0..2047).
// Encodes EO[0..10] in base 2; EO[11] is determined by the constraint sum(EO)%2==0.
func flip(c *cube.CubieCube) uint16 {
	var f uint16
	for i := range cube.NumEdges - 1 {
		f = f*2 + uint16(c.EO[i])
	}
	return f
}

// setFlip sets the edge orientations from the flip coordinate.
func setFlip(c *cube.CubieCube, fl uint16) {
	var sum uint8
	for i := cube.NumEdges - 2; i >= 0; i-- {
		c.EO[i] = uint8(fl & 1)
		sum += c.EO[i]
		fl >>= 1
	}
	c.EO[cube.NumEdges-1] = (2 - sum%2) % 2
}

// udSlice returns the UDSlice coordinate (0..494).
// Encodes which 4 of the 12 edge positions hold FR, FL, BL, BR (without ordering).
// Value 0 means all four UD-slice edges are in their home positions (8..11).
func udSlice(c *cube.CubieCube) uint16 {
	var coord uint16
	seen := 0
	for j := range cube.NumEdges {
		if c.EP[j] >= cube.FR && c.EP[j] <= cube.BR {
			seen++
		} else if seen > 0 {
			coord += cnk(uint16(j), uint16(seen-1))
		}
	}
	return coord
}

// setUDSlice sets the edge permutation to place FR/FL/BL/BR at the positions
// determined by the UDSlice coordinate. Other edges keep identity order.
func setUDSlice(c *cube.CubieCube, coord uint16) {
	sliceEdges := [4]cube.Edge{cube.FR, cube.FL, cube.BL, cube.BR}
	otherEdges := [8]cube.Edge{cube.UR, cube.UF, cube.UL, cube.UB, cube.DR, cube.DF, cube.DL, cube.DB}

	var occupied [cube.NumEdges]bool

	seen := 3
	for j := cube.NumEdges - 1; j >= 0; j-- {
		v := cnk(uint16(j), uint16(seen))
		if int(coord)-int(v) < 0 {
			c.EP[j] = sliceEdges[seen]
			occupied[j] = true
			seen--
		} else {
			coord -= v
		}
	}

	x := 0
	for j := range cube.NumEdges {
		if !occupied[j] {
			c.EP[j] = otherEdges[x]
			x++
		}
	}
}

// cornerPerm returns the corner permutation coordinate (0..40319).
func cornerPerm(c *cube.CubieCube) uint16 {
	var coord uint16
	for i := cube.NumCorners - 1; i > 0; i-- {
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

// setCornerPerm sets the corner permutation from the coordinate.
func setCornerPerm(c *cube.CubieCube, coord uint16) {
	var corners [8]cube.Corner
	for i := range 8 {
		corners[i] = cube.Corner(i)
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

// edge4 returns the UD-slice edge permutation coordinate (0..23).
// Encodes the permutation of edges FR, FL, BL, BR within positions 8..11
// using Lehmer code. Only meaningful when these edges are in the slice (phase 2).
func edge4(c *cube.CubieCube) uint16 {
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

// setEdge4 sets the UD-slice edge permutation from the coordinate.
func setEdge4(c *cube.CubieCube, coord uint16) {
	edges := [4]cube.Edge{cube.FR, cube.FL, cube.BL, cube.BR}
	n := 4
	coeffs := [3]int{}
	for i := 1; i < 4; i++ {
		coeffs[i-1] = int(coord) % (i + 1)
		coord /= uint16(i + 1)
	}
	var perm [4]cube.Edge
	for i := 2; i >= 0; i-- {
		idx := i + 1 - coeffs[i]
		perm[i+1] = edges[idx]
		copy(edges[idx:n-1], edges[idx+1:n])
		n--
	}
	perm[0] = edges[0]
	copy(c.EP[8:], perm[:])
}

// edge8 returns the non-UD-slice edge permutation coordinate (0..40319).
// Encodes the permutation of edges UR..DB within positions 0..7
// using Lehmer code. Only meaningful in phase 2.
func edge8(c *cube.CubieCube) uint16 {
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

// setEdge8 sets the non-UD-slice edge permutation from the coordinate.
func setEdge8(c *cube.CubieCube, coord uint16) {
	edges := [8]cube.Edge{cube.UR, cube.UF, cube.UL, cube.UB, cube.DR, cube.DF, cube.DL, cube.DB}
	n := 8
	coeffs := [7]int{}
	for i := 1; i < 8; i++ {
		coeffs[i-1] = int(coord) % (i + 1)
		coord /= uint16(i + 1)
	}
	var perm [8]cube.Edge
	for i := 6; i >= 0; i-- {
		idx := i + 1 - coeffs[i]
		perm[i+1] = edges[idx]
		copy(edges[idx:n-1], edges[idx+1:n])
		n--
	}
	perm[0] = edges[0]
	copy(c.EP[:8], perm[:])
}

// newCoordCube creates a coordCube from a CubieCube by extracting all 6 coordinates.
func newCoordCube(cc *cube.CubieCube) coordCube {
	return coordCube{
		twist:   twist(cc),
		flip:    flip(cc),
		udSlice: udSlice(cc),
		cornerP: cornerPerm(cc),
		edge4:   edge4(cc),
		edge8:   edge8(cc),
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
