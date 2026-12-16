package studio

import (
	"encoding/json"
	"reflect"
	"testing"
)

type reducerExpectation struct {
	Action   string `json:"action"`
	Schema   any    `json:"schema"`
	Selected string `json:"selected"`
	CanUndo  bool   `json:"canUndo"`
	CanRedo  bool   `json:"canRedo"`
}

func TestReducerMatchesTypeScript(t *testing.T) {
	schema := loadSchemaFixture(t, "complex.json")

	var actions []Action
	if err := json.Unmarshal(readFixture(t, "reducer_actions.json"), &actions); err != nil {
		t.Fatalf("parse reducer actions fixture: %v", err)
	}
	var expected []reducerExpectation
	if err := json.Unmarshal(readFixture(t, "reducer_expected.json"), &expected); err != nil {
		t.Fatalf("parse reducer expected fixture: %v", err)
	}
	if len(actions) != len(expected) {
		t.Fatalf("fixture mismatch: %d actions, %d expectations", len(actions), len(expected))
	}

	fixedIDs := fixedSchemaIDs(schema)
	state := NewState(schema)

	for i, action := range actions {
		state = state.Apply(action)
		want := expected[i]

		gotSchema := stripIDs(toJSONValue(t, state.Schema))
		if !reflect.DeepEqual(gotSchema, want.Schema) {
			t.Fatalf("step %d (%s): schema differs from TypeScript reference\n got: %s\nwant: %s",
				i, action.Type, mustJSONString(t, gotSchema), mustJSONString(t, want.Schema))
		}

		gotSelected := normalizeSelected(state.SelectedID, fixedIDs)
		if gotSelected != want.Selected {
			t.Errorf("step %d (%s): selectedId = %q, want %q", i, action.Type, gotSelected, want.Selected)
		}
		if state.SelectedID != "" && !nodeExists(state.Schema, state.SelectedID) {
			t.Errorf("step %d (%s): selected id %q does not exist in schema", i, action.Type, state.SelectedID)
		}

		view := state.View()
		if view.CanUndo != want.CanUndo || view.CanRedo != want.CanRedo {
			t.Errorf("step %d (%s): history = (undo=%v, redo=%v), want (undo=%v, redo=%v)",
				i, action.Type, view.CanUndo, view.CanRedo, want.CanUndo, want.CanRedo)
		}
	}
}

func nodeExists(schema Schema, id Id) bool {
	for _, e := range schema.Entities {
		if e.ID == id {
			return true
		}
	}
	for _, a := range schema.Associations {
		if a.ID == id {
			return true
		}
	}
	for _, i := range schema.Inheritances {
		if i.ID == id {
			return true
		}
	}
	for _, n := range schema.Notes {
		if n.ID == id {
			return true
		}
	}
	return false
}

func TestReducerLoad(t *testing.T) {
	schema := loadSchemaFixture(t, "complex.json")
	raw, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}

	state := NewState(EmptySchema())
	state = state.Apply(Action{Type: "load", Schema: raw})

	if !reflect.DeepEqual(state.Schema, schema) {
		t.Errorf("load did not apply the schema")
	}
	view := state.View()
	if state.SelectedID != "" || !view.CanUndo || view.CanRedo {
		t.Errorf("after load: selectedId=%q canUndo=%v canRedo=%v", state.SelectedID, view.CanUndo, view.CanRedo)
	}
}
