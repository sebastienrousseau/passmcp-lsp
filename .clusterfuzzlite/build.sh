#!/bin/bash -eu
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
# SPDX-License-Identifier: Apache-2.0
#
# Build every native Go fuzz target for ClusterFuzzLite. The list is the
# one `make fuzz` runs, so local runs and CI fuzz the same parsers.
#
# The builder compiles a package's _test.go files into the fuzzer, and an
# external test package (package x_test) in the same directory cannot be
# compiled with them. Those files hold examples and black-box tests, never
# a fuzz target, so this throwaway build image drops them first.
grep -rlE --include='*_test.go' '^package [a-z0-9_]+_test$' . | xargs -r rm --
while read -r pkg fn; do
  name=$(printf '%s_%s' "${pkg##*/}" "${fn}" | tr '[:upper:]' '[:lower:]')
  compile_native_go_fuzzer_v2 "satellion.com/passmcp-lsp/${pkg}" "${fn}" "${name}"
  # The helper prints "Could not find the function" and exits 0.
  [[ -x "${OUT}/${name}" ]] || { echo "fuzzer ${name} was not built" >&2; exit 1; }
done <<'TARGETS'
internal/jsondoc FuzzParse
internal/jsonrpc FuzzFraming
TARGETS
