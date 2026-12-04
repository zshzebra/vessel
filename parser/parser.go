package parser

import (
	"fmt"
	"strconv"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_vessel "github.com/zshzebra/vessel/tree-sitter-vessel/bindings/go"
	"github.com/zshzebra/vessel/vizzy"
)

type builtin struct {
	Element string
	Style   string
	Arity   int
}

var builtins = map[string]builtin{
	"display": {Element: "DisplayMessage", Style: "display", Arity: 1},
}

var events = map[string]string{
	"FlightStart": "flight-start",
}

type Parser struct {
	source []byte
}

func New(source []byte) *Parser {
	return &Parser{source}
}

func (p *Parser) Parse() (*vizzy.Program, error) {
	parser := tree_sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(tree_sitter.NewLanguage(tree_sitter_vessel.Language()))

	tree := parser.Parse(p.source, nil)
	defer tree.Close()

	root := tree.RootNode()
	if err := p.findSyntaxError(root); err != nil {
		return nil, err
	}

	program := &vizzy.Program{
		Name: "program",
	}

	for i := uint(0); i < root.NamedChildCount(); i++ {
		node := root.NamedChild(i)
		switch node.Kind() {
		case "global_definition":
			g, err := p.global(node)
			if err != nil {
				return nil, err
			}
			program.Globals = append(program.Globals, &g)
		case "event_handler":
			h, err := p.eventHandler(node)
			if err != nil {
				return nil, err
			}
			program.Roots = append(program.Roots, &h)
		default:
			// Do nothing
		}
	}

	return program, nil
}

func (p *Parser) global(n *tree_sitter.Node) (vizzy.Global, error) {
	nameNode, err := p.field(n, "name")
	if err != nil {
		return vizzy.Global{}, err
	}

	valueNode, err := p.field(n, "value")
	if err != nil {
		return vizzy.Global{}, err
	}

	value, err := p.expression(valueNode)
	if err != nil {
		return vizzy.Global{}, err
	}

	return vizzy.Global{Name: p.text(nameNode), Value: value}, nil
}

func (p *Parser) expression(n *tree_sitter.Node) (vizzy.Value, error) {
	switch n.Kind() {
	case "number":
		v, err := strconv.Atoi(p.text(n))
		if err != nil {
			return nil, p.errorf(n, "bad number %q", p.text(n))
		}
		return vizzy.Number(v), err
	default:
		return nil, p.errorf(n, "unsupported expression %q", n.Kind())
	}
}

func (p *Parser) eventHandler(n *tree_sitter.Node) (vizzy.Root, error) {
	eventNode, err := p.field(n, "event")
	if err != nil {
		return vizzy.Root{}, err
	}
	event := p.text(eventNode)
	style, ok := events[event]
	if !ok {
		return vizzy.Root{}, p.errorf(eventNode, "unknown event %q", event)
	}
	bodyNode, err := p.field(n, "body")
	if err != nil {
		return vizzy.Root{}, err
	}
	statements, err := p.block(bodyNode)
	if err != nil {
		return vizzy.Root{}, err
	}
	return vizzy.Root{
		Head: &vizzy.Instruction{
			Element: "Event",
			Attributes: []vizzy.Attribute{
				{Name: "event", Value: event},
			},
			Args:  []*vizzy.Expression{},
			Pos:   &vizzy.Vec2{},
			Style: style,
		},
		Body: statements,
	}, nil
}

func (p *Parser) block(n *tree_sitter.Node) (vizzy.Scope, error) {
	var scope vizzy.Scope
	for i := uint(0); i < n.NamedChildCount(); i++ {
		statement := n.NamedChild(i)
		switch statement.Kind() {
		case "expression_statement":
			instruction, err := p.expressionStatement(statement)
			if err != nil {
				return nil, err
			}
			scope = append(scope, instruction)
		default:
			return nil, p.errorf(statement, "unhandled statement %q", statement.Kind())
		}
	}
	return scope, nil
}

func (p *Parser) expressionStatement(n *tree_sitter.Node) (*vizzy.Instruction, error) {
	expression := n.NamedChild(0)
	if expression == nil || expression.Kind() != "call_expression" {
		return nil, p.errorf(n, "only calls can be used in statements")
	}
	return p.call(expression)
}

func (p *Parser) call(n *tree_sitter.Node) (*vizzy.Instruction, error) {
	functionNode, err := p.field(n, "function")
	if err != nil {
		return nil, err
	}
	argumentList, err := p.field(n, "arguments")
	if err != nil {
		return nil, err
	}

	function := p.text(functionNode)
	spec, ok := builtins[function]
	if !ok {
		return nil, p.errorf(functionNode, "unkown function %q", function)
	}

	var args []*vizzy.Expression
	for i := uint(0); i < argumentList.NamedChildCount(); i++ {
		arg, err := p.argument(argumentList.NamedChild(i))
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}
	if len(args) != spec.Arity {
		return nil, p.errorf(n, "%s expects %d argument(s), got %d", function, spec.Arity, len(args))
	}

	return &vizzy.Instruction{
		Element: spec.Element,
		Style:   spec.Style,
		Args:    args,
	}, nil
}

func (p *Parser) argument(n *tree_sitter.Node) (*vizzy.Expression, error) {
	switch n.Kind() {
	case "identifier":
		return &vizzy.Expression{
			Element: "Variable", Attributes: []vizzy.Attribute{
				// FIXME: Don't assume scalar
				{Name: "list", Value: "false"},
				// FIXME: Don't assume global
				{Name: "local", Value: "false"},
				{Name: "variableName", Value: p.text(n)},
			},
		}, nil
	case "number":
		return &vizzy.Expression{
			Element:    "Constant",
			Attributes: []vizzy.Attribute{{Name: "number", Value: p.text(n)}},
		}, nil
	}

	return nil, nil
}

func (p *Parser) findSyntaxError(n *tree_sitter.Node) error {
	if !n.HasError() {
		return nil
	}
	if n.IsError() || n.IsMissing() {
		pos := n.StartPosition()
		return fmt.Errorf("%d:%d: syntax error near %q", pos.Row+1, pos.Column+1, n.Utf8Text(p.source))
	}
	for i := uint(0); i < n.ChildCount(); i++ {
		if err := p.findSyntaxError(n.Child(i)); err != nil {
			return err
		}
	}
	return nil
}

func (p *Parser) text(n *tree_sitter.Node) string {
	return n.Utf8Text(p.source)
}

func (p *Parser) errorf(n *tree_sitter.Node, format string, args ...any) error {
	pos := n.StartPosition()
	return fmt.Errorf("%d:%d: %s", pos.Row+1, pos.Column+1, fmt.Sprintf(format, args...))
}

func (p *Parser) field(n *tree_sitter.Node, name string) (*tree_sitter.Node, error) {
	c := n.ChildByFieldName(name)
	if c == nil {
		return nil, p.errorf(n, "%s is missing %q", n.Kind(), name)
	}
	return c, nil
}
