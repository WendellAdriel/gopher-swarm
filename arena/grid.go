package arena

import "math"

const (
	cellSize = 200.0
	cells    = int(WorldSize / cellSize)
)

// grid buckets things by position so a search only visits nearby cells.
type grid[T any] struct {
	buckets [cells * cells][]entry[T]
}

type entry[T any] struct {
	x, y  float64
	value T
}

func newGrid[T any]() grid[T] {
	return grid[T]{}
}

func (g *grid[T]) reset() {
	for i := range g.buckets {
		g.buckets[i] = g.buckets[i][:0]
	}
}

func (g *grid[T]) insert(x, y float64, value T) {
	i := cell(y)*cells + cell(x)
	g.buckets[i] = append(g.buckets[i], entry[T]{x: x, y: y, value: value})
}

// near calls fn for every value whose position lies in a cell touching the
// square of the given radius around (x, y).
func (g *grid[T]) near(x, y, radius float64, fn func(T)) {
	g.within(x-radius, y-radius, x+radius, y+radius, func(e entry[T]) { fn(e.value) })
}

func (g *grid[T]) within(minX, minY, maxX, maxY float64, fn func(entry[T])) {
	for cy := cell(minY); cy <= cell(maxY); cy++ {
		for cx := cell(minX); cx <= cell(maxX); cx++ {
			for _, e := range g.buckets[cy*cells+cx] {
				if e.x >= minX && e.x <= maxX && e.y >= minY && e.y <= maxY {
					fn(e)
				}
			}
		}
	}
}

func cell(v float64) int {
	return min(max(int(math.Floor(v/cellSize)), 0), cells-1)
}
