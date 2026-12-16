/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

const PREC = {
  primary: 7,
  unary: 6,
  multiplicative: 5,
  additive: 4,
  comparative: 3,
  and: 2,
  or: 1,
  composite_literal: -1,
};

const multiplicativeOperators = ['*', '/', '%', '<<', '>>', '&', '&^'];
const additiveOperators = ['+', '-', '|', '^'];
const comparativeOperators = ['==', '!=', '<', '<=', '>', '>='];

export default grammar({
  name: "vessel",

  word: ($) => $.identifier,
  extras: ($) => [/\s/, $.comment],
  externals: ($) => [$._newline],
  supertypes: ($) => [$.expression],

  rules: {
    source_file: ($) => repeat($._item),

    _item: ($) => choice($.global_definition, $.constant_definition, $.event_handler),

    _terminator: ($) => choice(";", $._newline),

    global_definition: ($) =>
      seq("var", field("name", $.identifier), "=", field("value", $.expression), $._terminator),

    constant_definition: ($) =>
      seq("const", field("name", $.identifier), "=", field("value", $.expression), $._terminator),

    event_handler: ($) =>
      seq(
        "on",
        field("event", $.identifier),
        field("parameters", $.parameter_list),
        field("body", $.block),
      ),

    parameter_list: ($) => seq("(", optional(commaSep1($.identifier)), ")"),

    block: ($) => seq("{", repeat($._statement), "}"),

    argument_list: ($) => seq("(", optional(commaSep1($.expression)), ")"),

    _statement: ($) =>
      choice($.local_definition, $.assignment_statement, $.expression_statement, $.if_statement),

    local_definition: ($) =>
      seq("let", field("name", $.identifier), "=", field("value", $.expression), $._terminator),

    assignment_statement: ($) =>
      seq(field("left", $.identifier), "=", field("right", $.expression), $._terminator),

    if_statement: ($) =>
      seq(
        "if",
        field("condition", $.expression),
        field("consequence", $.block),
        optional(seq("else", field("alternative", choice($.block, $.if_statement)))),
      ),

    expression_statement: ($) => seq($.expression, $._terminator),

    expression: ($) =>
      choice(
        $.identifier,
        $.number,
        $.string,
        $.parenthesized_expression,
        $.unary_expression,
        $.binary_expression,
        $.call_expression,
      ),

    parenthesized_expression: ($) => seq("(", $.expression, ")"),

    unary_expression: ($) =>
      prec(PREC.unary, seq(field("operator", choice("-", "!")), field("operand", $.expression))),

    binary_expression: ($) => {
      const table = [
        [PREC.multiplicative, choice(...multiplicativeOperators)],
        [PREC.additive, choice(...additiveOperators)],
        [PREC.comparative, choice(...comparativeOperators)],
        [PREC.and, "&&"],
        [PREC.or, "||"],
      ];

      return choice(
        ...table.map(([precedence, operator]) =>
          // @ts-ignore
          prec.left(
            precedence,
            seq(
              field("left", $.expression),
              // @ts-ignore
              field("operator", operator),
              field("right", $.expression),
            ),
          ),
        ),
      );
    },

    call_expression: ($) =>
      prec.left(
        PREC.primary,
        seq(field("function", $.identifier), field("arguments", $.argument_list)),
      ),

    identifier: ($) => /[a-zA-Z_][a-zA-Z0-9_]*/,
    number: ($) => /\d+(\.\d+)?/,
    string: ($) => /"([^"\\]|\\.)*"/,
    comment: ($) => token(seq("//", /.*/)),
  },
});

function commaSep1(rule) {
  return seq(rule, repeat(seq(",", rule)), optional(","));
}
