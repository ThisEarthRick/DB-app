package studio

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBuildMldUsesAliasesAndForeignKeyPattern(t *testing.T) {
	schema := EmptySchema()
	schema.ForeignKeyPattern = "{entity}_fk"

	admin := Entity{
		ID:    Uid(),
		Kind:  "entity",
		Name:  "Administrateur",
		Alias: "admin",
		Attributes: []Attribute{
			{ID: Uid(), Name: "Identifiant", Alias: "id", Type: TypeInteger, Primary: true},
			{ID: Uid(), Name: "Nom", Alias: "nom_admin", Type: TypeVarchar, Size: "80"},
		},
	}
	log := Entity{
		ID:    Uid(),
		Kind:  "entity",
		Name:  "Journal",
		Alias: "log",
		Attributes: []Attribute{
			{ID: Uid(), Name: "id", Type: TypeInteger, Primary: true},
			{ID: Uid(), Name: "action", Type: TypeVarchar, Size: "80"},
		},
	}
	role := Entity{
		ID:    Uid(),
		Kind:  "entity",
		Name:  "Rôle",
		Alias: "role",
		Attributes: []Attribute{
			{ID: Uid(), Name: "id", Type: TypeInteger, Primary: true},
		},
	}
	writeLog := Association{
		ID:    Uid(),
		Kind:  "association",
		Name:  "Écrire",
		Alias: "ecrire",
		Links: []AssociationLink{
			{EntityID: admin.ID, Cardinality: Card0N},
			{EntityID: log.ID, Cardinality: Card11},
		},
		Attributes: []Attribute{},
	}
	linkRole := Association{
		ID:    Uid(),
		Kind:  "association",
		Name:  "Attribuer",
		Alias: "admin_role",
		Links: []AssociationLink{
			{EntityID: admin.ID, Cardinality: Card0N},
			{EntityID: role.ID, Cardinality: Card0N},
		},
		Attributes: []Attribute{
			{ID: Uid(), Name: "Depuis", Alias: "date_debut", Type: TypeDate},
		},
	}
	schema.Entities = []Entity{admin, log, role}
	schema.Associations = []Association{writeLog, linkRole}

	mld := BuildMld(schema)
	if len(mld.Issues) != 0 {
		t.Fatalf("unexpected MLD issues: %+v", mld.Issues)
	}
	tables := map[string]MldTable{}
	for _, table := range mld.Tables {
		tables[table.Name] = table
	}
	for _, name := range []string{"admin", "log", "role", "admin_role"} {
		if _, ok := tables[name]; !ok {
			t.Fatalf("table %q missing from MLD tables %v", name, mldTableNames(mld))
		}
	}

	adminTable := tables["admin"]
	columnNames := func(table MldTable) []string {
		names := make([]string, 0, len(table.Columns))
		for _, col := range table.Columns {
			names = append(names, col.Name)
		}
		return names
	}
	if got := columnNames(adminTable); len(got) != 2 || got[0] != "id" || got[1] != "nom_admin" {
		t.Errorf("admin columns = %v, want [id nom_admin]", got)
	}
	if adminTable.Columns[0].References != nil {
		t.Errorf("admin primary key should not be a foreign key: %+v", adminTable.Columns[0])
	}

	logTable := tables["log"]
	foundLogFK := false
	for _, col := range logTable.Columns {
		if col.References != nil && col.References.TableName == "admin" && col.References.ColumnName == "id" {
			foundLogFK = true
			if col.Name != "admin_fk" {
				t.Errorf("log FK column = %q, want admin_fk", col.Name)
			}
		}
	}
	if !foundLogFK {
		t.Errorf("log has no FK to admin: %+v", logTable.Columns)
	}

	joinTable := tables["admin_role"]
	if got := columnNames(joinTable); len(got) != 3 || got[0] != "admin_fk" || got[1] != "role_fk" || got[2] != "date_debut" {
		t.Errorf("admin_role columns = %v, want [admin_fk role_fk date_debut]", got)
	}
	if joinTable.Source != "Association Attribuer" {
		t.Errorf("join table source = %q, want Association Attribuer", joinTable.Source)
	}

	sql := GenerateSql(mld, DialectPostgres)
	for _, want := range []string{`"admin_fk"`, `"admin"`, `"admin_role"`, `"date_debut"`} {
		if !strings.Contains(sql, want) {
			t.Errorf("generated SQL missing %s:\n%s", want, sql)
		}
	}
}

func TestBuildMldForeignKeyOverrideWinsOverPattern(t *testing.T) {
	schema := EmptySchema()
	schema.ForeignKeyPattern = "{entity}_fk"
	admin := Entity{
		ID:   Uid(),
		Kind: "entity",
		Name: "Admin",
		Attributes: []Attribute{
			{ID: Uid(), Name: "id", Type: TypeInteger, Primary: true},
		},
	}
	entry := Entity{
		ID:   Uid(),
		Kind: "entity",
		Name: "Entry",
		Attributes: []Attribute{
			{ID: Uid(), Name: "id", Type: TypeInteger, Primary: true},
		},
	}
	assoc := Association{
		ID:   Uid(),
		Kind: "association",
		Name: "Owner",
		Links: []AssociationLink{
			{EntityID: admin.ID, Cardinality: Card0N, ForeignKeyColumns: []string{"owner_fk"}},
			{EntityID: entry.ID, Cardinality: Card11},
		},
		Attributes: []Attribute{},
	}
	schema.Entities = []Entity{admin, entry}
	schema.Associations = []Association{assoc}

	mld := BuildMld(schema)
	for _, table := range mld.Tables {
		if table.Name != "Entry" {
			continue
		}
		if len(table.Columns) != 2 || table.Columns[1].Name != "owner_fk" {
			t.Fatalf("entry columns = %+v, want second column owner_fk", table.Columns)
		}
		return
	}
	t.Fatal("Entry table not found in MLD")
}

func TestAliasAndForeignKeyActionsAndImport(t *testing.T) {
	schema := EmptySchema()
	entity := Entity{
		ID:   "entity-1",
		Kind: "entity",
		Name: "Admin",
		Attributes: []Attribute{
			{ID: "attr-1", Name: "id", Type: TypeInteger, Primary: true},
		},
	}
	other := Entity{
		ID:   "entity-2",
		Kind: "entity",
		Name: "log",
		Attributes: []Attribute{
			{ID: "attr-2", Name: "id", Type: TypeInteger, Primary: true},
		},
	}
	association := Association{
		ID:   "assoc-1",
		Kind: "association",
		Name: "Write",
		Links: []AssociationLink{
			{EntityID: entity.ID, Cardinality: Card0N},
			{EntityID: other.ID, Cardinality: Card11},
		},
		Attributes: []Attribute{},
	}
	inheritance := Inheritance{
		ID:        "inherit-1",
		Kind:      "inheritance",
		Name:      "Special",
		ParentID:  entity.ID,
		ChildIDs:  []Id{other.ID},
		Total:     true,
		Exclusive: true,
	}
	schema.Entities = []Entity{entity, other}
	schema.Associations = []Association{association}
	schema.Inheritances = []Inheritance{inheritance}

	state := NewState(schema)
	state = state.Apply(Action{Type: "update_entity", ID: entity.ID, Patch: json.RawMessage(`{"alias":"admin"}`)})
	state = state.Apply(Action{Type: "update_attribute", OwnerID: entity.ID, AttrID: "attr-1", Patch: json.RawMessage(`{"alias":"id_admin"}`)})
	state = state.Apply(Action{Type: "update_association", ID: association.ID, Patch: json.RawMessage(`{"alias":"write_log"}`)})
	state = state.Apply(Action{Type: "update_inheritance", ID: inheritance.ID, Patch: json.RawMessage(`{"alias":"special_log"}`)})
	state = state.Apply(Action{Type: "set_fk_pattern", ForeignKeyPattern: " {entity}_fk "})
	linkIndex := 0
	state = state.Apply(Action{Type: "set_fk_columns", AssocID: association.ID, LinkIndex: &linkIndex, ForeignKeyColumns: []string{" admin_fk "}})

	got := state.Schema
	if got.Entities[0].Alias != "admin" || got.Entities[0].Attributes[0].Alias != "id_admin" {
		t.Errorf("entity/attribute aliases not applied: %+v", got.Entities[0])
	}
	if got.Associations[0].Alias != "write_log" {
		t.Errorf("association alias = %q, want write_log", got.Associations[0].Alias)
	}
	if got.Inheritances[0].Alias != "special_log" {
		t.Errorf("inheritance alias = %q, want special_log", got.Inheritances[0].Alias)
	}
	if got.ForeignKeyPattern != "{entity}_fk" {
		t.Errorf("foreign key pattern = %q, want {entity}_fk", got.ForeignKeyPattern)
	}
	if cols := got.Associations[0].Links[0].ForeignKeyColumns; len(cols) != 1 || cols[0] != "admin_fk" {
		t.Errorf("foreign key columns = %v, want [admin_fk]", cols)
	}

	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	imported, ok := NormalizeImport(raw)
	if !ok {
		t.Fatal("NormalizeImport rejected exported schema")
	}
	if imported.ForeignKeyPattern != "{entity}_fk" ||
		imported.Entities[0].Alias != "admin" ||
		imported.Entities[0].Attributes[0].Alias != "id_admin" ||
		imported.Associations[0].Alias != "write_log" ||
		imported.Inheritances[0].Alias != "special_log" ||
		len(imported.Associations[0].Links[0].ForeignKeyColumns) != 1 ||
		imported.Associations[0].Links[0].ForeignKeyColumns[0] != "admin_fk" {
		t.Errorf("import lost naming data: %+v", imported)
	}
}
