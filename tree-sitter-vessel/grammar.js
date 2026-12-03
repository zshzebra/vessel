/**
 * @file Programming language for Vizzy
 * @author zshzebra <ryder@retzlaff.family>
 * @license MIT
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

export default grammar({
  name: "vessel",

  word: $ => $.identifier,
  extras: $ => [/\s/],
  supertypes: $ => [$.expression],

  rules: {
    source_file: $ => repeat($._item),

    _item: $ => choice(
      $.global_definition,
      $.constant_definition,
    ),

    global_definition: $ => seq(
      'var',
      field('name', $.identifier),
      '=',
      field('value', $.expression),
      ';'
    ),

    constant_definition: $ => seq(
      'const',
      field('name', $.identifier),
      '=',
      field('value', $.expression),
      ';'
    ),

    expression: $ => choice(
      $.identifier,
      $.number
    ),

    identifier: $ => /[a-zA-Z_]+/,
    
    number: $ => /\d+/,
  }
});
