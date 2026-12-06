package main

import (
	"fmt"
	"os"

	"github.com/zshzebra/vessel/parser"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: vessel <path to .vsl file>")
		os.Exit(1)
	}

	code, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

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
