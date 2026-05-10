package xcross

import (
	"math"
	"sync"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

// singleEdgeMT maps (edgeCoord, move) → new edgeCoord for a single edge.
// edgeCoord = 2*position + orientation, range [0, 24).
const numSingleEdgeCoords = cube.NumEdges * 2 // 24

var (
	singleEdgeMT     [numSingleEdgeCoords][cube.NumMoves]uint8
	singleEdgeMTOnce sync.Once
)

func ensureSingleEdgeMT() {
	singleEdgeMTOnce.Do(func() {
		for pos := range cube.NumEdges {
			for orient := range 2 {
				coord := pos*2 + orient
				for m := range cube.NumMoves {
					mv := &cube.AllMoves[m]
					newPos := 0
					for i := range cube.NumEdges {
						if mv.EP[i] == cube.Edge(pos) {
							newPos = i
							break
						}
					}
					newOrient := (uint8(orient) + mv.EO[newPos]) & 1
					singleEdgeMT[coord][m] = uint8(newPos*2) + newOrient
				}
			}
		}
	})
}

// inverseMove maps move index → inverse move index.
var inverseMove [cube.NumMoves]int

func init() {
	for m := range cube.NumMoves {
		inverseMove[m] = int(cube.Move(m).Inverse())
	}
}

type moveTables struct {
	XcrossEdges []uint32 // flat [NumXcrossEdges * NumMoves]
	Corner      [NumCornerCoords][cube.NumMoves]uint8
}

func (mt *moveTables) generate() {
	ensureSingleEdgeMT()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); mt.generateXcrossEdges() }()
	go func() { defer wg.Done(); mt.generateCorner() }()
	wg.Wait()
}

func (mt *moveTables) generateXcrossEdges() {
	const sentinel = math.MaxUint32
	mt.XcrossEdges = make([]uint32, NumXcrossEdges*cube.NumMoves)
	for i := range len(mt.XcrossEdges) {
		mt.XcrossEdges[i] = sentinel
	}

	for i := range NumXcrossEdges {
		base := i * cube.NumMoves
		var edges [5]uint8
		decomposed := false

		for m := range cube.NumMoves {
			if mt.XcrossEdges[base+m] != sentinel {
				continue
			}
			if !decomposed {
				edges = decomposeXcrossEdges(i)
				decomposed = true
			}
			var newEdges [5]uint8
			for k := range 5 {
				newEdges[k] = singleEdgeMT[edges[k]][m]
			}
			newCoord := composeXcrossEdges(newEdges)
			mt.XcrossEdges[base+m] = uint32(newCoord)
			mt.XcrossEdges[newCoord*cube.NumMoves+inverseMove[m]] = uint32(i)
		}
	}
}

func (mt *moveTables) generateCorner() {
	target := canonicalSlot.slotCorner()
	for i := range NumCornerCoords {
		cc := cube.IdentityCube()
		setSingleCorner(&cc, i, target)
		var tmp cube.CubieCube
		for face := range 6 {
			for k := range 3 {
				cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
				cc = tmp
				mt.Corner[i][face*3+k] = uint8(singleCornerCoord(&cc, target))
			}
			cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
			cc = tmp
		}
	}
}
