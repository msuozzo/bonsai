/* lib_min.c: minimal amalgamation for the read-only bonsai build.
 *
 * tree-sitter ships lib.c which #includes every translation unit including
 * query.c (depends on <wctype.h>) and wasm_store.c (depends on wasmtime
 * headers). We don't expose queries or runtime-WASM language loading, so
 * those are omitted. Everything else parser.c / language.c links against
 * is included here.
 */
#include "./alloc.c"
#include "./language.c"
#include "./lexer.c"
#include "./node.c"
#include "./parser.c"
#include "./point.c"
#include "./stack.c"
#include "./subtree.c"
#include "./tree.c"
#include "./tree_cursor.c"
#include "./get_changed_ranges.c"

/* Flat preorder record emitted by bonsai_parse_and_dump.
 * flags_kids packs the 29-bit child count in bits 3..31 and 3 node flags in
 * bits 0..2 (named, is_missing, has_error). */
typedef struct {
	uint16_t kind_id;
	uint16_t field_id;
	uint32_t flags_kids;
	uint32_t start_byte;
	uint32_t end_byte;
	uint32_t start_row;
	uint32_t start_col;
	uint32_t end_row;
	uint32_t end_col;
	int32_t  parent_idx;
} BonsaiRec;

_Static_assert(sizeof(BonsaiRec) == 36, "BonsaiRec size mismatch");

static BonsaiRec *g_dump_buf;
static uint32_t   g_dump_cap;

/* bonsai_parse_and_dump parses src, walks the resulting tree once in preorder
 * via the public TSTreeCursor API, frees the tree, and returns a pointer to
 * the module-owned BonsaiRec array with its length in *out_count. */
BonsaiRec *bonsai_parse_and_dump(TSParser *parser, const char *src, uint32_t len, uint32_t *out_count) {
	TSTree *tree = ts_parser_parse_string(parser, NULL, src, len);
	if (!tree) {
		*out_count = 0;
		return NULL;
	}
	TSNode root = ts_tree_root_node(tree);
	uint32_t total = ts_node_descendant_count(root);
	if (total > g_dump_cap) {
		g_dump_buf = ts_realloc(g_dump_buf, (size_t)total * sizeof(BonsaiRec));
		g_dump_cap = total;
	}
	TSTreeCursor cur = ts_tree_cursor_new(root);
	uint32_t count = 0;
	int32_t parent_idx = -1;
	for (;;) {
		TSNode n = ts_tree_cursor_current_node(&cur);
		TSPoint sp = ts_node_start_point(n);
		TSPoint ep = ts_node_end_point(n);
		uint32_t flags = (uint32_t)ts_node_is_named(n)
			| ((uint32_t)ts_node_is_missing(n) << 1)
			| ((uint32_t)ts_node_has_error(n) << 2);
		if (count >= total) __builtin_trap();
		g_dump_buf[count] = (BonsaiRec){
			.kind_id    = ts_node_symbol(n),
			.field_id   = ts_tree_cursor_current_field_id(&cur),
			.flags_kids = flags,
			.start_byte = ts_node_start_byte(n),
			.end_byte   = ts_node_end_byte(n),
			.start_row  = sp.row,
			.start_col  = sp.column,
			.end_row    = ep.row,
			.end_col    = ep.column,
			.parent_idx = parent_idx,
		};
		if (parent_idx >= 0) {
			g_dump_buf[parent_idx].flags_kids += 1u << 3;
		}
		int32_t cur_idx = (int32_t)count++;
		if (ts_tree_cursor_goto_first_child(&cur)) {
			parent_idx = cur_idx;
			continue;
		}
		while (!ts_tree_cursor_goto_next_sibling(&cur)) {
			if (!ts_tree_cursor_goto_parent(&cur)) {
				ts_tree_cursor_delete(&cur);
				ts_tree_delete(tree);
				*out_count = count;
				return g_dump_buf;
			}
			parent_idx = g_dump_buf[parent_idx].parent_idx;
		}
	}
}
