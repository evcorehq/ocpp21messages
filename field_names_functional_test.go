//go:build !unit && !integration

package ocpp21messages

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// messageFiles matches the source file of each request and each response.
const messageFiles = "*/re[qs]*.go"

// constructorPrefix starts the name of the constructor of a message.
const constructorPrefix = "New"

// fieldsParameter is the parameter of a constructor.
const fieldsParameter = "fields"

// firstNode is the index of the first receiver and of its first name.
const firstNode = 0

// typeKeyword is a word of Go, so a field for it has the name typeField.
const (
	typeKeyword = "type"
	typeField   = "typ"
)

// TestMessages_FieldsKeepTheirName checks that each constructor copies a field
// to the field of the same name, and that each accessor returns the field of
// its name. A message with two fields of one type compiles when they are
// exchanged, such as report and clear of CustomerInformationRequest. The JSON
// library does not see it either, because it reads and writes through the same
// two functions.
func TestMessages_FieldsKeepTheirName(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob(messageFiles)
	if err != nil || paths == nil {
		t.Fatalf("no message files: %v", err)
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			checkFieldNames(t, path)
		})
	}
}

// checkFieldNames checks each constructor and each accessor of a file.
func checkFieldNames(t *testing.T, path string) {
	t.Helper()

	file, err := parser.ParseFile(
		token.NewFileSet(), path, nil, parser.SkipObjectResolution,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, decl := range file.Decls {
		function, isFunction := decl.(*ast.FuncDecl)

		switch {
		case !isFunction:
		case function.Recv != nil:
			receiver := function.Recv.List[firstNode].Names[firstNode].Name
			checkRead(t, function.Name.Name, receiver, function.Body)
		case strings.HasPrefix(function.Name.Name, constructorPrefix):
			checkConstructor(t, function.Body)
		default:
		}
	}
}

// checkConstructor checks each field that the composite literals of body set.
func checkConstructor(t *testing.T, body ast.Node) {
	t.Helper()

	for node := range ast.Preorder(body) {
		pair, isPair := node.(*ast.KeyValueExpr)
		if !isPair {
			continue
		}

		key, isName := pair.Key.(*ast.Ident)
		if isName {
			checkRead(t, key.Name, fieldsParameter, pair.Value)
		}
	}
}

// checkRead checks that body reads one field of owner, the field with the given
// name.
func checkRead(t *testing.T, name, owner string, body ast.Node) {
	t.Helper()

	var read []string

	for node := range ast.Preorder(body) {
		selector, isSelector := node.(*ast.SelectorExpr)
		if isSelector && types.ExprString(selector.X) == owner {
			read = append(read, fieldName(selector.Sel.Name))
		}
	}

	if !slices.Equal(read, []string{fieldName(name)}) {
		t.Errorf("%s reads the fields %q of %s", name, read, owner)
	}
}

// fieldName returns the name of a field without the case of its letters: an
// accessor has the name of its field with an upper case letter.
func fieldName(name string) string {
	if name == typeField {
		return typeKeyword
	}

	return strings.ToLower(name)
}
