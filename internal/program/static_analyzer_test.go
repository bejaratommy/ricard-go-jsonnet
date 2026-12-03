/*
Copyright 2016 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package program

import (
	"strings"
	"testing"

	"github.com/google/go-jsonnet/ast"
)

func TestSimpleNull(t *testing.T) {
	ast := &ast.LiteralNull{}
	err := analyze(ast)
	if err != nil {
		t.Errorf("Unexpected error: %+v", err)
	}
	if len(ast.FreeVariables()) != 0 {
		t.Errorf("Unexpected free variabled %+v", ast.FreeVariables())
	}
}

func hasTheseFreeVars(returned ast.Identifiers, expected ast.Identifiers) bool {
	if len(returned) != len(expected) {
		return false
	}
	for i := range expected {
		if returned[i] != expected[i] {
			return false
		}
	}
	return true
}

func TestSimpleLocal(t *testing.T) {
	node := &ast.Local{
		Binds: ast.LocalBinds{
			ast.LocalBind{
				Variable: "x",
				Body:     &ast.LiteralNull{},
			},
		},
		Body: &ast.Var{Id: "x"},
	}

	err := analyze(node)
	if err != nil {
		t.Errorf("Unexpected error: %+v", err)
	}
	if len(node.FreeVariables()) != 0 {
		t.Errorf("Unexpected free variables %+v in root local. Expected none.", node.FreeVariables())
	}
	returned := node.Body.FreeVariables()
	expectedVars := ast.Identifiers{"x"}
	if !hasTheseFreeVars(returned, expectedVars) {
		t.Errorf("Unexpected free variables %+v in local body. Expected %+v.", returned, expectedVars)
	}
}

func TestObjectScopeErrors(t *testing.T) {
	for _, tc := range []struct{ name, snippet, want string }{
		{"comprehension", `{ local x = ["a"], [key]: key for key in x }`, "object locals are only available in field values"},
		{"field name", `{ local x = "a", [x]: true }`, "object locals are not available in field names"},
		{"ordinary variable", `x`, "Unknown variable: x"},
		{"object body", `{ a: x }`, "Unknown variable: x"},
		{"ordinary call", `local f = { "$objectFlatMerge": function(x) x }; f["$objectFlatMerge"](x)`, "Unknown variable: x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := SnippetToAST("test", "", tc.snippet)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
			if strings.HasPrefix(tc.want, "Unknown variable:") && strings.Contains(err.Error(), "while") {
				t.Fatalf("unrelated error gained object scope context: %v", err)
			}
		})
	}
	for _, snippet := range []string{
		`{ local x = "value", [key]: x for key in ["a"] }`,
		`local x = ["a"]; { [key]: key for key in x }`,
		`local x = "a"; { local x = "value", [x]: x }`,
	} {
		if _, err := SnippetToAST("test", "", snippet); err != nil {
			t.Errorf("valid snippet %s: %v", snippet, err)
		}
	}
}
