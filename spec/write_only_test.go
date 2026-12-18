// SPDX-License-Identifier: MPL-2.0

package spec_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/doitintl/terraform-plugin-codegen-spec/schema"
	"github.com/doitintl/terraform-plugin-codegen-spec/spec"
)

const document = `{"version":"0.2","provider":{"name":"example"},"resources":[{"name":"connection","schema":{%s}}]}`

func TestWriteOnlyRoundTrip(t *testing.T) {
	t.Parallel()
	for kind, extra := range map[string]string{
		"bool": "", "dynamic": "", "float64": "", "int64": "", "number": "", "string": "",
		"list": `,"element_type":{"string":{}}`, "map": `,"element_type":{"string":{}}`,
		"object":        `,"attribute_types":[{"name":"value","string":{}}]`,
		"single_nested": "", "list_nested": `,"nested_object":{}`, "map_nested": `,"nested_object":{}`,
	} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			attrs := fmt.Sprintf(`"attributes":[{"name":"secret","%s":{"computed_optional_required":"optional","write_only":true%s}}]`, kind, extra)
			data := []byte(fmt.Sprintf(document, attrs))
			for range 2 {
				result, err := spec.Parse(t.Context(), data)
				if err != nil {
					t.Fatal(err)
				}
				a := result.Resources[0].Schema.Attributes[0]
				if !a.IsWriteOnly() || a.Computability() != schema.Optional {
					t.Fatalf("lost %s settings", kind)
				}
				data, err = json.Marshal(result)
				if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestWriteOnlySchema(t *testing.T) {
	t.Parallel()
	example := string(testReadFile("v0.2/example.json"))
	if _, err := spec.Parse(t.Context(), []byte(example)); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"legacy":      strings.Replace(example, "0.2", "0.1", 1),
		"non-boolean": strings.Replace(example, `"write_only": true`, `"write_only": "true"`, 1),
		"set":         fmt.Sprintf(document, `"attributes":[{"name":"x","set":{"computed_optional_required":"optional","element_type":{"string":{}},"write_only":true}}]`),
		"nested set":  fmt.Sprintf(document, `"attributes":[{"name":"x","set_nested":{"computed_optional_required":"optional","nested_object":{},"write_only":true}}]`),
		"block":       fmt.Sprintf(document, `"blocks":[{"name":"x","single_nested":{"write_only":true}}]`),
		"provider":    `{"version":"0.2","provider":{"name":"p","schema":{"attributes":[{"name":"x","string":{"optional_required":"optional","write_only":true}}]}}}`,
		"data source": `{"version":"0.2","provider":{"name":"p"},"datasources":[{"name":"d","schema":{"attributes":[{"name":"x","string":{"computed_optional_required":"computed","write_only":true}}]}}]}`,
	} {
		if err := spec.Validate(t.Context(), []byte(data)); err == nil {
			t.Errorf("%s unexpectedly accepted", name)
		}
	}
}

func TestWriteOnlyValidation(t *testing.T) {
	t.Parallel()
	const secret = `{"name":"token","string":{"computed_optional_required":"optional","write_only":true}}`
	const nested = `{"name":"inner","single_nested":{"computed_optional_required":"required","attributes":[` + secret + `]}}`
	for name, tc := range map[string]struct{ fields, reason string }{
		"computed":                   {`"attributes":[` + strings.Replace(secret, `"optional"`, `"computed"`, 1) + `]`, "required or optional"},
		"computed optional":          {`"attributes":[` + strings.Replace(secret, `"optional"`, `"computed_optional"`, 1) + `]`, "required or optional"},
		"default":                    {`"attributes":[` + strings.Replace(secret, `"write_only"`, `"default":{"static":"x"},"write_only"`, 1) + `]`, "cannot have a default"},
		"mixed":                      {`"attributes":[{"name":"outer","single_nested":{"computed_optional_required":"required","write_only":true,"attributes":[` + strings.Replace(secret, "true", "false", 1) + `]}}]`, "parent is write-only"},
		"computed ancestor":          {`"attributes":[{"name":"outer","list_nested":{"computed_optional_required":"computed","nested_object":{"attributes":[` + nested + `]}}}]`, "inside a computed attribute"},
		"computed optional ancestor": {`"attributes":[{"name":"outer","map_nested":{"computed_optional_required":"computed_optional","nested_object":{"attributes":[` + nested + `]}}}]`, "inside a computed attribute"},
		"set ancestor":               {`"attributes":[{"name":"outer","set_nested":{"computed_optional_required":"required","nested_object":{"attributes":[` + nested + `]}}}]`, "inside a set"},
		"set block":                  {`"blocks":[{"name":"outer","set_nested":{"nested_object":{"blocks":[{"name":"group","single_nested":{"attributes":[` + nested + `]}}]}}}]`, "inside a set"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := spec.Parse(t.Context(), []byte(fmt.Sprintf(document, tc.fields)))
			if err == nil || !strings.Contains(err.Error(), tc.reason) || !strings.Contains(err.Error(), `resource "connection"`) || !strings.Contains(err.Error(), `attribute "token"`) {
				t.Fatalf("unexpected error: %v", err)
			}
			if strings.Contains(tc.fields, "outer") && !strings.Contains(err.Error(), "outer") {
				t.Errorf("missing ancestor: %v", err)
			}
		})
	}
}
