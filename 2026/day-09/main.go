package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

type Direction int

const (
	Left Direction = iota
	Right
	Up
	Down
)

type Mainboard []string

func getPossibleDirections(mainboard Mainboard, r, c int) ([]Direction, bool) {
	result := make([]Direction, 0)
	tentative := make([]Direction, 0)
	if c > 0 {
		switch mainboard[r][c-1] {
		case '-', 'L', 'F':
			result = append(result, Left)
		case '.':
			tentative = append(tentative, Left)
		}
	}

	if r > 0 {
		switch mainboard[r-1][c] {
		case '|', 'F', '7':
			result = append(result, Up)
		case '.':
			tentative = append(tentative, Up)
		}
	}

	rows, cols := len(mainboard), len(mainboard[0])
	if c+1 < cols {
		switch mainboard[r][c+1] {
		case '-', '7', 'J':
			result = append(result, Right)
		case '.':
			tentative = append(tentative, Right)
		}
	}

	if r+1 < rows {
		switch mainboard[r+1][c] {
		case '|', 'J', 'L':
			result = append(result, Down)
		case '.':
			tentative = append(tentative, Down)
		}
	}

	if len(result) >= 2 {
		possible := true
		if len(result) >= 3 {
			possible = false
		}
		return result, possible
	}

	return append(result, tentative...), true
}

func timeNeeded(c rune) int {
	switch c {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}

func part1(mainboard Mainboard) {
	changed := true
	rows, cols := len(mainboard), len(mainboard[0])
	for changed {
		changed = false

		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				if mainboard[r][c] != '.' {
					continue
				}

				directions, _ := getPossibleDirections(mainboard, r, c)
				// fmt.Println(directions, r, c)
				if len(directions) != 2 {
					continue
				}

				if slices.Contains(directions, Up) && slices.Contains(directions, Down) {
					mainboard[r] = mainboard[r][:c] + string('|') + mainboard[r][c+1:]
					changed = true
				}

				if slices.Contains(directions, Up) && slices.Contains(directions, Left) {
					mainboard[r] = mainboard[r][:c] + string('J') + mainboard[r][c+1:]
					changed = true
				}

				if slices.Contains(directions, Up) && slices.Contains(directions, Right) {
					mainboard[r] = mainboard[r][:c] + string('L') + mainboard[r][c+1:]
					changed = true
				}

				if slices.Contains(directions, Down) && slices.Contains(directions, Left) {
					mainboard[r] = mainboard[r][:c] + string('7') + mainboard[r][c+1:]
					changed = true
				}

				if slices.Contains(directions, Down) && slices.Contains(directions, Right) {
					mainboard[r] = mainboard[r][:c] + string('F') + mainboard[r][c+1:]
					changed = true
				}

				if slices.Contains(directions, Left) && slices.Contains(directions, Right) {
					mainboard[r] = mainboard[r][:c] + string('-') + mainboard[r][c+1:]
					changed = true
				}
			}
		}

		// fmt.Println(changed)
		if !changed {
			break
		}
	}

	// for _, r := range mainboard {
	// 	fmt.Println(r)
	// }

	ans := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			ans += timeNeeded(rune(mainboard[r][c])) * (1 + r + c*1000)
		}
	}

	fmt.Println("Part 1:", ans)
}

type cell struct{ r, c int }

var delta = [4]cell{Left: {0, -1}, Right: {0, 1}, Up: {-1, 0}, Down: {1, 0}}
var opposite = [4]Direction{Left: Right, Right: Left, Up: Down, Down: Up}
var openings = map[byte][]Direction{
	'|': {Up, Down}, '-': {Left, Right}, 'F': {Down, Right},
	'7': {Down, Left}, 'L': {Up, Right}, 'J': {Up, Left},
}

func (p cell) step(d Direction) cell { return cell{p.r + delta[d].r, p.c + delta[d].c} }

type grid [][]byte

// at returns '#' outside the board, since both are impassable.
func (g grid) at(p cell) byte {
	if p.r < 0 || p.r >= len(g) || p.c < 0 || p.c >= len(g[0]) {
		return '#'
	}
	return g[p.r][p.c]
}

func (g grid) opens(p cell, d Direction) bool { return slices.Contains(openings[g.at(p)], d) }

// fits reports whether pipe agrees with every already decided neighbour of p.
func (g grid) fits(p cell, pipe byte) bool {
	for d := Left; d <= Down; d++ {
		q := p.step(d)
		if g.at(q) != '.' && g.opens(q, opposite[d]) != slices.Contains(openings[pipe], d) {
			return false
		}
	}
	return true
}

// walk leaves p in direction d and follows the pipes while inside(next cell) holds.
// It returns the last cell, the direction it was left in, and the cells visited.
func (g grid) walk(p cell, d Direction, inside func(cell) bool) (cell, Direction, int) {
	start, startDir := p, d
	for n := 1; ; n++ {
		q := p.step(d)
		if !inside(q) {
			return p, d, n
		}
		o := openings[g.at(q)]
		next := o[0]
		if next == opposite[d] {
			next = o[1]
		}
		p, d = q, next
		if p == start && d == startDir {
			return p, d, n
		}
	}
}

// fill tries every way to complete cells (sorted row-major), calling found for each.
func (g grid) fill(cells []cell, found func()) {
	if len(cells) == 0 {
		found()
		return
	}
	p := cells[0]
	for _, pipe := range []byte("|-F7LJ") {
		if g.fits(p, pipe) {
			g[p.r][p.c] = pipe
			g.fill(cells[1:], found)
			g[p.r][p.c] = '.'
		}
	}
}

// port is an edge where a placed pipe opens into an empty region.
type port struct {
	p cell // the empty cell
	d Direction
}

// option is one filling of a region, and the pairs of ports it joins.
type option struct {
	pipes []byte
	joins [][2]int
}

type region struct {
	cells   []cell
	options []option
}

// emptyRegions flood-fills the '.' cells into connected regions, each sorted row-major.
func (g grid) emptyRegions() []region {
	var regions []region
	seen := map[cell]bool{}
	for r := range g {
		for c := range g[r] {
			if g[r][c] != '.' || seen[cell{r, c}] {
				continue
			}
			cells := []cell{{r, c}}
			seen[cells[0]] = true
			for i := 0; i < len(cells); i++ {
				for d := Left; d <= Down; d++ {
					if q := cells[i].step(d); g.at(q) == '.' && !seen[q] {
						seen[q] = true
						cells = append(cells, q)
					}
				}
			}
			slices.SortFunc(cells, func(a, b cell) int {
				return cmp.Or(cmp.Compare(a.r, b.r), cmp.Compare(a.c, b.c))
			})
			regions = append(regions, region{cells: cells})
		}
	}
	return regions
}

// solver picks one option per region so that all pipes form a single loop.
type solver struct {
	g     grid
	other []int    // other[a] is the port at the far end of the path starting at port a
	trail [][2]int // joins made so far, for undoing
}

// apply makes the joins, or changes nothing if one would close a loop too early.
func (s *solver) apply(o option) bool {
	mark := len(s.trail)
	for _, j := range o.joins {
		a, b := j[0], j[1]
		if s.other[a] == b && len(s.trail) != len(s.other)/2-1 {
			s.undo(mark)
			return false
		}
		endA, endB := s.other[a], s.other[b]
		s.other[endA], s.other[endB] = endB, endA
		s.trail = append(s.trail, j)
	}
	return true
}

func (s *solver) undo(mark int) {
	for len(s.trail) > mark {
		j := s.trail[len(s.trail)-1]
		s.trail = s.trail[:len(s.trail)-1]
		s.other[s.other[j[0]]], s.other[s.other[j[1]]] = j[0], j[1]
	}
}

// search drops options that close a loop early, commits regions with one option left,
// and branches on the region with the fewest options when that stalls.
func (s *solver) search(open []region, found func() bool) bool {
	mark := len(s.trail)
	for changed := true; changed; {
		changed = false
		var next []region
		for _, reg := range open {
			var valid []option
			for _, o := range reg.options {
				before := len(s.trail)
				if s.apply(o) {
					s.undo(before)
					valid = append(valid, o)
				}
			}
			if len(valid) == 0 {
				s.undo(mark)
				return false
			}
			if len(valid) == 1 {
				s.apply(valid[0])
				s.place(reg, valid[0])
				changed = true
				continue
			}
			next = append(next, region{reg.cells, valid})
		}
		open = next
	}
	if len(open) == 0 {
		if found() {
			return true
		}
		s.undo(mark)
		return false
	}

	best := 0
	for i := range open {
		if len(open[i].options) < len(open[best].options) {
			best = i
		}
	}
	reg := open[best]
	rest := slices.Delete(slices.Clone(open), best, best+1)
	for _, o := range reg.options {
		before := len(s.trail)
		if s.apply(o) {
			s.place(reg, o)
			if s.search(rest, found) {
				return true
			}
			s.undo(before)
		}
	}
	s.undo(mark)
	return false
}

func (s *solver) place(reg region, o option) {
	for i, p := range reg.cells {
		s.g[p.r][p.c] = o.pipes[i]
	}
}

// solveLoop completes the board as a single loop, calling found for each solution
// until it returns true.
func solveLoop(mainboard Mainboard, found func(grid) bool) bool {
	g := make(grid, len(mainboard))
	total := 0
	for r, row := range mainboard {
		g[r] = []byte(row)
		total += len(row) - strings.Count(row, "#")
	}
	regions := g.emptyRegions()

	ids := map[port]int{}
	var ports []port
	for _, reg := range regions {
		for _, p := range reg.cells {
			for d := Left; d <= Down; d++ {
				if g.opens(p.step(d), opposite[d]) {
					ids[port{p, d}] = len(ports)
					ports = append(ports, port{p, d})
				}
			}
		}
	}

	s := &solver{g: g, other: make([]int, len(ports))}
	placed := func(p cell) bool { return g.at(p) != '.' }
	for i, pt := range ports {
		p, d, _ := g.walk(pt.p, pt.d, placed)
		s.other[i] = ids[port{p.step(d), opposite[d]}]
	}

	for i := range regions {
		reg := &regions[i]
		in := map[cell]bool{}
		var mine []int
		for _, p := range reg.cells {
			in[p] = true
			for d := Left; d <= Down; d++ {
				if id, ok := ids[port{p, d}]; ok {
					mine = append(mine, id)
				}
			}
		}
		inside := func(p cell) bool { return in[p] }
		g.fill(reg.cells, func() {
			var o option
			visited := 0
			for _, a := range mine {
				from := ports[a]
				p, d, n := g.walk(from.p.step(from.d), opposite[from.d], inside)
				if b := ids[port{p, d}]; a < b {
					o.joins = append(o.joins, [2]int{a, b})
					visited += n - 1 // the walk starts one cell outside the region
				}
			}
			// Cells not on a path between ports form a closed loop inside the region.
			if visited != len(reg.cells) && len(ports) > 0 {
				return
			}
			for _, p := range reg.cells {
				o.pipes = append(o.pipes, g[p.r][p.c])
			}
			reg.options = append(reg.options, o)
		})
	}

	return s.search(regions, func() bool {
		// Guards against loops that were already closed before the search.
		for r := range g {
			for c := range g[r] {
				if g[r][c] != '#' {
					p := cell{r, c}
					_, _, n := g.walk(p, openings[g[r][c]][0], func(cell) bool { return true })
					return n == total && found(g)
				}
			}
		}
		return false
	})
}

func part2(mainboard Mainboard) {
	ok := solveLoop(mainboard, func(g grid) bool {
		ans := 0
		for r := range g {
			for c := range g[r] {
				ans += timeNeeded(rune(g[r][c])) * (1 + r + c*1000)
			}
		}
		fmt.Println("Part 2:", ans)
		return true
	})
	if !ok {
		fmt.Println("Part 2: no single loop exists")
	}
}

func main() {
	file, err := os.Open("example2.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var mainboard Mainboard
	for scanner.Scan() {
		line := scanner.Text()

		mainboard = append(mainboard, line)
	}

	part1(mainboard)
	part2(mainboard)
}
