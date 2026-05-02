package xcross

import "github.com/timohahaa/rubiks-go/pkg/cube"

// Xcross edges: 4 D-layer cross edges (DR, DF, DL, DB) + 1 F2L slot edge (BL for canonical slot).
// Coordinate = Lehmer-code partial permutation of 5 from 12 * 2^5 orientations.
// P(12,5) = 95040, 2^5 = 32, total = 3,041,280.
const NumXcrossEdges = 95040 * 32 // 3041280

// NumCornerCoords is the number of possible (position, orientation) values
// for a single tracked corner: 8 positions * 3 orientations = 24.
const NumCornerCoords = cube.NumCorners * 3

// The 4 D-layer cross edges. Used by tests for solution verification.
var crossEdgeTargets = [4]cube.Edge{cube.DR, cube.DF, cube.DL, cube.DB}

// The 5 xcross edges: 4 cross + canonical F2L edge (BL).
var xcrossEdgeTargets = [5]cube.Edge{cube.DR, cube.DF, cube.DL, cube.DB, cube.BL}

// xcrossEdgesCoord encodes the positions and orientations of the 5 xcross
// edges into a single index in [0, NumXcrossEdges).
func xcrossEdgesCoord(cc *cube.CubieCube) int {
	var pos [5]int
	var orient [5]uint8
	for k := range 5 {
		target := xcrossEdgeTargets[k]
		for i := range cube.NumEdges {
			if cc.EP[i] == target {
				pos[k] = i
				orient[k] = cc.EO[i]
				break
			}
		}
	}

	perm := lehmerPartial(pos[:], cube.NumEdges)

	o := int(orient[0])<<4 | int(orient[1])<<3 | int(orient[2])<<2 | int(orient[3])<<1 | int(orient[4])
	return perm*32 + o
}

// setXcrossEdges sets the 5 xcross edges in cc from a coordinate value.
// Other edges are placed in identity order in remaining slots.
func setXcrossEdges(cc *cube.CubieCube, coord int) {
	o := coord % 32
	perm := coord / 32

	var orient [5]uint8
	for k := 4; k >= 0; k-- {
		orient[k] = uint8(o & 1)
		o >>= 1
	}

	positions := inverseLehmerPartial(perm, 5, cube.NumEdges)

	var used [cube.NumEdges]bool
	for k := range 5 {
		cc.EP[positions[k]] = xcrossEdgeTargets[k]
		cc.EO[positions[k]] = orient[k]
		used[positions[k]] = true
	}

	other := 0
	for i := range cube.NumEdges {
		if used[i] {
			continue
		}
		for other < cube.NumEdges && isXcrossEdge(cube.Edge(other)) {
			other++
		}
		cc.EP[i] = cube.Edge(other)
		cc.EO[i] = 0
		other++
	}
}

func isXcrossEdge(e cube.Edge) bool {
	return e == cube.DR || e == cube.DF || e == cube.DL || e == cube.DB || e == cube.BL
}

// singleCornerCoord returns 3*position + orientation for a given target corner.
func singleCornerCoord(cc *cube.CubieCube, target cube.Corner) int {
	for i := range cube.NumCorners {
		if cc.CP[i] == target {
			return 3*i + int(cc.CO[i])
		}
	}
	return 0
}

// setSingleCorner places target corner at the position and orientation
// encoded by coord. Other corners are placed in identity order.
func setSingleCorner(cc *cube.CubieCube, coord int, target cube.Corner) {
	pos := coord / 3
	orient := uint8(coord % 3)

	var used [cube.NumCorners]bool
	cc.CP[pos] = target
	cc.CO[pos] = orient
	used[pos] = true

	other := 0
	for i := range cube.NumCorners {
		if used[i] {
			continue
		}
		for cube.Corner(other) == target {
			other++
		}
		cc.CP[i] = cube.Corner(other)
		cc.CO[i] = 0
		other++
	}
}

// slotCoords holds the solved-state coordinate values for the canonical slot.
type slotCoords struct {
	XcrossEdges int
	Corner      int
}

// canonicalSolved holds solved coordinates for the canonical slot (BL).
// All other slots are reduced to BL via y-rotation conjugation.
var canonicalSolved slotCoords

func init() {
	id := cube.IdentityCube()
	canonicalSolved = slotCoords{
		XcrossEdges: xcrossEdgesCoord(&id),
		Corner:      singleCornerCoord(&id, canonicalSlot.slotCorner()),
	}
}

// lehmerPartial computes the Lehmer code index for a partial permutation.
// positions is a list of k chosen positions from n total.
// NOTE: internally uses a [cube.NumEdges]bool array, so n must be <= cube.NumEdges (12).
func lehmerPartial(positions []int, n int) int {
	k := len(positions)
	idx := 0
	var used [cube.NumEdges]bool
	for i := range k {
		count := 0
		for j := range positions[i] {
			if !used[j] {
				count++
			}
		}
		idx = idx*(n-i) + count
		used[positions[i]] = true
	}
	return idx
}

// inverseLehmerPartial decodes a Lehmer code index back to positions.
// NOTE: internally uses a [cube.NumEdges]bool array, so n must be <= cube.NumEdges (12).
func inverseLehmerPartial(idx, k, n int) []int {
	positions := make([]int, k)

	digits := make([]int, k)
	for i := k - 1; i >= 0; i-- {
		base := n - i
		digits[i] = idx % base
		idx /= base
	}

	var used [cube.NumEdges]bool
	for i := range k {
		count := 0
		for j := range n {
			if used[j] {
				continue
			}
			if count == digits[i] {
				positions[i] = j
				used[j] = true
				break
			}
			count++
		}
	}
	return positions
}
