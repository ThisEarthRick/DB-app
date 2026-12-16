package studio

import (
	"reflect"
	"testing"
)

func TestBuildMldMatchesTypeScript(t *testing.T) {
	for _, name := range []string{"sample", "complex"} {
		t.Run(name, func(t *testing.T) {
			schema := loadSchemaFixture(t, name+".json")

			got := normalizeMLDValue(t, toJSONValue(t, BuildMld(schema)))
			want := normalizeMLDValue(t, decodeJSONValue(t, readFixture(t, name+".mld.json")))

			if !reflect.DeepEqual(got, want) {
				t.Errorf("MLD differs from TypeScript reference\n got: %s\nwant: %s",
					mustJSONString(t, got), mustJSONString(t, want))
			}
		})
	}
}
