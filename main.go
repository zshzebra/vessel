package main

import (
	"fmt"
	"os"

	"github.com/zshzebra/vessel/parser"
)

func main() {
	code := []byte("var a = 1;\nvar b = 1024;")

	p := parser.New(code)
	program, err := p.Parse()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if err := program.XML(os.Stdout); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
