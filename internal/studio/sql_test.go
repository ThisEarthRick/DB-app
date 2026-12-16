package studio

import (
	"encoding/json"
	"testing"
)

func TestGenerateSqlMatchesTypeScript(t *testing.T) {
	dialects := []SqlDialect{DialectPostgres, DialectMySQL, DialectSQLite}

	for _, name := range []string{"sample", "complex"} {
		t.Run(name, func(t *testing.T) {
			schema := loadSchemaFixture(t, name+".json")
			mld := BuildMld(schema)

			var expected map[string]string
			if err := json.Unmarshal(readFixture(t, name+".sql.json"), &expected); err != nil {
				t.Fatalf("parse SQL fixture: %v", err)
			}
			if len(expected) != len(dialects) {
				t.Fatalf("expected %d dialects in fixture, got %d", len(dialects), len(expected))
			}

			for _, dialect := range dialects {
				want, ok := expected[string(dialect)]
				if !ok {
					t.Fatalf("missing %s script in fixture", dialect)
				}
				got := GenerateSql(mld, dialect)
				if got != want {
					t.Errorf("%s script differs from TypeScript reference\n got:\n%s\nwant:\n%s", dialect, got, want)
				}
			}
		})
	}
}
