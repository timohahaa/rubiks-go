package cubenet

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/timohahaa/rubiks-go/pkg/cube"
)

var faceColors = [cube.NumFaces]lipgloss.Color{
	"#FFFFFF", // U - White
	"#FF0000", // R - Red
	"#00D000", // F - Green
	"#FFFF00", // D - Yellow
	"#FF8C00", // L - Orange
	"#0050FF", // B - Blue
}

const cellWidth = 2

func cellStyle(face cube.Face) lipgloss.Style {
	return lipgloss.NewStyle().
		Background(faceColors[face]).
		Foreground(faceColors[face]).
		Width(cellWidth)
}

func renderCell(face cube.Face) string {
	return cellStyle(face).Render("██")
}

// Render produces a colored cube net string from a FaceCube.
// Layout (cstimer style):
//
//	      U U U
//	      U U U
//	      U U U
//	L L L F F F R R R B B B
//	L L L F F F R R R B B B
//	L L L F F F R R R B B B
//	      D D D
//	      D D D
//	      D D D
func Render(fc cube.FaceCube) string {
	pad := strings.Repeat(" ", 3*cellWidth)
	gap := ""

	var sb strings.Builder

	// U face (indices 0-8), rows top to bottom
	for row := range 3 {
		sb.WriteString(pad)
		sb.WriteString(gap)
		for col := range 3 {
			sb.WriteString(renderCell(fc[row*3+col]))
		}
		sb.WriteByte('\n')
	}

	// Middle band: L F R B
	faceOffsets := [4]int{
		4 * 9, // L starts at index 36
		2 * 9, // F starts at index 18
		1 * 9, // R starts at index 9
		5 * 9, // B starts at index 45
	}
	for row := range 3 {
		for fi, offset := range faceOffsets {
			if fi > 0 {
				sb.WriteString(gap)
			}
			for col := range 3 {
				sb.WriteString(renderCell(fc[offset+row*3+col]))
			}
		}
		sb.WriteByte('\n')
	}

	// D face (indices 27-35)
	for row := range 3 {
		sb.WriteString(pad)
		sb.WriteString(gap)
		for col := range 3 {
			sb.WriteString(renderCell(fc[3*9+row*3+col]))
		}
		sb.WriteByte('\n')
	}

	return sb.String()
}

// RenderFromCube converts a CubieCube to its face representation and renders the net.
func RenderFromCube(cc cube.CubieCube) string {
	return Render(cc.ToFaceCube())
}

// RenderScrambled applies a move sequence to the identity cube and renders the result.
func RenderScrambled(moves []cube.Move) string {
	cc := cube.IdentityCube().ApplyMoves(moves)
	return RenderFromCube(cc)
}
