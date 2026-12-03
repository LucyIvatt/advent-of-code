package helpers

import "sort"

// Position / Coordinate helpers

type Position struct {
	X int // columns
	Y int // rows
}

func (p Position) Offset(dx, dy int) Position {
	return Position{
		X: p.X + dx,
		Y: p.Y + dy,
	}
}

func SortPositionArray(positions []Position) {
	sort.Slice(positions, func(i, j int) bool {
		if positions[i].X == positions[j].X {
			return positions[i].Y < positions[j].Y
		}

		return positions[i].X < positions[j].X
	})
}

// 2D Grid Helpers

type Grid [][]string

func (g Grid) InBounds(position Position) bool {
	return position.Y >= 0 &&
		position.Y < len(g) &&
		position.X >= 0 &&
		position.X < len(g[position.Y])
}

func (g Grid) CellIs(position Position, value string) bool {
	return g.InBounds(position) &&
		g[position.Y][position.X] == value
}
