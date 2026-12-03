// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
// SPDX-License-Identifier: Apache-2.0

package check

import (
	"regexp"
	"strings"

	"satellion.com/passmcp-lsp/internal/jsondoc"
)

// The x-mcp-header rules of MCP 2026-07-28 (server/tools, "x-mcp-header",
// and basic/transports/streamable-http, "Custom Headers from Tool
// Parameters"). Every constraint is a MUST, and a client on the
// Streamable HTTP transport MUST exclude a tool that breaks one from
// tools/list, so each is an error.

// headerAnnotation is one x-mcp-header in an inputSchema: its value, the
// schema that carries it, that schema's path, and whether that schema is
// a property reached from the root through a chain of properties keys
// alone, the only place the specification allows the annotation.
type headerAnnotation struct {
	value, schema *jsondoc.Node
	path          jsondoc.Path
	reachable     bool
}

// httpToken is RFC 9110's field-name syntax, 1*tchar. It admits no
// control character, so it also enforces the rule against CR and LF.
var httpToken = regexp.MustCompile("^[!#$%&'*+\\-.^_`|~0-9A-Za-z]+$")

var headerTypes = map[string]bool{"integer": true, "string": true, "boolean": true}

const headerExcluded = "a client on the Streamable HTTP transport drops this tool from tools/list"

// checkHeaders checks every x-mcp-header annotation in an inputSchema.
func checkHeaders(in *jsondoc.Node) []Diagnostic {
	var found []headerAnnotation
	collectHeaders(in, jsondoc.Path{}.Key("inputSchema"), true, &found)
	var out []Diagnostic
	seen := map[string]string{}
	for _, h := range found {
		out = append(out, headerValue(h.value, seen)...)
		out = append(out, headerPlacement(h)...)
	}
	return out
}

// collectHeaders walks the subschema keywords of s. chain is true while
// every step from the root has been a properties key; the root itself is
// on the chain but is not a property.
func collectHeaders(s *jsondoc.Node, path jsondoc.Path, chain bool, out *[]headerAnnotation) {
	if s.Kind != jsondoc.Object {
		return
	}
	if v := s.Get("x-mcp-header"); v != nil {
		*out = append(*out, headerAnnotation{value: v, schema: s, path: path, reachable: chain && len(path) > 1})
	}
	for _, m := range s.Members {
		switch m.Key {
		case "properties":
			collectMembers(m.Value, path.Key(m.Key), chain, out)
		case "$defs", "definitions", "patternProperties", "dependentSchemas":
			collectMembers(m.Value, path.Key(m.Key), false, out)
		case "items", "additionalProperties", "not", "contains", "if", "then", "else",
			"propertyNames", "unevaluatedProperties", "unevaluatedItems", "contentSchema":
			collectHeaders(m.Value, path.Key(m.Key), false, out)
		case "anyOf", "oneOf", "allOf", "prefixItems":
			for i, it := range m.Value.Items {
				collectHeaders(it, path.Key(m.Key).Index(i), false, out)
			}
		}
	}
}

func collectMembers(n *jsondoc.Node, path jsondoc.Path, chain bool, out *[]headerAnnotation) {
	for _, p := range n.Members {
		collectHeaders(p.Value, path.Key(p.Key), chain, out)
	}
}

// headerValue checks the value names a header, and no other annotation in
// the schema names the same one ignoring case.
func headerValue(v *jsondoc.Node, seen map[string]string) []Diagnostic {
	switch {
	case v.Kind != jsondoc.String:
		return []Diagnostic{at(v, Error, "tool/x-mcp-header", "x-mcp-header must be a string, the {name} in Mcp-Param-{name}; %s", headerExcluded)}
	case v.Str == "":
		return []Diagnostic{at(v, Error, "tool/x-mcp-header", "x-mcp-header must not be empty; %s", headerExcluded)}
	case !httpToken.MatchString(v.Str):
		return []Diagnostic{at(v, Error, "tool/x-mcp-header",
			"x-mcp-header %q is not an HTTP field-name token (RFC 9110 section 5.1: letters, digits and !#$%%&'*+-.^_`|~); %s", v.Str, headerExcluded)}
	}
	k := strings.ToLower(v.Str)
	if first, dup := seen[k]; dup {
		return []Diagnostic{at(v, Error, "tool/x-mcp-header",
			"x-mcp-header %q repeats %q; the values must be unique ignoring case; %s", v.Str, first, headerExcluded)}
	}
	seen[k] = v.Str
	return nil
}

// headerPlacement checks the annotation sits on a statically reachable
// property of a primitive type other than number.
func headerPlacement(h headerAnnotation) []Diagnostic {
	if !h.reachable {
		return []Diagnostic{at(h.value, Error, "tool/x-mcp-header",
			"%s: x-mcp-header is only allowed on a property statically reachable from the root through properties keys alone, not through items, a composition or conditional keyword, $defs or $ref; %s", h.path, headerExcluded)}
	}
	if ty := h.schema.Get("type"); ty == nil || ty.Kind != jsondoc.String || !headerTypes[ty.Str] {
		return []Diagnostic{at(h.value, Error, "tool/x-mcp-header",
			"%s: x-mcp-header is only allowed on a property of type integer, string or boolean (not number); %s", h.path, headerExcluded)}
	}
	return nil
}
