package studio

import (
	"encoding/json"
	"testing"
)

func TestAutoLayoutMatchesTypeScript(t *testing.T) {
	for _, name := range []string{"sample", "complex"} {
		t.Run(name, func(t *testing.T) {
			schema := loadSchemaFixture(t, name+".json")

			type wantPos struct {
				X float64 `json:"x"`
				Y float64 `json:"y"`
			}
			var want map[string]wantPos
			if err := json.Unmarshal(readFixture(t, name+".layout.json"), &want); err != nil {
				t.Fatalf("parse layout fixture: %v", err)
			}

			got := AutoLayout(schema)
			if len(got) != len(want) {
				t.Fatalf("position count: got %d, want %d", len(got), len(want))
			}
			for id, expected := range want {
				pos, ok := got[id]
				if !ok {
					t.Errorf("missing position for node %q", id)
					continue
				}
				if pos.X != expected.X || pos.Y != expected.Y {
					t.Errorf("node %q: got (%v, %v), want (%v, %v)", id, pos.X, pos.Y, expected.X, expected.Y)
				}
			}

			laid := WithAutoLayout(schema)
			checkPosition := func(id string, x, y float64) {
				expected, ok := want[id]
				if !ok {
					t.Errorf("unexpected node %q in WithAutoLayout result", id)
					return
				}
				if x != expected.X || y != expected.Y {
					t.Errorf("WithAutoLayout node %q: got (%v, %v), want (%v, %v)", id, x, y, expected.X, expected.Y)
				}
			}
			for _, e := range laid.Entities {
				checkPosition(e.ID, e.X, e.Y)
			}
			for _, a := range laid.Associations {
				checkPosition(a.ID, a.X, a.Y)
			}
			for _, i := range laid.Inheritances {
				checkPosition(i.ID, i.X, i.Y)
			}
			for _, n := range laid.Notes {
				checkPosition(n.ID, n.X, n.Y)
			}
		})
	}
}

func TestAutoLayoutEmptySchema(t *testing.T) {
	positions := AutoLayout(EmptySchema())
	if len(positions) != 0 {
		t.Fatalf("expected no positions for empty schema, got %d", len(positions))
	}
}
