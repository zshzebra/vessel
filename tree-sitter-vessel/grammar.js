/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

const PREC = { add: 1, mul: 2, unary: 3, exp: 4, call: 5 };

export default grammar({
  name: "vessel",

  word: $ => $.identifier,
  extras: $ => [/\s/, $.comment],
  externals: $ => [$._newline],
  supertypes: $ => [$.expression],

  rules: {
    source_file: $ => repeat($._item),

    _item: $ => choice(
      $.global_definition,
      $.constant_definition,
      $.event_handler,
    ),

    _terminator: $ => choice(';', $._newline),

    global_definition: $ => seq(
      'var',
      field('name', $.identifier),
      '=',
      field('value', $.expression),
      $._terminator,
    ),

    constant_definition: $ => seq(
      'const',
      field('name', $.identifier),
      '=',
      field('value', $.expression),
      $._terminator,
    ),

    event_handler: $ => seq(
      'on',
      field('event', $.identifier),
      field('parameters', $.parameter_list),
      field('body', $.block),
    ),

    parameter_list: $ => seq('(', optional(commaSep1($.identifier)), ')'),

    block: $ => seq('{', repeat($._statement), '}'),

    _statement: $ => choice(
      $.local_definition,
      $.assignment_statement,
      $.expression_statement,
    ),

    local_definition: $ => seq(
      'let',
      field('name', $.identifier),
      '=',
      field('value', $.expression),
      $._terminator,
    ),

    assignment_statement: $ => seq(
      field('left', $.identifier),
      '=',
      field('right', $.expression),
      $._terminator,
    ),

    expression_statement: $ => seq($.expression, $._terminator),

    expression: $ => choice(
      $.identifier,
      $.number,
      $.string,
      $.parenthesized_expression,
      $.unary_expression,
      $.binary_expression,
      $.call_expression,
    ),

    parenthesized_expression: $ => seq('(', $.expression, ')'),

    unary_expression: $ => prec(PREC.unary, seq(
      field('operator', choice('-', '!')),
      field('operand', $.expression),
    )),

    binary_expression: $ => choice(
      ...[
        ['+', PREC.add],
        ['-', PREC.add],
        ['*', PREC.mul],
        ['/', PREC.mul],
        ['^', PREC.exp],
        ['%', PREC.mul],
      ].map(([op, p]) =>
        prec.left(p, seq(
          field('left', $.expression),
          field('operator', op),
          field('right', $.expression),
        )),
      ),
    ),

    call_expression: $ => prec.left(PREC.call, seq(
      field('function', $.identifier),
      field('arguments', $.argument_list),
    )),

    argument_list: $ => seq('(', optional(commaSep1($.expression)), ')'),

    identifier: $ => /[a-zA-Z_][a-zA-Z0-9_]*/,
    number: $ => /\d+(\.\d+)?/,
    string: $ => /"([^"\\]|\\.)*"/,
    comment: $ => token(seq('//', /.*/)),
  },
});

function commaSep1(rule) {
  return seq(rule, repeat(seq(',', rule)), optional(','));
}
