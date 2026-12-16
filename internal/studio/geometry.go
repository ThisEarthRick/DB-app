package studio

import (
	"math"
	"strings"
)

const (
	EntityWidth   = 264.0
	EntityHeader  = 46.0
	EntityRow     = 26.0
	EntityFooter  = 10.0
	AssocWidth    = 232.0
	AssocHeader   = 44.0
	AssocRow      = 24.0
	AssocFooter   = 10.0
	InheritWidth  = 136.0
	InheritHeight = 78.0
	NoteWidth     = 248.0
	NoteHeader    = 30.0
	NoteLine      = 18.0
	NotePad       = 12.0
	noteCharsLine = 33.0
)

type Size struct {
	Width  float64
	Height float64
}

type Rect struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

type Point struct {
	X float64
	Y float64
}

func NoteHeight(text string) float64 {
	value := strings.TrimSpace(text)
	if value == "" {
		value = "Commentaire"
	}
	lines := 0.0
	for _, line := range strings.Split(value, "\n") {
		n := math.Ceil(float64(len([]rune(line))) / noteCharsLine)
		if n < 1 {
			n = 1
		}
		lines += n
	}
	if lines < 1 {
		lines = 1
	}
	if lines > 40 {
		lines = 40
	}
	return NoteHeader + lines*NoteLine + NotePad*2
}

func EntitySize(e Entity) Size {
	n := len(e.Attributes)
	if n < 1 {
		n = 1
	}
	return Size{Width: EntityWidth, Height: EntityHeader + float64(n)*EntityRow + EntityFooter}
}

func AssocSize(a Association) Size {
	n := len(a.Attributes)
	if n < 1 {
		n = 1
	}
	return Size{Width: AssocWidth, Height: AssocHeader + float64(n)*AssocRow + AssocFooter}
}

func InheritSize(Inheritance) Size {
	return Size{Width: InheritWidth, Height: InheritHeight}
}

func NoteSize(n Note) Size {
	return Size{Width: NoteWidth, Height: NoteHeight(n.Text)}
}

func rectAt(x, y float64, s Size) Rect {
	return Rect{X: x, Y: y, Width: s.Width, Height: s.Height}
}

// AllRects returns the bounding boxes of every node in the schema.
func AllRects(s Schema) []Rect {
	rects := make([]Rect, 0, len(s.Entities)+len(s.Associations)+len(s.Inheritances)+len(s.Notes))
	for _, e := range s.Entities {
		rects = append(rects, rectAt(e.X, e.Y, EntitySize(e)))
	}
	for _, a := range s.Associations {
		rects = append(rects, rectAt(a.X, a.Y, AssocSize(a)))
	}
	for _, i := range s.Inheritances {
		rects = append(rects, rectAt(i.X, i.Y, InheritSize(i)))
	}
	for _, n := range s.Notes {
		rects = append(rects, rectAt(n.X, n.Y, NoteSize(n)))
	}
	return rects
}
