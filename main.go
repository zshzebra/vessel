package main

import (
	"fmt"
	"os"

	"github.com/zshzebra/vessel/vizzy"
)

func main() {
	p := &vizzy.Program{
		Name: "Vessel",
		Globals: []*vizzy.Global{
			{
				Name:  "a",
				Value: vizzy.Number(1),
			},
			{
				Name: "myList",
				Value: vizzy.List{
					vizzy.Number(1),
					vizzy.Number(2),
					vizzy.Text("Hello, World!"),
					vizzy.Bool(false),
					vizzy.Vector{1, 2, 3},
				},
			},
		},
		Roots: []*vizzy.Root{
			{
				Head: &vizzy.Instruction{
					Element: "Event",
					Attributes: []vizzy.Attribute{
						{
							Name:  "event",
							Value: "FlightStart",
						},
					},
					Style: "flight-start",
					Pos: &vizzy.Vec2{
						X: -10,
						Y: -20,
					},
				},
				Body: vizzy.Scope{
					{
						Element: "LogMessage",
						Style:   "log",
						Args: []*vizzy.Expression{
							{
								Element:    "Constant",
								Attributes: []vizzy.Attribute{{Name: "number", Value: "1"}},
							},
						},
					},
				},
			},
		},
	}
	err := p.XML(os.Stdout)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
