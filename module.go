package bonsai

// Module is the subset of every tree-sitter wasm module that the bonsai
// runtime invokes during parsing. Each grammar's generated *Module
// structurally implements it. There is no interface declaration on the
// generated side. Adding a method here requires every grammar's wasm to
// export the matching tree-sitter symbol.
//
// The grammar-specific language pointer (e.g. Xtree_sitter_python) is
// NOT part of this interface. Each grammar's NewParser fetches it from
// its own *Module and passes it to NewFromModule as a plain int32.
type Module interface {
	X_initialize()

	Xmalloc(int32) int32
	Xfree(int32)

	Xts_parser_new() int32
	Xts_parser_set_language(parser, language int32) int32
	Xbonsai_parse_and_dump(parser, src, length, outCount int32) int32

	Xts_language_symbol_count(lang int32) int32
	Xts_language_symbol_name(lang, sym int32) int32
	Xts_language_field_count(lang int32) int32
	Xts_language_field_name_for_id(lang, field int32) int32
}
