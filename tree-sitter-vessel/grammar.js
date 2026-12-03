/**
 * @file Programming language for Vizzy
 * @author zshzebra <ryder@retzlaff.family>
 * @license MIT
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

export default grammar({
  name: "vessel",

  rules: {
    // TODO: add the actual grammar rules
    source_file: $ => "hello"
  }
});
