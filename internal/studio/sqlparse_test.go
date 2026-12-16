package studio

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func parseSQLForTest(t *testing.T, sql string) Schema {
	t.Helper()
	schema, ok := ParseSQLSchema(sql)
	if !ok {
		t.Fatalf("ParseSQLSchema returned false for:\n%s", sql)
	}
	return schema
}

func entityByName(t *testing.T, schema Schema, name string) Entity {
	t.Helper()
	for _, entity := range schema.Entities {
		if strings.EqualFold(entity.Name, name) {
			return entity
		}
	}
	t.Fatalf("entity %q not found in %v", name, entityNames(schema))
	return Entity{}
}

func entityNames(schema Schema) []string {
	names := make([]string, 0, len(schema.Entities))
	for _, entity := range schema.Entities {
		names = append(names, entity.Name)
	}
	return names
}

func attributeByName(t *testing.T, attrs []Attribute, name string) Attribute {
	t.Helper()
	for _, attr := range attrs {
		if strings.EqualFold(attr.Name, name) {
			return attr
		}
	}
	t.Fatalf("attribute %q not found", name)
	return Attribute{}
}

func hasAttribute(attrs []Attribute, name string) bool {
	for _, attr := range attrs {
		if strings.EqualFold(attr.Name, name) {
			return true
		}
	}
	return false
}

func associationByName(t *testing.T, schema Schema, name string) Association {
	t.Helper()
	for _, assoc := range schema.Associations {
		if strings.EqualFold(assoc.Name, name) {
			return assoc
		}
	}
	t.Fatalf("association %q not found", name)
	return Association{}
}

func stripFKEntityIDs(value any) any {
	switch x := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for key, val := range x {
			if key == "fk" {
				if fk, ok := val.(map[string]any); ok {
					copied := map[string]any{}
					for k, v := range fk {
						if k != "entityId" {
							copied[k] = v
						}
					}
					out[key] = copied
					continue
				}
			}
			out[key] = stripFKEntityIDs(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = stripFKEntityIDs(val)
		}
		return out
	default:
		return value
	}
}

func mldTableNames(mld Mld) []string {
	names := make([]string, 0, len(mld.Tables))
	for _, table := range mld.Tables {
		names = append(names, table.Name)
	}
	return names
}

func TestParseSQLRoundTripSamplePostgres(t *testing.T) {
	schema := loadSchemaFixture(t, "sample.json")
	mld := BuildMld(schema)
	sql := GenerateSql(mld, DialectPostgres)
	parsed := parseSQLForTest(t, sql)

	if len(parsed.Entities) == 0 {
		t.Fatal("no entities parsed from generated PostgreSQL script")
	}
	if parsed.Name != "Schéma importé" {
		t.Fatalf("unexpected schema name %q", parsed.Name)
	}
	for _, entity := range parsed.Entities {
		if entity.X == 0 && entity.Y == 0 {
			t.Fatalf("entity %q was not laid out", entity.Name)
		}
	}

	got := stripFKEntityIDs(normalizeMLDValue(t, toJSONValue(t, BuildMld(parsed))))
	want := stripFKEntityIDs(normalizeMLDValue(t, toJSONValue(t, mld)))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("roundtrip MLD differs\n got: %s\nwant: %s",
			mustJSONString(t, got), mustJSONString(t, want))
	}
}

func TestParseSQLGeneratedDialects(t *testing.T) {
	schema := loadSchemaFixture(t, "sample.json")
	mld := BuildMld(schema)
	wantTables := mldTableNames(mld)

	for _, dialect := range []SqlDialect{DialectPostgres, DialectMySQL, DialectSQLite} {
		t.Run(string(dialect), func(t *testing.T) {
			sql := GenerateSql(mld, dialect)
			parsed := parseSQLForTest(t, sql)
			gotTables := mldTableNames(BuildMld(parsed))
			if !reflect.DeepEqual(gotTables, wantTables) {
				t.Errorf("tables differ\n got: %v\nwant: %v", gotTables, wantTables)
			}
			if len(parsed.Entities) != len(schema.Entities) {
				t.Errorf("entity count = %d, want %d", len(parsed.Entities), len(schema.Entities))
			}
		})
	}
}

func TestParseSQLInlineForeignKeysAndConstraints(t *testing.T) {
	sql := `
-- Clients table
CREATE TABLE clients (
  id INTEGER PRIMARY KEY AUTO_INCREMENT,
  email VARCHAR(120) NOT NULL UNIQUE,
  name VARCHAR(80),
  active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  CHECK (name <> '')
);
CREATE TABLE orders (
  id BIGINT IDENTITY PRIMARY KEY,
  client_id INT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  total DECIMAL(10, 2) NOT NULL,
  ref CHAR(36) UNIQUE,
  CONSTRAINT fk_orders_client FOREIGN KEY (client_id) REFERENCES clients (id)
);
`
	schema := parseSQLForTest(t, sql)
	if len(schema.Entities) != 2 {
		t.Fatalf("entities = %v, want 2", entityNames(schema))
	}

	clients := entityByName(t, schema, "clients")
	if len(clients.Attributes) != 5 {
		t.Fatalf("clients attributes = %d, want 5", len(clients.Attributes))
	}
	id := attributeByName(t, clients.Attributes, "id")
	if !id.Primary || id.Nullable || !id.AutoIncrement || id.Type != TypeInteger {
		t.Errorf("unexpected id attribute: %+v", id)
	}
	email := attributeByName(t, clients.Attributes, "email")
	if email.Unique != true || email.Nullable || email.Type != TypeVarchar || email.Size != "120" {
		t.Errorf("unexpected email attribute: %+v", email)
	}
	active := attributeByName(t, clients.Attributes, "active")
	if active.Type != TypeBoolean || active.Nullable || active.Size != "" {
		t.Errorf("unexpected active attribute: %+v", active)
	}

	orders := entityByName(t, schema, "orders")
	ordersID := attributeByName(t, orders.Attributes, "id")
	if !ordersID.Primary || !ordersID.AutoIncrement || ordersID.Type != TypeBigint {
		t.Errorf("unexpected orders id attribute: %+v", ordersID)
	}
	if hasAttribute(orders.Attributes, "client_id") {
		t.Errorf("orders should not keep client_id: %+v", orders.Attributes)
	}
	total := attributeByName(t, orders.Attributes, "total")
	if total.Type != TypeDecimal || total.Size != "10,2" || total.Nullable {
		t.Errorf("unexpected total attribute: %+v", total)
	}
	ref := attributeByName(t, orders.Attributes, "ref")
	if ref.Type != TypeVarchar || ref.Size != "36" || !ref.Unique {
		t.Errorf("unexpected ref attribute: %+v", ref)
	}

	if len(schema.Associations) != 1 {
		t.Fatalf("associations = %d, want 1 (duplicate FK declarations must merge)", len(schema.Associations))
	}
	assoc := schema.Associations[0]
	if assoc.Name != "orders_clients" {
		t.Errorf("association name = %q, want orders_clients", assoc.Name)
	}
	if len(assoc.Links) != 2 {
		t.Fatalf("association links = %d, want 2", len(assoc.Links))
	}
	parent := assoc.Links[0]
	child := assoc.Links[1]
	if parent.EntityID != clients.ID || parent.Cardinality != Card0N {
		t.Errorf("unexpected parent link: %+v (client id %s)", parent, clients.ID)
	}
	if child.EntityID != orders.ID || child.Cardinality != Card11 {
		t.Errorf("unexpected child link: %+v (orders id %s)", child, orders.ID)
	}

	mld := BuildMld(schema)
	ordersTable := mldTableNames(mld)
	if len(ordersTable) != 2 {
		t.Fatalf("MLD tables = %v, want 2", ordersTable)
	}
	foundFK := false
	for _, table := range mld.Tables {
		if table.Label != "orders" {
			continue
		}
		for _, col := range table.Columns {
			if col.FK != nil && col.References != nil && col.References.TableName == "clients" {
				foundFK = true
				if col.Name != "client_id" {
					t.Errorf("MLD foreign key column = %q, want client_id", col.Name)
				}
			}
		}
	}
	if !foundFK {
		t.Errorf("MLD orders table has no foreign key to clients: %+v", mld.Tables)
	}
}

func TestParseSQLJoinTableBecomesAssociation(t *testing.T) {
	sql := `
CREATE TABLE auteurs (
  id INT PRIMARY KEY,
  nom VARCHAR(50) NOT NULL
);
CREATE TABLE livres (
  id INT PRIMARY KEY,
  titre VARCHAR(100) NOT NULL
);
CREATE TABLE livre_auteur (
  livre_id INT NOT NULL,
  auteur_id INT NOT NULL,
  role VARCHAR(30) NOT NULL,
  PRIMARY KEY (livre_id, auteur_id),
  CONSTRAINT fk_la_livre FOREIGN KEY (livre_id) REFERENCES livres(id),
  CONSTRAINT fk_la_auteur FOREIGN KEY (auteur_id) REFERENCES auteurs(id)
);
`
	schema := parseSQLForTest(t, sql)
	if len(schema.Entities) != 2 {
		t.Fatalf("entities = %v, want auteurs and livres", entityNames(schema))
	}
	if len(schema.Associations) != 1 {
		t.Fatalf("associations = %d, want 1", len(schema.Associations))
	}
	assoc := associationByName(t, schema, "livre_auteur")
	if len(assoc.Links) != 2 {
		t.Fatalf("links = %d, want 2", len(assoc.Links))
	}
	for _, link := range assoc.Links {
		if link.Cardinality != Card1N {
			t.Errorf("link cardinality = %q, want 1,n", link.Cardinality)
		}
	}
	if len(assoc.Attributes) != 1 {
		t.Fatalf("association attributes = %d, want role only", len(assoc.Attributes))
	}
	role := assoc.Attributes[0]
	if role.Name != "role" || role.Type != TypeVarchar || role.Size != "30" || role.Nullable {
		t.Errorf("unexpected role attribute: %+v", role)
	}

	mld := BuildMld(schema)
	if len(mld.Tables) != 3 {
		t.Fatalf("MLD tables = %v, want 3", mldTableNames(mld))
	}
	foundJoin := false
	for _, table := range mld.Tables {
		if table.Source == "Association livre_auteur" {
			foundJoin = true
			if len(table.Columns) != 3 {
				t.Errorf("join table columns = %d, want 3", len(table.Columns))
			}
			columnNames := []string{}
			for _, col := range table.Columns {
				columnNames = append(columnNames, col.Name)
			}
			if !reflect.DeepEqual(columnNames, []string{"livre_id", "auteur_id", "role"}) {
				t.Errorf("join table column names = %v, want [livre_id auteur_id role]", columnNames)
			}
		}
	}
	if !foundJoin {
		t.Errorf("no MLD table for association livre_auteur: %+v", mld.Tables)
	}
}

func TestParseSQLAlterTableForeignKeyAndQuotedNames(t *testing.T) {
	sql := "CREATE TABLE \"public\".\"auteurs\" (\"id\" INT PRIMARY KEY, \"nom\" TEXT);\n" +
		"CREATE TABLE [livres] ([id] INT PRIMARY KEY, [titre] VARCHAR(80), [auteur_id] INT NOT NULL);\n" +
		"ALTER TABLE [livres] ADD CONSTRAINT fk_livre_auteur FOREIGN KEY ([auteur_id]) REFERENCES \"auteurs\" (\"id\");\n" +
		"ALTER TABLE `auteurs` ADD COLUMN `pays` VARCHAR(40) NULL;\n" +
		"CREATE INDEX idx_livres_titre ON livres(titre);\n"
	schema := parseSQLForTest(t, sql)
	if len(schema.Entities) != 2 {
		t.Fatalf("entities = %v, want auteurs and livres", entityNames(schema))
	}
	auteurs := entityByName(t, schema, "auteurs")
	if !hasAttribute(auteurs.Attributes, "pays") {
		t.Errorf("ALTER TABLE ADD COLUMN not applied: %+v", auteurs.Attributes)
	}
	livres := entityByName(t, schema, "livres")
	if hasAttribute(livres.Attributes, "auteur_id") {
		t.Errorf("FK column auteur_id should be removed: %+v", livres.Attributes)
	}
	if len(schema.Associations) != 1 || schema.Associations[0].Name != "livres_auteurs" {
		t.Fatalf("associations = %+v, want livres_auteurs", schema.Associations)
	}
	assoc := schema.Associations[0]
	if assoc.Links[0].Cardinality != Card0N || assoc.Links[1].Cardinality != Card11 {
		t.Errorf("unexpected links: %+v", assoc.Links)
	}
}

func TestParseSQLAlterPrimaryKeyAndIfNotExists(t *testing.T) {
	sql := `/* comment with ; semicolons ; inside */
CREATE TABLE t (
  id INT NOT NULL,
  code SERIAL,
  name VARCHAR(20),
  score INT
);
ALTER TABLE t ADD PRIMARY KEY (id);
ALTER TABLE t ADD COLUMN IF NOT EXISTS name VARCHAR(50);
ALTER TABLE t ADD COLUMN IF NOT EXISTS email VARCHAR(80);
ALTER TABLE t ADD CONSTRAINT uq_code UNIQUE (code);
`
	schema := parseSQLForTest(t, sql)
	if len(schema.Entities) != 1 {
		t.Fatalf("entities = %v, want 1", entityNames(schema))
	}
	entity := schema.Entities[0]
	id := attributeByName(t, entity.Attributes, "id")
	if !id.Primary || id.Nullable {
		t.Errorf("ALTER TABLE ADD PRIMARY KEY not applied: %+v", id)
	}
	code := attributeByName(t, entity.Attributes, "code")
	if !code.AutoIncrement || !code.Unique || code.Type != TypeInteger {
		t.Errorf("unexpected code attribute: %+v", code)
	}
	nameCount := 0
	for _, attr := range entity.Attributes {
		if attr.Name == "name" {
			nameCount++
			if attr.Size != "20" {
				t.Errorf("existing column was replaced: %+v", attr)
			}
		}
	}
	if nameCount != 1 {
		t.Errorf("name column count = %d, want 1", nameCount)
	}
	if !hasAttribute(entity.Attributes, "email") {
		t.Errorf("missing email column: %+v", entity.Attributes)
	}
	mld := BuildMld(schema)
	if len(mld.Issues) != 0 {
		t.Errorf("unexpected MLD issues: %+v", mld.Issues)
	}
}

func TestParseSQLSelfReferencingForeignKey(t *testing.T) {
	sql := `
CREATE TABLE employees (
  id INT PRIMARY KEY,
  name VARCHAR(80) NOT NULL,
  manager_id INT NULL,
  CONSTRAINT fk_employee_manager FOREIGN KEY (manager_id) REFERENCES employees(id)
);
CREATE TABLE departments (
  id INT PRIMARY KEY,
  label VARCHAR(60) NOT NULL,
  parent_id INT NOT NULL UNIQUE,
  FOREIGN KEY (parent_id) REFERENCES departments(id)
);
`
	schema := parseSQLForTest(t, sql)
	if len(schema.Entities) != 2 {
		t.Fatalf("entities = %v, want employees and departments", entityNames(schema))
	}
	if len(schema.Associations) != 2 {
		t.Fatalf("associations = %d, want 2 self associations", len(schema.Associations))
	}

	employees := entityByName(t, schema, "employees")
	if hasAttribute(employees.Attributes, "manager_id") {
		t.Errorf("employees should not keep manager_id: %+v", employees.Attributes)
	}
	employeeAssoc := associationByName(t, schema, "employees_employees")
	if len(employeeAssoc.Links) != 2 {
		t.Fatalf("employees association links = %d, want 2", len(employeeAssoc.Links))
	}
	for _, link := range employeeAssoc.Links {
		if link.EntityID != employees.ID {
			t.Errorf("employees association link = %+v, want entity %s", link, employees.ID)
		}
	}
	if employeeAssoc.Links[0].Cardinality != Card0N || employeeAssoc.Links[1].Cardinality != Card01 {
		t.Errorf("unexpected employees links: %+v", employeeAssoc.Links)
	}

	departments := entityByName(t, schema, "departments")
	if hasAttribute(departments.Attributes, "parent_id") {
		t.Errorf("departments should not keep parent_id: %+v", departments.Attributes)
	}
	departmentAssoc := associationByName(t, schema, "departments_departments")
	if len(departmentAssoc.Links) != 2 {
		t.Fatalf("departments association links = %d, want 2", len(departmentAssoc.Links))
	}
	for _, link := range departmentAssoc.Links {
		if link.EntityID != departments.ID {
			t.Errorf("departments association link = %+v, want entity %s", link, departments.ID)
		}
	}
	if departmentAssoc.Links[0].Cardinality != Card01 || departmentAssoc.Links[1].Cardinality != Card11 {
		t.Errorf("unexpected departments links: %+v", departmentAssoc.Links)
	}

	mld := BuildMld(schema)
	if len(mld.Issues) != 0 {
		t.Errorf("unexpected MLD issues: %+v", mld.Issues)
	}
	for _, table := range mld.Tables {
		switch table.Label {
		case "employees":
			found := false
			for _, col := range table.Columns {
				if col.References == nil || col.References.TableName != table.Name {
					continue
				}
				found = true
				if col.Name != "manager_id" {
					t.Errorf("employees self FK column = %q, want manager_id", col.Name)
				}
				if !col.Nullable || col.Unique || col.Primary {
					t.Errorf("unexpected employees self FK column: %+v", col)
				}
			}
			if !found {
				t.Errorf("employees table has no self-referencing FK: %+v", table.Columns)
			}
		case "departments":
			found := false
			for _, col := range table.Columns {
				if col.References == nil || col.References.TableName != table.Name {
					continue
				}
				found = true
				if col.Name != "parent_id" {
					t.Errorf("departments self FK column = %q, want parent_id", col.Name)
				}
				if col.Nullable || !col.Unique || col.Primary {
					t.Errorf("unexpected departments self FK column: %+v", col)
				}
			}
			if !found {
				t.Errorf("departments table has no self-referencing FK: %+v", table.Columns)
			}
		}
	}

	for _, dialect := range []SqlDialect{DialectPostgres, DialectMySQL, DialectSQLite} {
		generated := GenerateSql(mld, dialect)
		if !strings.Contains(generated, "REFERENCES") {
			t.Errorf("%s script has no self-referencing foreign key:\n%s", dialect, generated)
		}
		reimported := parseSQLForTest(t, generated)
		if len(reimported.Entities) != 2 || len(reimported.Associations) != 2 {
			t.Errorf("%s roundtrip: entities = %v, associations = %d", dialect, entityNames(reimported), len(reimported.Associations))
		}
	}
}

func TestParseSQLPreservesCompositeForeignKeyColumnNames(t *testing.T) {
	sql := `
CREATE TABLE parents (
  a INT NOT NULL,
  b INT NOT NULL,
  label VARCHAR(40),
  PRIMARY KEY (b, a)
);
CREATE TABLE children (
  id INT PRIMARY KEY,
  fk_b INT NOT NULL,
  fk_a INT NOT NULL,
  note VARCHAR(40),
  FOREIGN KEY (fk_a, fk_b) REFERENCES parents (a, b)
);
`
	schema := parseSQLForTest(t, sql)
	mld := BuildMld(schema)
	for _, table := range mld.Tables {
		if table.Label != "children" {
			continue
		}
		got := map[string]bool{}
		for _, col := range table.Columns {
			if col.References != nil {
				got[col.Name] = true
			}
		}
		if !got["fk_a"] || !got["fk_b"] || len(got) != 2 {
			t.Errorf("children FK columns = %v, want fk_a and fk_b", got)
		}
		return
	}
	t.Fatal("children table not found in MLD")
}

func TestParseSQLSelfReferencingAlterForeignKey(t *testing.T) {
	sql := `
CREATE TABLE categories (
  id INT PRIMARY KEY,
  name VARCHAR(50) NOT NULL,
  parent_id INT
);
ALTER TABLE categories ADD CONSTRAINT fk_categories_parent FOREIGN KEY (parent_id) REFERENCES categories(id);
`
	schema := parseSQLForTest(t, sql)
	if len(schema.Entities) != 1 {
		t.Fatalf("entities = %v, want categories only", entityNames(schema))
	}
	if len(schema.Associations) != 1 {
		t.Fatalf("associations = %d, want 1", len(schema.Associations))
	}
	categories := schema.Entities[0]
	if hasAttribute(categories.Attributes, "parent_id") {
		t.Errorf("categories should not keep parent_id: %+v", categories.Attributes)
	}
	assoc := schema.Associations[0]
	if len(assoc.Links) != 2 || assoc.Links[0].EntityID != categories.ID || assoc.Links[1].EntityID != categories.ID {
		t.Errorf("unexpected self association links: %+v", assoc.Links)
	}
}

func TestParseImport(t *testing.T) {
	schema := EmptySchema()
	schema.Entities = append(schema.Entities, Entity{
		ID: Uid(), Kind: "entity", Name: "Client",
		Attributes: []Attribute{{ID: Uid(), Name: "id", Type: TypeInteger, Primary: true}},
	})
	raw, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	got, fromSQL, err := ParseImport(raw)
	if err != nil {
		t.Fatalf("ParseImport valid JSON: %v", err)
	}
	if fromSQL {
		t.Errorf("valid JSON was marked as SQL")
	}
	if len(got.Entities) != 1 || got.Entities[0].Name != "Client" {
		t.Errorf("unexpected imported schema: %+v", got)
	}

	withBOM := append([]byte{0xEF, 0xBB, 0xBF}, raw...)
	if got, fromSQL, err := ParseImport(withBOM); err != nil || fromSQL || len(got.Entities) != 1 {
		t.Errorf("BOM JSON import = schema %+v, fromSQL %v, err %v", got, fromSQL, err)
	}

	if _, _, err := ParseImport([]byte(`{"name": "broken"`)); !errors.Is(err, ErrInvalidJSON) {
		t.Errorf("malformed JSON error = %v, want ErrInvalidJSON", err)
	}
	if _, _, err := ParseImport([]byte(`{"hello": "world"}`)); !errors.Is(err, ErrInvalidSchema) {
		t.Errorf("wrong shape JSON error = %v, want ErrInvalidSchema", err)
	}
	if _, _, err := ParseImport([]byte("this is not sql")); !errors.Is(err, ErrInvalidSQL) {
		t.Errorf("garbage error = %v, want ErrInvalidSQL", err)
	}
	if _, _, err := ParseImport([]byte("CREATE INDEX idx ON t(c);")); !errors.Is(err, ErrInvalidSQL) {
		t.Errorf("SQL without table error = %v, want ErrInvalidSQL", err)
	}
	got, fromSQL, err = ParseImport([]byte("CREATE TABLE t (id INT PRIMARY KEY);"))
	if err != nil {
		t.Fatalf("ParseImport SQL: %v", err)
	}
	if !fromSQL {
		t.Errorf("SQL import was not marked as SQL")
	}
	if len(got.Entities) != 1 || got.Entities[0].Name != "t" {
		t.Errorf("unexpected SQL imported schema: %+v", got)
	}
	sqlWithBOM := append([]byte{0xEF, 0xBB, 0xBF}, []byte("CREATE TABLE t (id INT PRIMARY KEY);")...)
	if got, fromSQL, err := ParseImport(sqlWithBOM); err != nil || !fromSQL || len(got.Entities) != 1 {
		t.Errorf("BOM SQL import = schema %+v, fromSQL %v, err %v", got, fromSQL, err)
	}
	if _, ok := ParseSQLSchema("\uFEFFCREATE TABLE t (id INT PRIMARY KEY);"); !ok {
		t.Errorf("ParseSQLSchema did not handle a BOM")
	}
}
