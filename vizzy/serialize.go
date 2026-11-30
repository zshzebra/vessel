package vizzy

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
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

// program
func (e *xmlEmitter) program(p *Program) {
	prog := e.open("Program", attr("name", p.Name))

	vars := e.open("Variables")
	for _, g := range p.Globals {
		e.global(g)
	}
	e.close(vars)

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
			_, text, err := scalarText(s)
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
	name, text, err := scalarText(s)
	if err != nil {
		e.fail(fmt.Errorf("global %q: %w", g.Name, err))
		return
	}
	v := e.open("Variable", attr("name", g.Name), attr(name, text))
	e.close(v)
}

func scalarText(s Scalar) (string, string, error) {
	switch s := s.(type) {
	case Number:
		t, err := formatNumber(float64(s))
		return "number", t, err
	case Text:
		return "text", string(s), nil
	case Bool:
		return "bool", strconv.FormatBool(bool(s)), nil
	case Vector:
		var parts [3]string
		for i, f := range s {
			t, err := formatNumber(f)
			if err != nil {
				return "", "", err
			}
			parts[i] = t
		}
		return "vector", "(" + strings.Join(parts[:], ",") + ")", nil
	}
	return "", "", fmt.Errorf("unsupported value %T", s)
}

func formatNumber(f float64) (string, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", fmt.Errorf("number %v cannot be written", f)
	}
	return strconv.FormatFloat(f, 'f', -1, 64), nil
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
