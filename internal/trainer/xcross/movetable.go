package xcross

import (
	"sync"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

type moveTables struct {
	XcrossEdges []uint32 // flat [NumXcrossEdges * NumMoves]
	Corner      [NumCornerCoords][cube.NumMoves]uint8
}

func (mt *moveTables) generate() {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); mt.generateXcrossEdges() }()
	go func() { defer wg.Done(); mt.generateCorner() }()
	wg.Wait()
}

func (mt *moveTables) generateXcrossEdges() {
	mt.XcrossEdges = make([]uint32, NumXcrossEdges*cube.NumMoves)
	for i := range NumXcrossEdges {
		cc := cube.IdentityCube()
		setXcrossEdges(&cc, i)
		var tmp cube.CubieCube
		for face := range 6 {
			for k := range 3 {
				cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
				cc = tmp
				mt.XcrossEdges[i*cube.NumMoves+face*3+k] = uint32(xcrossEdgesCoord(&cc))
			}
			cc.MultiplyInto(&tmp, &cube.BaseMoves[face])
			cc = tmp
		}
	}
}

func (mt *moveTables) generateCorner() {
	// The table is invariant to the choice of target corner (the coordinate
	// depends on position and orientation, not piece identity), but we use
	// the canonical slot's corner for consistency with the rest of the solver.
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
