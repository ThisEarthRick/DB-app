package studio

type Id = string

type AttributeType string

const (
	TypeInteger  AttributeType = "integer"
	TypeBigint   AttributeType = "bigint"
	TypeDecimal  AttributeType = "decimal"
	TypeBoolean  AttributeType = "boolean"
	TypeDate     AttributeType = "date"
	TypeDatetime AttributeType = "datetime"
	TypeText     AttributeType = "text"
	TypeVarchar  AttributeType = "varchar"
	TypeUUID     AttributeType = "uuid"
	TypeJSON     AttributeType = "json"
)

type TypeOption struct {
	Value AttributeType `json:"value"`
	Label string        `json:"label"`
	Size  string        `json:"size,omitempty"`
}

var AttributeTypes = []TypeOption{
	{Value: TypeInteger, Label: "Entier"},
	{Value: TypeBigint, Label: "Grand entier"},
	{Value: TypeDecimal, Label: "Décimal", Size: "10,2"},
	{Value: TypeBoolean, Label: "Booléen"},
	{Value: TypeDate, Label: "Date"},
	{Value: TypeDatetime, Label: "Date et heure"},
	{Value: TypeText, Label: "Texte long"},
	{Value: TypeVarchar, Label: "Texte", Size: "255"},
	{Value: TypeUUID, Label: "UUID"},
	{Value: TypeJSON, Label: "JSON"},
}

type Attribute struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Alias         string        `json:"alias,omitempty"`
	Type          AttributeType `json:"type"`
	Size          string        `json:"size,omitempty"`
	Primary       bool          `json:"primary"`
	Nullable      bool          `json:"nullable"`
	Unique        bool          `json:"unique"`
	AutoIncrement bool          `json:"autoIncrement"`
}

type Cardinality string

const (
	Card01 Cardinality = "0,1"
	Card11 Cardinality = "1,1"
	Card0N Cardinality = "0,n"
	Card1N Cardinality = "1,n"
)

var Cardinalities = []Cardinality{Card01, Card11, Card0N, Card1N}

func (c Cardinality) Max() string {
	if len(c) > 0 && c[len(c)-1] == 'n' {
		return "n"
	}
	return "1"
}

func (c Cardinality) Min() string {
	if len(c) > 0 && c[0] == '1' {
		return "1"
	}
	return "0"
}

type Entity struct {
	ID         Id          `json:"id"`
	Kind       string      `json:"kind"`
	Name       string      `json:"name"`
	Alias      string      `json:"alias,omitempty"`
	X          float64     `json:"x"`
	Y          float64     `json:"y"`
	Attributes []Attribute `json:"attributes"`
	Comment    string      `json:"comment,omitempty"`
}

type AssociationLink struct {
	EntityID          Id          `json:"entityId"`
	Cardinality       Cardinality `json:"cardinality"`
	ForeignKeyColumns []string    `json:"foreignKeyColumns,omitempty"`
}

type Association struct {
	ID         Id                `json:"id"`
	Kind       string            `json:"kind"`
	Name       string            `json:"name"`
	Alias      string            `json:"alias,omitempty"`
	X          float64           `json:"x"`
	Y          float64           `json:"y"`
	Links      []AssociationLink `json:"links"`
	Attributes []Attribute       `json:"attributes"`
	Comment    string            `json:"comment,omitempty"`
}

type Inheritance struct {
	ID        Id      `json:"id"`
	Kind      string  `json:"kind"`
	Name      string  `json:"name"`
	Alias     string  `json:"alias,omitempty"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	ParentID  Id      `json:"parentId"`
	ChildIDs  []Id    `json:"childIds"`
	Total     bool    `json:"total"`
	Exclusive bool    `json:"exclusive"`
}

type Note struct {
	ID   Id      `json:"id"`
	Kind string  `json:"kind"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Text string  `json:"text"`
}

type Schema struct {
	Version           int           `json:"version"`
	Name              string        `json:"name"`
	ForeignKeyPattern string        `json:"foreignKeyPattern,omitempty"`
	Entities          []Entity      `json:"entities"`
	Associations      []Association `json:"associations"`
	Inheritances      []Inheritance `json:"inheritances"`
	Notes             []Note        `json:"notes"`
}

func EmptySchema() Schema {
	return Schema{
		Version:      1,
		Name:         "Nouveau schéma",
		Entities:     []Entity{},
		Associations: []Association{},
		Inheritances: []Inheritance{},
		Notes:        []Note{},
	}
}

func (s Schema) Clone() Schema {
	clone := Schema{
		Version:           s.Version,
		Name:              s.Name,
		ForeignKeyPattern: s.ForeignKeyPattern,
		Entities:          make([]Entity, len(s.Entities)),
		Associations:      make([]Association, len(s.Associations)),
		Inheritances:      make([]Inheritance, len(s.Inheritances)),
		Notes:             make([]Note, len(s.Notes)),
	}
	for i, e := range s.Entities {
		e.Attributes = append([]Attribute{}, e.Attributes...)
		clone.Entities[i] = e
	}
	for i, a := range s.Associations {
		a.Attributes = append([]Attribute{}, a.Attributes...)
		links := make([]AssociationLink, len(a.Links))
		for j, link := range a.Links {
			if link.ForeignKeyColumns != nil {
				link.ForeignKeyColumns = append([]string{}, link.ForeignKeyColumns...)
			}
			links[j] = link
		}
		a.Links = links
		clone.Associations[i] = a
	}
	for i, inh := range s.Inheritances {
		inh.ChildIDs = append([]Id{}, inh.ChildIDs...)
		clone.Inheritances[i] = inh
	}
	copy(clone.Notes, s.Notes)
	return clone
}
