package vizzy_test

import (
	"fmt"
	"os"

	"github.com/zshzebra/vessel/vizzy"
)

func ExampleProgram() {
	p := &vizzy.Program{Name: "Vessel", Globals: []*vizzy.Global{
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
	}}
	err := p.XML(os.Stdout)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	// Output:
	// <?xml version="1.0" encoding="UTF-8"?>
	// <Program name="Vessel">
	//   <Variables>
	//     <Variable name="a" number="1"></Variable>
	//     <Variable name="myList">
	//       <Items>
	//         <I v="1"></I>
	//         <I v="2"></I>
	//         <I v="Hello, World!"></I>
	//         <I v="false"></I>
	//         <I v="(1, 2, 3)"></I>
	//       </Items>
	//     </Variable>
	//   </Variables>
	//   <Expressions></Expressions>
	// </Program>
}
