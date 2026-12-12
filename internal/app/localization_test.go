package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestMyGoLanguageTag(t *testing.T) {
	for language, want := range map[string]string{"zh": "zh-Hans", "en": "en"} {
		if got := mygoLanguageTag(language); got != want {
			t.Errorf("mygoLanguageTag(%q) = %q, want %q", language, got, want)
		}
	}
}

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func TestLocalizationCoverage(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read app directory: %v", err)
	}
	fset := token.NewFileSet()
	enApp := &workbench{language: "en"}
	rawUIMethods := map[string]bool{
		"Text":        true,
		"Textf":       true,
		"Button":      true,
		"Checkbox":    true,
		"Switch":      true,
		"Label":       true,
		"Tooltip":     true,
		"Placeholder": true,
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "localization.go" {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil || !containsCJK(value) {
				return true
			}
			pos := fset.Position(call.Pos())
			switch {
			case sel.Sel.Name == "localized":
				if enApp.localized(value) == value {
					t.Errorf("%s:%d: localized(%q) has no English translation", name, pos.Line, value)
				}
			case rawUIMethods[sel.Sel.Name]:
				if ident, isUI := sel.X.(*ast.Ident); isUI && ident.Name == "ui" ||
					sel.Sel.Name == "Label" || sel.Sel.Name == "Tooltip" || sel.Sel.Name == "Placeholder" {
					t.Errorf("%s:%d: raw CJK string in %s(%q); wrap with app.localized", name, pos.Line, sel.Sel.Name, value)
				}
			}
			return true
		})
	}
}
