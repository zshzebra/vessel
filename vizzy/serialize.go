package vizzy

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
)

func attr(name, value string) xml.Attr {
	return xml.Attr{
		Name:  xml.Name{Local: name},
		Value: value,
	}
}

type xmlEmitter struct {
	enc *xml.Encoder
	id  int
	err error
}

func (e *xmlEmitter) open(name string, attrs ...xml.Attr) xml.StartElement {
	s := xml.StartElement{Name: xml.Name{Local: name}, Attr: attrs}
	if e.err == nil {
		e.err = e.enc.EncodeToken(s)
	}
	return s
}

func (e *xmlEmitter) close(s xml.StartElement) {
	if e.err == nil {
		e.err = e.enc.EncodeToken(s.End())
	}
}

func (e *xmlEmitter) fail(err error) {
	if e.err == nil {
		e.err = err
	}
}

func (e *xmlEmitter) program(p *Program) {
	prog := e.open("Program", attr("name", p.Name))

	vars := e.open("Variables")
	for _, g := range p.Globals {
		e.global(g)
	}
	e.close(vars)

	for _, p := range p.Roots {
		e.root(p)
	}

	expressions := e.open("Expressions")
	e.close(expressions)

	e.close(prog)
}

func (e *xmlEmitter) global(g *Global) {
	// Handle lists
	if list, ok := g.Value.(List); ok {
		v := e.open("Variable", attr("name", g.Name))
		items := e.open("Items")
		for _, s := range list {
			_, text, err := ScalarText(s)
			if err != nil {
				e.fail(fmt.Errorf("global %q: %w", g.Name, err))
				return
			}
			i := e.open("I", attr("v", text))
			e.close(i)
		}
		e.close(items)
		e.close(v)
		return
	}

	// Default value for a variable is Number(0), corresponding to a `nil` Value
	var s Scalar = Number(0)
	if g.Value != nil {
		s = g.Value.(Scalar)
	}
	name, text, err := ScalarText(s)
	if err != nil {
		e.fail(fmt.Errorf("global %q: %w", g.Name, err))
		return
	}
	v := e.open("Variable", attr("name", g.Name), attr(name, text))
	e.close(v)
}

func (e *xmlEmitter) root(r *Root) {
	instr := e.open("Instructions")
	// TODO: Do some validation
	e.block(&r.Head.BlockMeta, nil, false)
	for _, i := range r.Body {
		e.block(&i.BlockMeta, &i.Body, false)
	}
	e.close(instr)
}

func (e *xmlEmitter) scope(s *Scope) {
	instr := e.open("Instructions")
	for _, i := range *s {
		e.block(&i.BlockMeta, &i.Body, false)
	}
	e.close(instr)
}

func commonXMLBlockArgs(b *BlockMeta, id int) ([]xml.Attr, error) {
	attrs := make([]xml.Attr, 0, len(b.Attributes)+3)
	for _, a := range b.Attributes {
		attrs = append(attrs, attr(a.Name, a.Value))
	}
	// HACK: A negative ID can be used for blocks that should not have an `id` attribute emitted
	if id >= 0 {
		attrs = append(attrs, attr("id", strconv.Itoa(id)))
	}
	if b.Style != "" {
		attrs = append(attrs, attr("style", b.Style))
	}
	if b.Pos != nil {
		x, y := float64(b.Pos.X), float64(b.Pos.Y)
		if !isFinite(x, y) {
			return nil, fmt.Errorf("block %q (id %d): pos %v,%v is not finite", b.Element, id, b.Pos.X, b.Pos.Y)
		}
		attrs = append(attrs, attr("pos", formatNumber(x, 32)+","+formatNumber(y, 32)))
	}
	return attrs, nil
}

// block handles instructions and expressions.
// s is the instruction's body (used for if statements, etc), and may be nil.
func (e *xmlEmitter) block(m *BlockMeta, s *Scope, isExpression bool) {
	id := -1
	if !isExpression {
		id = e.id
		e.id++
	}
	attrs, err := commonXMLBlockArgs(m, id)
	if err != nil {
		e.fail(err)
		return
	}
	block := e.open(m.Element, attrs...)
	for _, expression := range m.Args {
		e.block(&expression.BlockMeta, nil, true)
	}
	if s != nil && len(*s) != 0 {
		e.scope(s)
	}
	e.close(block)
}

func ScalarText(s Scalar) (string, string, error) {
	switch s := s.(type) {
	case Number:
		if !isFinite(float64(s)) {
			return "", "", fmt.Errorf("number %v is not finite", float64(s))
		}
		t := formatNumber(float64(s), 64)
		return "number", t, nil
	case Text:
		return "text", string(s), nil
	case Bool:
		return "bool", strconv.FormatBool(bool(s)), nil
	case Vector:
		if !isFinite(s[0], s[1], s[2]) {
			return "", "", fmt.Errorf("vector %v is not finite", s)
		}
		return "vector", "(" + formatNumber(s[0], 64) + ", " + formatNumber(s[1], 64) + ", " + formatNumber(s[2], 64) + ")", nil
	}
	return "", "", fmt.Errorf("unsupported value %T", s)
}

func isFinite(fs ...float64) bool {
	for _, f := range fs {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return false
		}
	}
	return true
}

func formatNumber(f float64, bits int) string {
	return strconv.FormatFloat(f, 'f', -1, bits)
}

// XML writes the program as an XML Vizzy document to an [io.Writer].
func (p *Program) XML(out io.Writer) error {
	if _, err := io.WriteString(out, xml.Header); err != nil {
		return err
	}

	e := &xmlEmitter{enc: xml.NewEncoder(out)}
	e.enc.Indent("", "  ")
	e.program(p)

	if e.err != nil {
		return e.err
	}

	return e.enc.Close()
}
