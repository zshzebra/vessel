package main

import (
	"fmt"
	"os"

	"github.com/zshzebra/vessel/parser"
)

func main() {
	code := []byte(`var a = 1
var b = 1024

on FlightStart() {
	display(a)
	display(b)
	display(12)
}

on FlightStart() {
	display(1)
	display(2)
	display(3)
}`)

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
