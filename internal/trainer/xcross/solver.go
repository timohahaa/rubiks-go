package xcross

import "github.com/timohahaa/rubiks-go/pkg/cube"

const maxSearchDepth = absoluteMaxLen + 2

type searchState struct {
	mt *moveTables
	pt *pruneTable

	moves    [maxSearchDepth]cube.Move
	xeAt     [maxSearchDepth + 1]uint32
	cornerAt [maxSearchDepth + 1]uint8
	minDist  [maxSearchDepth + 1]uint8

	solvedXE     uint32
	solvedCorner uint8

	solutions    []cube.Solution
	maxSolutions int
}

func newSearchState(mt *moveTables, pt *pruneTable, xe int, corner int) *searchState {
	sc := canonicalSolved
	st := &searchState{
		mt:           mt,
		pt:           pt,
		solvedXE:     uint32(sc.XcrossEdges),
		solvedCorner: uint8(sc.Corner),
	}
	st.xeAt[0] = uint32(xe)
	st.cornerAt[0] = uint8(corner)
	st.minDist[0] = st.pruneLookup(0)
	return st
}

func (st *searchState) pruneLookup(n int) uint8 {
	return st.pt.data[int(st.xeAt[n])*NumCornerCoords+int(st.cornerAt[n])]
}

// solve runs IDA* and collects up to maxSolutions solutions
// with length <= maxLen. Returns the solutions and whether any were found.
func (st *searchState) solve(maxLen int, maxSolutions int) ([]cube.Solution, bool) {
	st.solutions = st.solutions[:0]
	st.maxSolutions = maxSolutions
	for depth := int(st.minDist[0]); depth <= maxLen; depth++ {
		if st.search(0, depth) {
			break
		}
	}
	return st.solutions, len(st.solutions) > 0
}

func (st *searchState) search(n, remaining int) bool {
	if remaining == 0 {
		if st.xeAt[n] == st.solvedXE &&
			st.cornerAt[n] == st.solvedCorner {
			sol := cube.Solution{Moves: make([]cube.Move, n)}
			copy(sol.Moves, st.moves[:n])
			st.solutions = append(st.solutions, sol)
			return len(st.solutions) >= st.maxSolutions
		}
		return false
	}
	if int(st.minDist[n]) > remaining {
		return false
	}

	for face := range 6 {
		if n > 0 {
			prev := st.moves[n-1].Face()
			if prev == face || cube.AreOppositeFaces(prev, face) {
				continue
			}
		}
		for power := 1; power <= 3; power++ {
			mv := face*3 + power - 1
			st.moves[n] = cube.Move(mv)
			st.xeAt[n+1] = st.mt.XcrossEdges[int(st.xeAt[n])*cube.NumMoves+mv]
			st.cornerAt[n+1] = st.mt.Corner[st.cornerAt[n]][mv]
			st.minDist[n+1] = st.pruneLookup(n + 1)

			if st.search(n+1, remaining-1) {
				return true
			}
		}
	}
	return false
}
