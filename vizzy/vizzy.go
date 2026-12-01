// Vizzy datatypes and serialiser.
package vizzy

// Program is a Vizzy flight program.
type Program struct {
	Name              string
	RequiresMfd       bool
	Globals           []*Global
	Roots             []*Root
	CustomExpressions []*Expression
}

// Global is a program-wide variable.
type Global struct {
	Name  string
	Value Value
}

// Value represents a Vizzy datatype.
type Value interface {
	value()
}

// Scalar is a subset of [Value]. It excludes [List], as lists cannot contain other lists.
type Scalar interface {
	Value
	scalar()
}

// Number is a Vizzy number; is a [Scalar].
type Number float64

// Text is a Vizzy string; is a [Scalar].
type Text string

// Bool is a Vizzy boolean; is a [Scalar].
type Bool bool

// Vector is a Vizzy vector, made of 3 floats; is a [Scalar].
type Vector [3]float64

// List is a Vizzy list of [Scalar]; is a [Value].
type List []Scalar

func (Number) value() {}
func (Text) value()   {}
func (Bool) value()   {}
func (Vector) value() {}
func (List) value()   {}

func (Number) scalar() {}
func (Text) scalar()   {}
func (Bool) scalar()   {}
func (Vector) scalar() {}

type Root struct {
	Head *Instruction
	Body Scope
}

// Scope is a sequence of instructions run in order, such as an event's or loop's body.
type Scope []*Instruction

// BlockMeta is the properties common across all Vizzy block types.
type BlockMeta struct {
	Element    string
	Attributes []Attribute
	Args       []*Expression
	Pos        *Vec2
	Style      string
}

// Instruction is a Vizzy statement block.
type Instruction struct {
	BlockMeta
	Body Scope
}

// Expression Vizzy block type.
type Expression struct {
	BlockMeta
}

// Attributes that apply to only a subset of available Vizzy nodes.
type Attribute struct {
	Name  string
	Value string
}

// Vec2 is a block's position in the editor.
type Vec2 struct {
	X float32
	Y float32
}
