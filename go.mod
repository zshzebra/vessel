module github.com/zshzebra/vessel

go 1.27.4

require (
	github.com/tree-sitter/go-tree-sitter v0.25.0
	github.com/zshzebra/vessel/tree-sitter-vessel v0.0.0
)

replace github.com/zshzebra/vessel/tree-sitter-vessel => ./tree-sitter-vessel

require github.com/mattn/go-pointer v0.0.1 // indirect
