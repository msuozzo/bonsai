# Decision log

A few notes on choices we've made and why.

## No `-msimd128`

No measurable win on bonsai v0.4.0 (bonsai-go, tree-sitter v0.25.10):
tree-sitter's core is branchy table-driven state machines, so at `-Oz` clang
emits no vector lane ops at all, and even at `-O3` it vectorizes under 1% of
the parse profile. With a prototype wasm2go `simd/archsimd` build, we measured
level-to-slightly-slower (+2-6%) than the scalar version.

## `-O3`, not `-Oz`

`-O3` improves parse speed by about 12% across all fixture sizes by letting
clang inline and specialize hot lexer and parser loops before `wasm-opt`
runs. The cost is first-install compile time: small grammars take about
half a second longer and 80 MB more compiler memory, while the four largest
grammars are unchanged.
