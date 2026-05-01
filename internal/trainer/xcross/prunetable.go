package xcross

import (
	"log"

	"github.com/timohahaa/rubiks-go/pkg/cube"
)

const pruneEmpty = 0xFF

// pruneTable holds BFS distances for the (xcrossEdges x f2lCorner) projection.
// Size: NumXcrossEdges * NumCornerCoords = 73,006,720 entries.
type pruneTable struct {
	data     []uint8
	maxDepth uint8
}

func buildPruneTable(mt *moveTables, solvedXE int, solvedCorner int) pruneTable {
	size := NumXcrossEdges * NumCornerCoords
	pt := pruneTable{data: make([]uint8, size)}
	for i := range size {
		pt.data[i] = pruneEmpty
	}

	startIdx := solvedXE*NumCornerCoords + solvedCorner
	pt.data[startIdx] = 0
	count := 1
	depth := uint8(0)

	// Phase 1: frontier queue -- efficient while the frontier is small.
	frontier := []int32{int32(startIdx)}
	for count < size && len(frontier) > 0 && count < size/2 {
		var next []int32
		for _, idx := range frontier {
			xe := int(idx) / NumCornerCoords
			corner := int(idx) % NumCornerCoords
			for m := range cube.NumMoves {
				newXE := int(mt.XcrossEdges[xe*cube.NumMoves+m])
				newCorner := int(mt.Corner[corner][m])
				nIdx := newXE*NumCornerCoords + newCorner
				if pt.data[nIdx] == pruneEmpty {
					pt.data[nIdx] = depth + 1
					next = append(next, int32(nIdx))
				}
			}
		}
		if len(next) == 0 {
			break
		}
		count += len(next)
		depth++
		frontier = next
	}

	// Phase 2: full scan -- cache-friendly when most entries are filled.
	for count < size {
		found := 0
		for i := range size {
			if pt.data[i] != pruneEmpty {
				continue
			}
			xe := i / NumCornerCoords
			corner := i % NumCornerCoords
			for m := range cube.NumMoves {
				newXE := int(mt.XcrossEdges[xe*cube.NumMoves+m])
				newCorner := int(mt.Corner[corner][m])
				if pt.data[newXE*NumCornerCoords+newCorner] == depth {
					pt.data[i] = depth + 1
					found++
					break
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
