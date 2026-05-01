package xcross

import (
	"log"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

const pruneEmpty = 0xFF

// pruneTable holds BFS distances for the (xcrossEdges x f2lCorner) projection.
// Size: NumXcrossEdges * 24 = 73,006,720 entries.
type pruneTable struct {
	data     []uint8
	maxDepth uint8
}

func buildPruneTable(mt *moveTables, solvedXE int, solvedCorner int) pruneTable {
	size := NumXcrossEdges * 24
	pt := pruneTable{data: make([]uint8, size)}
	for i := range size {
		pt.data[i] = pruneEmpty
	}

	startIdx := solvedXE*24 + solvedCorner
	pt.data[startIdx] = 0
	count := 1
	depth := uint8(0)

	for count < size {
		found := 0
		for i := range size {
			if pt.data[i] != depth {
				continue
			}
			xe := i / 24
			corner := i % 24
			for m := range cube.NumMoves {
				newXE := int(mt.XcrossEdges[xe*cube.NumMoves+m])
				newCorner := int(mt.Corner[corner][m])
				idx := newXE*24 + newCorner
				if pt.data[idx] == pruneEmpty {
					pt.data[idx] = depth + 1
					found++
				}
			}
		}
		if found == 0 {
			break
		}
		count += found
		depth++
	}

	pt.maxDepth = depth
	log.Printf("xcross: pruning table built, maxDepth=%d, filled=%d/%d", depth, count, size)
	return pt
}
