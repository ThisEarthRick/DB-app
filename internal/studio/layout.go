package studio

import (
	"math"
	"sort"
)

const (
	LayoutMargin       = 60.0
	layoutColGap       = 84.0
	layoutRowGap       = 190.0
	layoutComponentGap = 130.0
	layoutClearance    = 24.0
)

type nodePos struct {
	ID Id
	X  float64
	Y  float64
}

type neighbourSet struct {
	ids  []Id
	seen map[Id]bool
}

func (n *neighbourSet) add(id Id) {
	if n.seen == nil {
		n.seen = map[Id]bool{}
	}
	if n.seen[id] {
		return
	}
	n.seen[id] = true
	n.ids = append(n.ids, id)
}

func pointInRect(x, y, width, height float64, b Rect) bool {
	return x < b.X+b.Width+layoutClearance && x+width+layoutClearance > b.X &&
		y < b.Y+b.Height+layoutClearance && y+height+layoutClearance > b.Y
}

// NearestFreeSpot walks rings around the start point and returns the first
// spot where the box does not touch an existing box.
func NearestFreeSpot(placed []Rect, startX, startY, width, height float64) Point {
	collides := func(x, y float64) bool {
		for _, b := range placed {
			if pointInRect(x, y, width, height, b) {
				return true
			}
		}
		return false
	}
	if !collides(startX, startY) {
		return Point{X: math.Round(startX), Y: math.Round(startY)}
	}
	for radius := 50.0; radius <= 6000; radius += 50 {
		const steps = 24
		for i := 0; i < steps; i++ {
			angle := math.Pi * 2 * float64(i) / steps
			x := startX + math.Cos(angle)*radius
			y := startY + math.Sin(angle)*radius
			if !collides(x, y) {
				return Point{X: math.Round(x), Y: math.Round(y)}
			}
		}
	}
	return Point{X: startX, Y: startY + 80}
}

// AutoLayout groups entities by graph distance and places associations,
// inheritances and notes in the nearest free gap.
func AutoLayout(schema Schema) map[Id]Point {
	positions := map[Id]Point{}
	entityByID := map[Id]Entity{}
	for _, e := range schema.Entities {
		entityByID[e.ID] = e
	}

	// Neighbour lists keep insertion order, like the original JavaScript Set.
	adjacency := map[Id]*neighbourSet{}
	for _, e := range schema.Entities {
		adjacency[e.ID] = &neighbourSet{}
	}
	link := func(a, b Id) {
		if a == b {
			return
		}
		A, okA := adjacency[a]
		B, okB := adjacency[b]
		if okA && okB {
			A.add(b)
			B.add(a)
		}
	}
	for _, assoc := range schema.Associations {
		ids := []Id{}
		for _, l := range assoc.Links {
			if _, ok := entityByID[l.EntityID]; ok {
				ids = append(ids, l.EntityID)
			}
		}
		for i, id := range ids {
			for _, other := range ids[i+1:] {
				link(id, other)
			}
		}
	}
	for _, inh := range schema.Inheritances {
		for _, child := range inh.ChildIDs {
			link(inh.ParentID, child)
		}
	}

	visited := map[Id]bool{}
	components := [][]Id{}
	for _, entity := range schema.Entities {
		if visited[entity.ID] {
			continue
		}
		component := []Id{}
		queue := []Id{entity.ID}
		visited[entity.ID] = true
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			component = append(component, id)
			for _, neighbour := range adjacency[id].ids {
				if !visited[neighbour] {
					visited[neighbour] = true
					queue = append(queue, neighbour)
				}
			}
		}
		components = append(components, component)
	}

	type block struct {
		nodes  []nodePos
		width  float64
		height float64
	}
	blocks := make([]block, 0, len(components))

	for _, component := range components {
		degree := func(id Id) int { return len(adjacency[id].ids) }
		root := component[0]
		for _, id := range component[1:] {
			if degree(id) > degree(root) {
				root = id
			}
		}

		layerOf := map[Id]int{root: 0}
		queue := []Id{root}
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			depth := layerOf[id]
			for _, neighbour := range adjacency[id].ids {
				if _, ok := layerOf[neighbour]; !ok {
					layerOf[neighbour] = depth + 1
					queue = append(queue, neighbour)
				}
			}
		}

		rows := [][]Id{}
		for _, id := range component {
			depth := layerOf[id]
			for len(rows) <= depth {
				rows = append(rows, []Id{})
			}
			rows[depth] = append(rows[depth], id)
		}

		rowIndex := map[Id]int{}
		for index, row := range rows {
			if index > 0 {
				barycenter := func(id Id) float64 {
					sum := 0.0
					count := 0
					for _, n := range adjacency[id].ids {
						if v, ok := rowIndex[n]; ok {
							sum += float64(v)
							count++
						}
					}
					if count == 0 {
						return math.MaxFloat64
					}
					return sum / float64(count)
				}
				sort.SliceStable(row, func(a, b int) bool {
					return barycenter(row[a]) < barycenter(row[b])
				})
			}
			for i, id := range row {
				rowIndex[id] = i
			}
		}

		sequence := []Id{}
		for _, row := range rows {
			sequence = append(sequence, row...)
		}
		columns := int(math.Ceil(math.Sqrt(float64(len(sequence)))))
		if columns < 2 {
			columns = 2
		}
		if columns > 6 {
			columns = 6
		}
		gridRows := [][]Id{}
		for i := 0; i < len(sequence); i += columns {
			end := i + columns
			if end > len(sequence) {
				end = len(sequence)
			}
			gridRows = append(gridRows, sequence[i:end])
		}

		widths := make([]float64, len(gridRows))
		maxWidth := 0.0
		for i, row := range gridRows {
			total := 0.0
			for _, id := range row {
				total += EntitySize(entityByID[id]).Width
			}
			if len(row) > 1 {
				total += layoutColGap * float64(len(row)-1)
			}
			widths[i] = total
			if total > maxWidth {
				maxWidth = total
			}
		}

		blockNodes := []nodePos{}
		rowTop := 0.0
		for index, row := range gridRows {
			sizes := make([]Size, len(row))
			rowHeight := 0.0
			for i, id := range row {
				sizes[i] = EntitySize(entityByID[id])
				if sizes[i].Height > rowHeight {
					rowHeight = sizes[i].Height
				}
			}
			x := (maxWidth - widths[index]) / 2
			for i, id := range row {
				blockNodes = append(blockNodes, nodePos{
					ID: id,
					X:  math.Round(x),
					Y:  math.Round(rowTop + (rowHeight-sizes[i].Height)/2),
				})
				x += sizes[i].Width + layoutColGap
			}
			rowTop += rowHeight
			if index < len(gridRows)-1 {
				rowTop += layoutRowGap
			}
		}
		blocks = append(blocks, block{nodes: blockNodes, width: maxWidth, height: rowTop})
	}

	// Independent groups are packed in rows.
	const targetWidth = 2400.0
	cursorX := LayoutMargin
	cursorY := LayoutMargin
	rowsHeight := 0.0
	for _, b := range blocks {
		if cursorX > LayoutMargin && cursorX+b.width > targetWidth {
			cursorX = LayoutMargin
			cursorY += rowsHeight + layoutComponentGap
			rowsHeight = 0
		}
		for _, n := range b.nodes {
			positions[n.ID] = Point{X: cursorX + n.X, Y: cursorY + n.Y}
		}
		cursorX += b.width + layoutComponentGap
		if b.height > rowsHeight {
			rowsHeight = b.height
		}
	}

	placed := []Rect{}
	for _, entity := range schema.Entities {
		if pos, ok := positions[entity.ID]; ok {
			size := EntitySize(entity)
			placed = append(placed, Rect{X: pos.X, Y: pos.Y, Width: size.Width, Height: size.Height})
		}
	}

	centerOfEntity := func(id Id) (Point, bool) {
		entity, ok := entityByID[id]
		pos, okPos := positions[id]
		if !ok || !okPos {
			return Point{}, false
		}
		size := EntitySize(entity)
		return Point{X: pos.X + size.Width/2, Y: pos.Y + size.Height/2}, true
	}

	for _, inh := range schema.Inheritances {
		ids := append([]Id{inh.ParentID}, inh.ChildIDs...)
		sumX, sumY := 0.0, 0.0
		count := 0
		for _, id := range ids {
			if c, ok := centerOfEntity(id); ok {
				sumX += c.X
				sumY += c.Y
				count++
			}
		}
		cx, cy := LayoutMargin, LayoutMargin
		if count > 0 {
			cx = sumX / float64(count)
			cy = sumY / float64(count)
		}
		size := InheritSize(inh)
		spot := NearestFreeSpot(placed, cx-size.Width/2, cy-size.Height/2, size.Width, size.Height)
		positions[inh.ID] = spot
		placed = append(placed, Rect{X: spot.X, Y: spot.Y, Width: size.Width, Height: size.Height})
	}

	for _, assoc := range schema.Associations {
		sumX, sumY := 0.0, 0.0
		count := 0
		for _, l := range assoc.Links {
			if c, ok := centerOfEntity(l.EntityID); ok {
				sumX += c.X
				sumY += c.Y
				count++
			}
		}
		cx, cy := LayoutMargin, cursorY
		if count > 0 {
			cx = sumX / float64(count)
			cy = sumY / float64(count)
		}
		size := AssocSize(assoc)
		spot := NearestFreeSpot(placed, cx-size.Width/2, cy-size.Height/2, size.Width, size.Height)
		positions[assoc.ID] = spot
		placed = append(placed, Rect{X: spot.X, Y: spot.Y, Width: size.Width, Height: size.Height})
	}

	for _, note := range schema.Notes {
		size := NoteSize(note)
		startX, startY := note.X, note.Y
		spot := NearestFreeSpot(placed, startX, startY, size.Width, size.Height)
		positions[note.ID] = spot
		placed = append(placed, Rect{X: spot.X, Y: spot.Y, Width: size.Width, Height: size.Height})
	}

	// Bring the whole diagram back to the top-left margin.
	if len(positions) > 0 {
		minX := math.Inf(1)
		minY := math.Inf(1)
		for _, p := range positions {
			minX = math.Min(minX, p.X)
			minY = math.Min(minY, p.Y)
		}
		shiftX := LayoutMargin - minX
		shiftY := LayoutMargin - minY
		if shiftX != 0 || shiftY != 0 {
			for id, p := range positions {
				positions[id] = Point{X: p.X + shiftX, Y: p.Y + shiftY}
			}
		}
	}

	return positions
}

func WithAutoLayout(schema Schema) Schema {
	positions := AutoLayout(schema)
	out := schema.Clone()
	apply := func(id Id, x, y float64) (float64, float64) {
		if pos, ok := positions[id]; ok {
			return pos.X, pos.Y
		}
		return x, y
	}
	for i := range out.Entities {
		out.Entities[i].X, out.Entities[i].Y = apply(out.Entities[i].ID, out.Entities[i].X, out.Entities[i].Y)
	}
	for i := range out.Associations {
		out.Associations[i].X, out.Associations[i].Y = apply(out.Associations[i].ID, out.Associations[i].X, out.Associations[i].Y)
	}
	for i := range out.Inheritances {
		out.Inheritances[i].X, out.Inheritances[i].Y = apply(out.Inheritances[i].ID, out.Inheritances[i].X, out.Inheritances[i].Y)
	}
	for i := range out.Notes {
		out.Notes[i].X, out.Notes[i].Y = apply(out.Notes[i].ID, out.Notes[i].X, out.Notes[i].Y)
	}
	return out
}

// FindFreePosition returns a free spot for a new card, below the diagram.
func FindFreePosition(schema Schema, width, height float64) Point {
	boxes := AllRects(schema)
	if len(boxes) == 0 {
		return Point{X: LayoutMargin, Y: LayoutMargin}
	}
	minX := math.Inf(1)
	maxX := math.Inf(-1)
	maxY := math.Inf(-1)
	for _, b := range boxes {
		minX = math.Min(minX, b.X)
		maxX = math.Max(maxX, b.X+b.Width)
		maxY = math.Max(maxY, b.Y+b.Height)
	}
	return NearestFreeSpot(boxes, (minX+maxX)/2-width/2, maxY+90, width, height)
}

func FreeSpotNearNode(schema Schema, center Point, width, height float64) Point {
	boxes := AllRects(schema)
	return NearestFreeSpot(boxes, center.X-width/2, center.Y-height/2, width, height)
}
