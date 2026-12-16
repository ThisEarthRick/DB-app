package studio

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
)

func asString(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

func asFloat(v any) (float64, bool) {
	f, ok := v.(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func decodeAttributes(raw any) []Attribute {
	list, ok := raw.([]any)
	if !ok {
		return []Attribute{}
	}
	out := []Attribute{}
	for _, item := range list {
		b, err := json.Marshal(item)
		if err != nil {
			continue
		}
		var a Attribute
		if json.Unmarshal(b, &a) != nil {
			continue
		}
		out = append(out, a)
	}
	return out
}

// NormalizeImport validates a JSON schema from a file and repairs missing fields.
func NormalizeImport(raw []byte) (Schema, bool) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return Schema{}, false
	}
	obj, ok := value.(map[string]any)
	if !ok {
		return Schema{}, false
	}
	entitiesRaw, okE := obj["entities"].([]any)
	associationsRaw, okA := obj["associations"].([]any)
	inheritancesRaw, okI := obj["inheritances"].([]any)
	if !okE || !okA || !okI {
		return Schema{}, false
	}

	needsLayout := false

	entities := []Entity{}
	for _, item := range entitiesRaw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id, ok := asString(m["id"])
		if !ok {
			continue
		}
		name, _ := asString(m["name"])
		if name == "" {
			name = "Entité"
		}
		alias, _ := asString(m["alias"])
		comment, _ := asString(m["comment"])
		x, okX := asFloat(m["x"])
		y, okY := asFloat(m["y"])
		if !okX || !okY {
			needsLayout = true
		}
		entities = append(entities, Entity{
			ID:         id,
			Kind:       "entity",
			Name:       name,
			Alias:      alias,
			X:          x,
			Y:          y,
			Attributes: decodeAttributes(m["attributes"]),
			Comment:    comment,
		})
	}

	entityIDs := map[Id]bool{}
	for _, e := range entities {
		entityIDs[e.ID] = true
	}

	associations := []Association{}
	for _, item := range associationsRaw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id, ok := asString(m["id"])
		if !ok {
			continue
		}
		name, _ := asString(m["name"])
		if name == "" {
			name = "Association"
		}
		alias, _ := asString(m["alias"])
		comment, _ := asString(m["comment"])
		x, okX := asFloat(m["x"])
		y, okY := asFloat(m["y"])
		if !okX || !okY {
			needsLayout = true
		}
		links := []AssociationLink{}
		if rawLinks, ok := m["links"].([]any); ok {
			for _, rl := range rawLinks {
				lm, ok := rl.(map[string]any)
				if !ok {
					continue
				}
				entityID, ok := asString(lm["entityId"])
				if !ok || !entityIDs[entityID] {
					continue
				}
				card, _ := asString(lm["cardinality"])
				var fkColumns []string
				if rawColumns, ok := lm["foreignKeyColumns"].([]any); ok {
					for _, rc := range rawColumns {
						if column, ok := asString(rc); ok {
							fkColumns = append(fkColumns, column)
						}
					}
				}
				links = append(links, AssociationLink{EntityID: entityID, Cardinality: Cardinality(card), ForeignKeyColumns: fkColumns})
			}
		}
		associations = append(associations, Association{
			ID:         id,
			Kind:       "association",
			Name:       name,
			Alias:      alias,
			X:          x,
			Y:          y,
			Links:      links,
			Attributes: decodeAttributes(m["attributes"]),
			Comment:    comment,
		})
	}

	inheritances := []Inheritance{}
	for _, item := range inheritancesRaw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id, ok := asString(m["id"])
		if !ok {
			continue
		}
		name, _ := asString(m["name"])
		if name == "" {
			name = "Héritage"
		}
		parentID, _ := asString(m["parentId"])
		if !entityIDs[parentID] {
			parentID = ""
			if len(entities) > 0 {
				parentID = entities[0].ID
			}
		}
		childIDs := []Id{}
		if rawChildren, ok := m["childIds"].([]any); ok {
			for _, rc := range rawChildren {
				childID, ok := asString(rc)
				if ok && entityIDs[childID] {
					childIDs = append(childIDs, childID)
				}
			}
		}
		alias, _ := asString(m["alias"])
		total, _ := m["total"].(bool)
		exclusive, _ := m["exclusive"].(bool)
		x, okX := asFloat(m["x"])
		y, okY := asFloat(m["y"])
		if !okX || !okY {
			needsLayout = true
		}
		inheritances = append(inheritances, Inheritance{
			ID:        id,
			Kind:      "inheritance",
			Name:      name,
			Alias:     alias,
			X:         x,
			Y:         y,
			ParentID:  parentID,
			ChildIDs:  childIDs,
			Total:     total,
			Exclusive: exclusive,
		})
	}

	notes := []Note{}
	if rawNotes, ok := obj["notes"].([]any); ok {
		for _, item := range rawNotes {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id, ok := asString(m["id"])
			if !ok {
				continue
			}
			text, _ := asString(m["text"])
			x, okX := asFloat(m["x"])
			y, okY := asFloat(m["y"])
			if !okX || !okY {
				needsLayout = true
			}
			notes = append(notes, Note{ID: id, Kind: "note", X: x, Y: y, Text: text})
		}
	}

	name, _ := asString(obj["name"])
	if name == "" {
		name = "Schéma importé"
	}
	fkPattern, _ := asString(obj["foreignKeyPattern"])

	schema := Schema{
		Version:           1,
		Name:              name,
		ForeignKeyPattern: fkPattern,
		Entities:          entities,
		Associations:      associations,
		Inheritances:      inheritances,
		Notes:             notes,
	}
	if needsLayout {
		schema = WithAutoLayout(schema)
	}
	return schema, true
}

var (
	ErrInvalidJSON   = errors.New("invalid json")
	ErrInvalidSchema = errors.New("invalid schema")
	ErrInvalidSQL    = errors.New("invalid sql")
)

// ParseImport accepts either a JSON schema (.loo or .mcd.json) or a SQL DDL script.
// The boolean result is true when the content was parsed as SQL.
func ParseImport(raw []byte) (Schema, bool, error) {
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		schema, ok := NormalizeImport(trimmed)
		if ok {
			return schema, false, nil
		}
		if !json.Valid(trimmed) {
			return Schema{}, false, ErrInvalidJSON
		}
		return Schema{}, false, ErrInvalidSchema
	}
	schema, ok := ParseSQLSchema(string(trimmed))
	if !ok {
		return Schema{}, false, ErrInvalidSQL
	}
	return schema, true, nil
}

// ParseStoredSchema reads a schema saved by the server. Missing arrays are repaired.
func ParseStoredSchema(raw []byte) (Schema, bool) {
	var schema Schema
	if err := json.Unmarshal(raw, &schema); err != nil {
		return Schema{}, false
	}
	if schema.Entities == nil || schema.Associations == nil || schema.Inheritances == nil {
		return Schema{}, false
	}
	if schema.Notes == nil {
		schema.Notes = []Note{}
	}
	return schema, true
}
