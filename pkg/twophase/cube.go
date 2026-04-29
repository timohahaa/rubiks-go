package twophase

import "fmt"

type Face uint8

const (
	U Face = iota
	R
	F
	D
	L
	B
)

const NumFaces = 6

var faceNames = [NumFaces]byte{'U', 'R', 'F', 'D', 'L', 'B'}

func (f Face) String() string {
	if f < NumFaces {
		return string(faceNames[f])
	}
	return "?"
}

func ParseFace(b byte) (Face, error) {
	switch b {
	case 'U':
		return U, nil
	case 'R':
		return R, nil
	case 'F':
		return F, nil
	case 'D':
		return D, nil
	case 'L':
		return L, nil
	case 'B':
		return B, nil
	default:
		return 0, fmt.Errorf("invalid face character: %c", b)
	}
}

// FaceCube represents the cube at the facelet level.
// 54 facelets in order: U1-U9, R1-R9, F1-F9, D1-D9, L1-L9, B1-B9.
type FaceCube [54]Face

// ParseFaceCube creates a FaceCube from a 54-character string.
func ParseFaceCube(s string) (FaceCube, error) {
	var fc FaceCube
	if len(s) != 54 {
		return fc, fmt.Errorf("facelet string must be exactly 54 characters, got %d", len(s))
	}
	for i := range 54 {
		f, err := ParseFace(s[i])
		if err != nil {
			return fc, fmt.Errorf("position %d: %w", i, err)
		}
		fc[i] = f
	}
	return fc, nil
}

func (fc FaceCube) String() string {
	buf := make([]byte, 54)
	for i, f := range fc {
		buf[i] = faceNames[f]
	}
	return string(buf)
}

// Facelet positions for each corner cubie.
// Each corner has 3 facelets; the first is the U/D facelet, then clockwise.
var cornerFacelets = [NumCorners][3]uint8{
	{8, 9, 20},  // URF: U9, R1, F3
	{6, 18, 38}, // UFL: U7, F1, L9
	{0, 36, 47}, // ULB: U1, L7, B3
	{2, 45, 11}, // UBR: U3, B1, R3
	{29, 26, 15}, // DFR: D3, F9, R7
	{27, 44, 24}, // DLF: D1, L3, F7
	{33, 53, 42}, // DBL: D7, B9, L1
	{35, 17, 51}, // DRB: D9, R9, B7
}

// Facelet positions for each edge cubie.
// Each edge has 2 facelets; the first is the U/D facelet (or F/B for the equatorial slice).
var edgeFacelets = [NumEdges][2]uint8{
	{5, 10},  // UR: U6, R2
	{7, 19},  // UF: U8, F2
	{3, 37},  // UL: U4, L8
	{1, 46},  // UB: U2, B2
	{32, 16}, // DR: D6, R8
	{28, 25}, // DF: D2, F8
	{30, 43}, // DL: D4, L2
	{34, 52}, // DB: D8, B8
	{23, 12}, // FR: F6, R4
	{21, 41}, // FL: F4, L6
	{48, 39}, // BL: B6, L4
	{50, 14}, // BR: B8, R6
}

// ToCubieCube converts a FaceCube to a CubieCube by determining which cubie
// is at each position and its orientation.
func (fc FaceCube) ToCubieCube() (CubieCube, error) {
	cc := IdentityCube()

	for i := range NumCorners {
		cc.CP[i] = 0
		cc.CO[i] = 0
		facelets := cornerFacelets[i]
		for ori := range uint8(3) {
			if fc[facelets[ori]] == U || fc[facelets[ori]] == D {
				break
			}
			cc.CO[i]++
		}
		if cc.CO[i] >= 3 {
			return cc, fmt.Errorf("corner at position %d has no U/D facelet", i)
		}
		f1 := fc[facelets[cc.CO[i]]]
		f2 := fc[facelets[(cc.CO[i]+1)%3]]
		f3 := fc[facelets[(cc.CO[i]+2)%3]]
		found := false
		for j := range NumCorners {
			cFacelets := cornerFacelets[j]
			c1 := fc[cFacelets[0]]
			c2 := fc[cFacelets[1]]
			c3 := fc[cFacelets[2]]
			_ = c1
			_ = c2
			_ = c3
			// Match by the canonical colors of corner j
			col1 := faceAtCenter(Corner(j), 0)
			col2 := faceAtCenter(Corner(j), 1)
			col3 := faceAtCenter(Corner(j), 2)
			if f1 == col1 && f2 == col2 && f3 == col3 {
				cc.CP[i] = Corner(j)
				found = true
				break
			}
		}
		if !found {
			return cc, fmt.Errorf("cannot identify corner at position %d", i)
		}
	}

	for i := range NumEdges {
		cc.EP[i] = 0
		cc.EO[i] = 0
		facelets := edgeFacelets[i]
		found := false
		for j := range NumEdges {
			col1 := edgeColor(Edge(j), 0)
			col2 := edgeColor(Edge(j), 1)
			if fc[facelets[0]] == col1 && fc[facelets[1]] == col2 {
				cc.EP[i] = Edge(j)
				cc.EO[i] = 0
				found = true
				break
			}
			if fc[facelets[0]] == col2 && fc[facelets[1]] == col1 {
				cc.EP[i] = Edge(j)
				cc.EO[i] = 1
				found = true
				break
			}
		}
		if !found {
			return cc, fmt.Errorf("cannot identify edge at position %d", i)
		}
	}

	return cc, nil
}

// faceAtCenter returns the canonical color of a corner's facelet at the given orientation index.
// Orientation 0 is the U/D facelet, 1 and 2 are clockwise from there.
func faceAtCenter(c Corner, ori uint8) Face {
	pos := cornerFacelets[c][ori]
	return Face(pos / 9)
}

// edgeColor returns the canonical color of an edge's facelet at the given index (0 or 1).
func edgeColor(e Edge, idx uint8) Face {
	pos := edgeFacelets[e][idx]
	return Face(pos / 9)
}

// ToFaceCube converts a CubieCube back to a FaceCube (the inverse of ToCubieCube).
func (cc CubieCube) ToFaceCube() FaceCube {
	var fc FaceCube
	for i := range 6 {
		fc[i*9+4] = Face(i)
	}
	for i := range NumCorners {
		j := cc.CP[i]
		ori := cc.CO[i]
		for k := range uint8(3) {
			fc[cornerFacelets[i][(k+ori)%3]] = Face(cornerFacelets[j][k] / 9)
		}
	}
	for i := range NumEdges {
		j := cc.EP[i]
		ori := cc.EO[i]
		for k := range uint8(2) {
			fc[edgeFacelets[i][(k+ori)%2]] = Face(edgeFacelets[j][k] / 9)
		}
	}
	return fc
}

// Validate checks that the facelet cube has exactly 9 facelets of each color
// and that center facelets are in correct positions.
func (fc FaceCube) Validate() error {
	var count [NumFaces]int
	for _, f := range fc {
		if f >= NumFaces {
			return fmt.Errorf("invalid face value: %d", f)
		}
		count[f]++
	}
	for i, c := range count {
		if c != 9 {
			return fmt.Errorf("face %s appears %d times, expected 9", Face(i), c)
		}
	}
	// Centers must match their face
	centers := [6]int{4, 13, 22, 31, 40, 49}
	for i, pos := range centers {
		if fc[pos] != Face(i) {
			return fmt.Errorf("center at position %d is %s, expected %s", pos, fc[pos], Face(i))
		}
	}
	return nil
}
