package tree_sitter_vessel_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_vessel "github.com/zshzebra/vessel/tree-sitter-vessel/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_vessel.Language())
	if language == nil {
		t.Errorf("Error loading Vessel grammar")
	}
}
