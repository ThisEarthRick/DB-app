package studio

import (
	"encoding/json"
	"strconv"
	"strings"
)

const historyLimit = 80

type State struct {
	Schema     Schema
	Past       []Schema
	Future     []Schema
	SelectedID Id
}

type StateView struct {
	Schema     Schema `json:"schema"`
	SelectedID Id     `json:"selectedId"`
	CanUndo    bool   `json:"canUndo"`
	CanRedo    bool   `json:"canRedo"`
}

func (s State) View() StateView {
	return StateView{
		Schema:     s.Schema,
		SelectedID: s.SelectedID,
		CanUndo:    len(s.Past) > 0,
		CanRedo:    len(s.Future) > 0,
	}
}

func NewState(schema Schema) State {
	return State{
		Schema: schema,
		Past:   []Schema{},
		Future: []Schema{},
	}
}

func (s State) commit(schema Schema, selectedID Id) State {
	past := append(append([]Schema{}, s.Past...), s.Schema.Clone())
	if len(past) > historyLimit {
		past = past[len(past)-historyLimit:]
	}
	return State{
		Schema:     schema,
		SelectedID: selectedID,
		Past:       past,
		Future:     []Schema{},
	}
}

type Action struct {
	Type              string          `json:"type"`
	ID                Id              `json:"id"`
	SelectedID        *Id             `json:"selectedId"`
	EntityIDs         []Id            `json:"entityIds"`
	Patch             json.RawMessage `json:"patch"`
	OwnerID           Id              `json:"ownerId"`
	AttrID            Id              `json:"attrId"`
	AssocID           Id              `json:"assocId"`
	EntityID          Id              `json:"entityId"`
	LinkIndex         *int            `json:"linkIndex"`
	Cardinality       Cardinality     `json:"cardinality"`
	ForeignKeyColumns []string        `json:"foreignKeyColumns"`
	ForeignKeyPattern string          `json:"foreignKeyPattern"`
	X                 float64         `json:"x"`
	Y                 float64         `json:"y"`
	Name              string          `json:"name"`
	Schema            json.RawMessage `json:"schema"`
	History           *bool           `json:"history"`
}

type entityPatch struct {
	Name    *string  `json:"name"`
	Alias   *string  `json:"alias"`
	Comment *string  `json:"comment"`
	X       *float64 `json:"x"`
	Y       *float64 `json:"y"`
}

type associationPatch struct {
	Name    *string  `json:"name"`
	Alias   *string  `json:"alias"`
	Comment *string  `json:"comment"`
	X       *float64 `json:"x"`
	Y       *float64 `json:"y"`
}

type inheritancePatch struct {
	Name      *string  `json:"name"`
	Alias     *string  `json:"alias"`
	X         *float64 `json:"x"`
	Y         *float64 `json:"y"`
	ParentID  *Id      `json:"parentId"`
	ChildIDs  *[]Id    `json:"childIds"`
	Total     *bool    `json:"total"`
	Exclusive *bool    `json:"exclusive"`
}

type notePatch struct {
	X    *float64 `json:"x"`
	Y    *float64 `json:"y"`
	Text *string  `json:"text"`
}

type attributePatch struct {
	Name          *string        `json:"name"`
	Alias         *string        `json:"alias"`
	Type          *AttributeType `json:"type"`
	Size          *string        `json:"size"`
	Primary       *bool          `json:"primary"`
	Nullable      *bool          `json:"nullable"`
	Unique        *bool          `json:"unique"`
	AutoIncrement *bool          `json:"autoIncrement"`
}

func newAttribute(index int, primary bool) Attribute {
	a := Attribute{
		ID:            Uid(),
		Name:          "attribut_" + strconv.Itoa(index),
		Type:          TypeVarchar,
		Size:          "255",
		Primary:       false,
		Nullable:      false,
		Unique:        false,
		AutoIncrement: false,
	}
	if primary {
		a.Name = "id"
		a.Type = TypeInteger
		a.Size = ""
		a.Primary = true
		a.AutoIncrement = true
	}
	return a
}

func updateAttributes(schema Schema, ownerID Id, update func([]Attribute) []Attribute) Schema {
	for i := range schema.Entities {
		if schema.Entities[i].ID == ownerID {
			schema.Entities[i].Attributes = update(schema.Entities[i].Attributes)
			return schema
		}
	}
	for i := range schema.Associations {
		if schema.Associations[i].ID == ownerID {
			schema.Associations[i].Attributes = update(schema.Associations[i].Attributes)
			return schema
		}
	}
	return schema
}

func parsePatch(raw json.RawMessage, target any) {
	if len(raw) == 0 {
		return
	}
	_ = json.Unmarshal(raw, target)
}

func (s State) Apply(action Action) State {
	if action.SelectedID != nil {
		s.SelectedID = *action.SelectedID
	}
	schema := s.Schema.Clone()
	switch action.Type {
	case "select":
		return State{Schema: s.Schema, Past: s.Past, Future: s.Future, SelectedID: action.ID}

	case "add_entity":
		{
			size := Size{Width: EntityWidth, Height: EntityHeader + EntityRow + EntityFooter}
			position := FindFreePosition(schema, size.Width, size.Height)
			entity := Entity{
				ID:         Uid(),
				Kind:       "entity",
				Name:       "Entité " + strconv.Itoa(len(schema.Entities)+1),
				X:          position.X,
				Y:          position.Y,
				Attributes: []Attribute{newAttribute(1, true)},
			}
			schema.Entities = append(schema.Entities, entity)
			return s.commit(schema, entity.ID)
		}

	case "create_association":
		{
			if len(action.EntityIDs) < 2 {
				return s
			}
			firstID, secondID := action.EntityIDs[0], action.EntityIDs[1]
			firstIdx, secondIdx := -1, -1
			for i, e := range schema.Entities {
				if e.ID == firstID {
					firstIdx = i
				}
				if e.ID == secondID {
					secondIdx = i
				}
			}
			if firstIdx < 0 || secondIdx < 0 || firstID == secondID {
				return s
			}
			first := schema.Entities[firstIdx]
			second := schema.Entities[secondIdx]
			center := Point{X: (first.X + second.X) / 2, Y: (first.Y + second.Y) / 2}
			size := Size{Width: AssocWidth, Height: AssocHeader + AssocRow + AssocFooter}
			position := FreeSpotNearNode(schema, center, size.Width, size.Height)
			association := Association{
				ID:   Uid(),
				Kind: "association",
				Name: "Association " + strconv.Itoa(len(schema.Associations)+1),
				X:    position.X,
				Y:    position.Y,
				Links: []AssociationLink{
					{EntityID: first.ID, Cardinality: Card01},
					{EntityID: second.ID, Cardinality: Card0N},
				},
				Attributes: []Attribute{},
			}
			schema.Associations = append(schema.Associations, association)
			return s.commit(schema, association.ID)
		}

	case "add_inheritance":
		{
			if len(schema.Entities) < 2 {
				return s
			}
			parentIdx := 0
			for i, e := range schema.Entities {
				if e.ID == s.SelectedID {
					parentIdx = i
					break
				}
			}
			parent := schema.Entities[parentIdx]
			childIdx := -1
			for i, e := range schema.Entities {
				if e.ID != parent.ID {
					childIdx = i
					break
				}
			}
			if childIdx < 0 {
				childIdx = 1
			}
			child := schema.Entities[childIdx]
			center := Point{X: (parent.X + child.X) / 2, Y: (parent.Y + child.Y) / 2}
			size := Size{Width: InheritWidth, Height: InheritHeight}
			position := FreeSpotNearNode(schema, center, size.Width, size.Height)
			inheritance := Inheritance{
				ID:        Uid(),
				Kind:      "inheritance",
				Name:      "Héritage " + strconv.Itoa(len(schema.Inheritances)+1),
				X:         position.X,
				Y:         position.Y,
				ParentID:  parent.ID,
				ChildIDs:  []Id{child.ID},
				Total:     true,
				Exclusive: true,
			}
			schema.Inheritances = append(schema.Inheritances, inheritance)
			return s.commit(schema, inheritance.ID)
		}

	case "add_note":
		{
			size := NoteSize(Note{})
			position := FindFreePosition(schema, size.Width, size.Height)
			note := Note{ID: Uid(), Kind: "note", X: position.X, Y: position.Y, Text: ""}
			schema.Notes = append(schema.Notes, note)
			return s.commit(schema, note.ID)
		}

	case "update_note":
		{
			var patch notePatch
			parsePatch(action.Patch, &patch)
			for i := range schema.Notes {
				if schema.Notes[i].ID == action.ID {
					if patch.X != nil {
						schema.Notes[i].X = *patch.X
					}
					if patch.Y != nil {
						schema.Notes[i].Y = *patch.Y
					}
					if patch.Text != nil {
						schema.Notes[i].Text = *patch.Text
					}
				}
			}
			if action.History != nil && !*action.History {
				return State{Schema: schema, Past: s.Past, Future: s.Future, SelectedID: s.SelectedID}
			}
			return s.commit(schema, s.SelectedID)
		}

	case "update_entity":
		{
			var patch entityPatch
			parsePatch(action.Patch, &patch)
			for i := range schema.Entities {
				if schema.Entities[i].ID == action.ID {
					if patch.Name != nil {
						schema.Entities[i].Name = *patch.Name
					}
					if patch.Alias != nil {
						schema.Entities[i].Alias = *patch.Alias
					}
					if patch.Comment != nil {
						schema.Entities[i].Comment = *patch.Comment
					}
					if patch.X != nil {
						schema.Entities[i].X = *patch.X
					}
					if patch.Y != nil {
						schema.Entities[i].Y = *patch.Y
					}
				}
			}
			return s.commit(schema, s.SelectedID)
		}

	case "update_association":
		{
			var patch associationPatch
			parsePatch(action.Patch, &patch)
			for i := range schema.Associations {
				if schema.Associations[i].ID == action.ID {
					if patch.Name != nil {
						schema.Associations[i].Name = *patch.Name
					}
					if patch.Alias != nil {
						schema.Associations[i].Alias = *patch.Alias
					}
					if patch.Comment != nil {
						schema.Associations[i].Comment = *patch.Comment
					}
					if patch.X != nil {
						schema.Associations[i].X = *patch.X
					}
					if patch.Y != nil {
						schema.Associations[i].Y = *patch.Y
					}
				}
			}
			return s.commit(schema, s.SelectedID)
		}

	case "update_inheritance":
		{
			var patch inheritancePatch
			parsePatch(action.Patch, &patch)
			for i := range schema.Inheritances {
				if schema.Inheritances[i].ID == action.ID {
					if patch.Name != nil {
						schema.Inheritances[i].Name = *patch.Name
					}
					if patch.Alias != nil {
						schema.Inheritances[i].Alias = *patch.Alias
					}
					if patch.X != nil {
						schema.Inheritances[i].X = *patch.X
					}
					if patch.Y != nil {
						schema.Inheritances[i].Y = *patch.Y
					}
					if patch.ParentID != nil {
						schema.Inheritances[i].ParentID = *patch.ParentID
					}
					if patch.ChildIDs != nil {
						schema.Inheritances[i].ChildIDs = append([]Id{}, (*patch.ChildIDs)...)
					}
					if patch.Total != nil {
						schema.Inheritances[i].Total = *patch.Total
					}
					if patch.Exclusive != nil {
						schema.Inheritances[i].Exclusive = *patch.Exclusive
					}
				}
			}
			return s.commit(schema, s.SelectedID)
		}

	case "add_attribute":
		{
			schema = updateAttributes(schema, action.OwnerID, func(attributes []Attribute) []Attribute {
				return append(attributes, newAttribute(len(attributes)+1, false))
			})
			return s.commit(schema, s.SelectedID)
		}

	case "update_attribute":
		{
			var patch attributePatch
			parsePatch(action.Patch, &patch)
			schema = updateAttributes(schema, action.OwnerID, func(attributes []Attribute) []Attribute {
				for i := range attributes {
					if attributes[i].ID == action.AttrID {
						if patch.Name != nil {
							attributes[i].Name = *patch.Name
						}
						if patch.Alias != nil {
							attributes[i].Alias = *patch.Alias
						}
						if patch.Type != nil {
							attributes[i].Type = *patch.Type
						}
						if patch.Size != nil {
							attributes[i].Size = *patch.Size
						}
						if patch.Primary != nil {
							attributes[i].Primary = *patch.Primary
						}
						if patch.Nullable != nil {
							attributes[i].Nullable = *patch.Nullable
						}
						if patch.Unique != nil {
							attributes[i].Unique = *patch.Unique
						}
						if patch.AutoIncrement != nil {
							attributes[i].AutoIncrement = *patch.AutoIncrement
						}
					}
				}
				return attributes
			})
			return s.commit(schema, s.SelectedID)
		}

	case "remove_attribute":
		{
			schema = updateAttributes(schema, action.OwnerID, func(attributes []Attribute) []Attribute {
				out := make([]Attribute, 0, len(attributes))
				for _, attr := range attributes {
					if attr.ID != action.AttrID {
						out = append(out, attr)
					}
				}
				return out
			})
			return s.commit(schema, s.SelectedID)
		}

	case "add_link":
		{
			for _, a := range schema.Associations {
				if a.ID == action.AssocID {
					for _, l := range a.Links {
						if l.EntityID == action.EntityID {
							return s
						}
					}
				}
			}
			for i := range schema.Associations {
				if schema.Associations[i].ID == action.AssocID {
					schema.Associations[i].Links = append(schema.Associations[i].Links, AssociationLink{
						EntityID:    action.EntityID,
						Cardinality: Card01,
					})
				}
			}
			return s.commit(schema, s.SelectedID)
		}

	case "set_cardinality":
		{
			for i := range schema.Associations {
				if schema.Associations[i].ID != action.AssocID {
					continue
				}
				if action.LinkIndex != nil {
					j := *action.LinkIndex
					if j >= 0 && j < len(schema.Associations[i].Links) {
						schema.Associations[i].Links[j].Cardinality = action.Cardinality
					}
					continue
				}
				for j := range schema.Associations[i].Links {
					if schema.Associations[i].Links[j].EntityID == action.EntityID {
						schema.Associations[i].Links[j].Cardinality = action.Cardinality
					}
				}
			}
			return s.commit(schema, s.SelectedID)
		}

	case "remove_link":
		{
			for i := range schema.Associations {
				if schema.Associations[i].ID != action.AssocID {
					continue
				}
				if action.LinkIndex != nil {
					j := *action.LinkIndex
					if j >= 0 && j < len(schema.Associations[i].Links) {
						links := schema.Associations[i].Links
						schema.Associations[i].Links = append(links[:j], links[j+1:]...)
					}
					continue
				}
				links := []AssociationLink{}
				for _, l := range schema.Associations[i].Links {
					if l.EntityID != action.EntityID {
						links = append(links, l)
					}
				}
				schema.Associations[i].Links = links
			}
			return s.commit(schema, s.SelectedID)
		}

	case "delete_node":
		{
			entities := []Entity{}
			for _, e := range schema.Entities {
				if e.ID != action.ID {
					entities = append(entities, e)
				}
			}
			associations := []Association{}
			for _, a := range schema.Associations {
				if a.ID == action.ID {
					continue
				}
				links := []AssociationLink{}
				for _, l := range a.Links {
					if l.EntityID != action.ID {
						links = append(links, l)
					}
				}
				if len(links) >= 2 {
					a.Links = links
					associations = append(associations, a)
				}
			}
			inheritances := []Inheritance{}
			for _, inh := range schema.Inheritances {
				if inh.ID == action.ID || inh.ParentID == action.ID {
					continue
				}
				children := []Id{}
				for _, c := range inh.ChildIDs {
					if c != action.ID {
						children = append(children, c)
					}
				}
				if len(children) > 0 {
					inh.ChildIDs = children
					inheritances = append(inheritances, inh)
				}
			}
			notes := []Note{}
			for _, n := range schema.Notes {
				if n.ID != action.ID {
					notes = append(notes, n)
				}
			}
			schema.Entities = entities
			schema.Associations = associations
			schema.Inheritances = inheritances
			schema.Notes = notes
			return s.commit(schema, "")
		}

	case "move_node":
		{
			for i := range schema.Entities {
				if schema.Entities[i].ID == action.ID {
					schema.Entities[i].X = action.X
					schema.Entities[i].Y = action.Y
				}
			}
			for i := range schema.Associations {
				if schema.Associations[i].ID == action.ID {
					schema.Associations[i].X = action.X
					schema.Associations[i].Y = action.Y
				}
			}
			for i := range schema.Inheritances {
				if schema.Inheritances[i].ID == action.ID {
					schema.Inheritances[i].X = action.X
					schema.Inheritances[i].Y = action.Y
				}
			}
			for i := range schema.Notes {
				if schema.Notes[i].ID == action.ID {
					schema.Notes[i].X = action.X
					schema.Notes[i].Y = action.Y
				}
			}
			return State{Schema: schema, Past: s.Past, Future: s.Future, SelectedID: s.SelectedID}
		}

	case "auto_layout":
		return s.commit(WithAutoLayout(schema), s.SelectedID)

	case "set_schema_name":
		schema.Name = action.Name
		return s.commit(schema, s.SelectedID)

	case "set_fk_pattern":
		schema.ForeignKeyPattern = strings.TrimSpace(action.ForeignKeyPattern)
		return s.commit(schema, s.SelectedID)

	case "set_fk_columns":
		{
			if action.LinkIndex == nil {
				return s
			}
			for i := range schema.Associations {
				if schema.Associations[i].ID != action.AssocID {
					continue
				}
				j := *action.LinkIndex
				if j < 0 || j >= len(schema.Associations[i].Links) {
					break
				}
				columns := []string{}
				for _, column := range action.ForeignKeyColumns {
					if trimmed := strings.TrimSpace(column); trimmed != "" {
						columns = append(columns, trimmed)
					}
				}
				if len(columns) == 0 {
					schema.Associations[i].Links[j].ForeignKeyColumns = nil
				} else {
					schema.Associations[i].Links[j].ForeignKeyColumns = columns
				}
				break
			}
			return s.commit(schema, s.SelectedID)
		}

	case "load":
		var loaded Schema
		if len(action.Schema) > 0 && json.Unmarshal(action.Schema, &loaded) == nil {
			return s.commit(loaded, "")
		}
		return s

	case "new_schema":
		return s.commit(EmptySchema(), "")

	case "undo":
		if len(s.Past) == 0 {
			return s
		}
		previous := s.Past[len(s.Past)-1]
		future := append([]Schema{s.Schema.Clone()}, s.Future...)
		if len(future) > historyLimit {
			future = future[:historyLimit]
		}
		return State{
			Schema:     previous,
			SelectedID: "",
			Past:       s.Past[:len(s.Past)-1],
			Future:     future,
		}

	case "redo":
		if len(s.Future) == 0 {
			return s
		}
		next := s.Future[0]
		past := append(append([]Schema{}, s.Past...), s.Schema.Clone())
		if len(past) > historyLimit {
			past = past[len(past)-historyLimit:]
		}
		return State{
			Schema:     next,
			SelectedID: "",
			Past:       past,
			Future:     s.Future[1:],
		}
	}
	return s
}
