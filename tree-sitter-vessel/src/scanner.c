#include "tree_sitter/parser.h"

enum TokenType { NEWLINE };

void *tree_sitter_vessel_external_scanner_create(void) { return NULL; }
void tree_sitter_vessel_external_scanner_destroy(void *payload) {}
unsigned tree_sitter_vessel_external_scanner_serialize(void *payload, char *buffer) { return 0; }
void tree_sitter_vessel_external_scanner_deserialize(void *payload, const char *buffer, unsigned length) {}

bool tree_sitter_vessel_external_scanner_scan(void *payload, TSLexer *lexer, const bool *valid_symbols) {
  if (!valid_symbols[NEWLINE]) return false;

  bool saw_newline = false;
  for (;;) {
    if (lexer->eof(lexer)) { saw_newline = true; break; }
    int32_t c = lexer->lookahead;
    if (c == '\n') {
      saw_newline = true;
      lexer->advance(lexer, true);
    } else if (c == ' ' || c == '\t' || c == '\r') {
      lexer->advance(lexer, true);
    } else {
      break;
    }
  }

  if (lexer->lookahead == '}') saw_newline = true;

  if (!saw_newline) return false;

  lexer->mark_end(lexer);
  lexer->result_symbol = NEWLINE;
  return true;
}
