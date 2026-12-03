// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
// SPDX-License-Identifier: Apache-2.0

package check

import (
	"strings"
	"testing"
)

// TestToolOutputSchemaAnyRoot holds the 2026-07-28 relaxation: an
// outputSchema may be any JSON Schema 2020-12 object, an array root
// included (the specification's own list_users example).
func TestToolOutputSchemaAnyRoot(t *testing.T) {
	src := `{"name": "list_users", "description": "d", "annotations": {"readOnlyHint": true},
  "inputSchema": {"type": "object", "properties": {}},
  "outputSchema": {"type": "array", "items": {"type": "object", "properties": {"id": {"type": "string"}}, "required": ["id"]}}}`
	if r := Analyze("tools.json", []byte(src)); r.Kind != Tools || len(r.Diagnostics) != 0 {
		t.Fatalf("%q %+v", r.Kind, r.Diagnostics)
	}
}

func TestToolHeadersValid(t *testing.T) {
	src := `{"name": "execute_sql", "description": "d", "annotations": {"readOnlyHint": true},
  "inputSchema": {"type": "object", "properties": {
    "region": {"type": "string", "x-mcp-header": "Region"},
    "limit": {"type": "integer", "x-mcp-header": "Row-Limit_2"},
    "dry": {"type": "boolean", "x-mcp-header": "!#$%&'*+.^` + "`" + `|~"},
    "x-mcp-header": {"type": "string"},
    "scope": {"type": "object", "properties": {"tenant": {"type": "string", "x-mcp-header": "Tenant"}}},
    "query": {"type": "string", "default": {"x-mcp-header": "not a schema"}}
  }, "required": ["region", "query"]}}`
	if r := Analyze("tools.json", []byte(src)); r.Kind != Tools || len(r.Diagnostics) != 0 {
		t.Fatalf("%q %+v", r.Kind, r.Diagnostics)
	}
}

func TestToolHeadersProblems(t *testing.T) {
	src := `{"name": "bad", "description": "d", "annotations": {"readOnlyHint": true},
  "inputSchema": {"type": "object", "properties": {
    "empty": {"type": "string", "x-mcp-header": ""},
    "nonstr": {"type": "string", "x-mcp-header": 7},
    "space": {"type": "string", "x-mcp-header": "Bad Name"},
    "colon": {"type": "string", "x-mcp-header": "a:b"},
    "crlf": {"type": "string", "x-mcp-header": "a\r\nb"},
    "first": {"type": "string", "x-mcp-header": "Tenant"},
    "second": {"type": "string", "x-mcp-header": "tenant"},
    "num": {"type": "number", "x-mcp-header": "Num"},
    "obj": {"type": "object", "x-mcp-header": "Obj"},
    "untyped": {"x-mcp-header": "Untyped"},
    "multi": {"type": ["string", "null"], "x-mcp-header": "Multi"},
    "list": {"type": "array", "items": {"type": "string", "x-mcp-header": "Item"}}
  },
  "anyOf": [{"properties": {"a": {"type": "string", "x-mcp-header": "Branch"}}}],
  "$defs": {"d": {"type": "string", "x-mcp-header": "Def"}},
  "if": {"properties": {"c": {"type": "string", "x-mcp-header": "Cond"}}},
  "x-mcp-header": "Root"}}`
	r := Analyze("tools.json", []byte(src))
	for _, want := range []string{
		"must not be empty",
		"must be a string",
		`"Bad Name" is not an HTTP field-name token`,
		`"a:b" is not an HTTP field-name token`,
		`"a\r\nb" is not an HTTP field-name token`,
		`"tenant" repeats "Tenant"`,
		`inputSchema.properties.num: x-mcp-header is only allowed on a property of type integer, string or boolean`,
		`inputSchema.properties.obj: x-mcp-header is only allowed`,
		`inputSchema.properties.untyped: x-mcp-header is only allowed`,
		`inputSchema.properties.multi: x-mcp-header is only allowed`,
		`inputSchema.properties.list.items: x-mcp-header is only allowed on a property statically reachable`,
		`inputSchema.anyOf[0].properties.a: x-mcp-header is only allowed on a property statically reachable`,
		`inputSchema.$defs.d: x-mcp-header is only allowed on a property statically reachable`,
		`inputSchema.if.properties.c: x-mcp-header is only allowed on a property statically reachable`,
		`inputSchema: x-mcp-header is only allowed on a property statically reachable`,
	} {
		if !has(r.Diagnostics, Error, "tool/x-mcp-header", want) {
			t.Errorf("missing tool/x-mcp-header %q", want)
		}
	}
	if t.Failed() {
		for _, d := range r.Diagnostics {
			t.Log(d.Code, d.Message)
		}
	}
	if n := strings.Count(strings.Join(codes(r.Diagnostics), "\n"), "tool/x-mcp-header"); n != 15 {
		t.Errorf("want 15 x-mcp-header errors, got %d", n)
	}
}
