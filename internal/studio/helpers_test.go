package studio

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The reference fixtures in testdata/ were generated from the original
// TypeScript implementation (commit df01e39). The tests compare Go output
// against those fixtures after removing generated identifiers.

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return raw
}

func loadSchemaFixture(t *testing.T, name string) Schema {
	t.Helper()
	var schema Schema
	if err := json.Unmarshal(readFixture(t, name), &schema); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return schema
}

func decodeJSONValue(t *testing.T, raw []byte) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("unmarshal JSON value: %v", err)
	}
	return value
}

func toJSONValue(t *testing.T, value any) any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal JSON value: %v", err)
	}
	return decodeJSONValue(t, raw)
}

// normalizeMLDValue removes generated table and column ids, and replaces
// foreign key table ids by table names.
func normalizeMLDValue(t *testing.T, value any) any {
	t.Helper()
	root, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("MLD root is not an object")
	}
	tables, _ := root["tables"].([]any)
	tableNames := map[string]string{}
	for _, item := range tables {
		table, _ := item.(map[string]any)
		id, _ := table["id"].(string)
		name, _ := table["name"].(string)
		tableNames[id] = name
	}
	for _, item := range tables {
		table, _ := item.(map[string]any)
		delete(table, "id")
		columns, _ := table["columns"].([]any)
		for _, colItem := range columns {
			column, _ := colItem.(map[string]any)
			delete(column, "id")
			if ref, ok := column["references"].(map[string]any); ok {
				if tableID, ok := ref["tableId"].(string); ok {
					if name, ok := tableNames[tableID]; ok {
						ref["tableId"] = name
					}
				}
			}
		}
	}
	return root
}

// stripIDs removes every "id" key from a JSON value, keeping all references.
func stripIDs(value any) any {
	switch x := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for key, val := range x {
			if key == "id" {
				continue
			}
			out[key] = stripIDs(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = stripIDs(val)
		}
		return out
	default:
		return value
	}
}

func fixedSchemaIDs(schema Schema) map[string]bool {
	ids := map[string]bool{}
	for _, e := range schema.Entities {
		ids[e.ID] = true
		for _, a := range e.Attributes {
			ids[a.ID] = true
		}
	}
	for _, a := range schema.Associations {
		ids[a.ID] = true
		for _, attr := range a.Attributes {
			ids[attr.ID] = true
		}
	}
	for _, inh := range schema.Inheritances {
		ids[inh.ID] = true
	}
	for _, n := range schema.Notes {
		ids[n.ID] = true
	}
	return ids
}

func normalizeSelected(id string, fixedIDs map[string]bool) string {
	if id == "" {
		return ""
	}
	if fixedIDs[id] {
		return id
	}
	return "<new>"
}

func mustJSONString(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(raw)
}
