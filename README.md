# bonsai

Pure-Go tree-sitter parsers. Each grammar is compiled to WebAssembly with
a pinned toolchain and translated to Go by
[wasm2go](https://github.com/ncruces/wasm2go), then published as its own
Go module: no cgo, no shared libraries, nothing fetched at runtime.

## Use

```sh
go get github.com/msuozzo/bonsai/bonsai-python
```

```go
import py "github.com/msuozzo/bonsai/bonsai-python"

src, _ := os.ReadFile("example.py")

p := py.NewParser()
root, err := p.Parse(src)
if err != nil {
	return err
}
for fn := range root.Find(py.KindFunctionDefinition) {
	name := fn.ChildByField(py.FieldName)
	fmt.Printf("def %s @ line %d\n", name.Text(src), fn.StartPoint.Row+1)
}
```

Each module generates `Kind*` and `Field*` constants from its grammar,
one per named node type and one per field name. They are plain strings,
so raw literals like `root.Find("function_definition")` work the same.

Import only the languages you need: every cost (download, compile,
binary size) scales with the modules you actually import. A `Parser` is
not goroutine-safe. Pool one per goroutine and reuse it across files.
Instantiation is the expensive part.

## Languages

| module              | grammar                                                                                               | pinned  | module zip | binary cost¹ |
| ------------------- | ----------------------------------------------------------------------------------------------------- | ------- | ---------: | -----------: |
| `bonsai-bash`       | [tree-sitter-bash](https://github.com/tree-sitter/tree-sitter-bash)                                   | v0.25.1 |     430 KB |      +2.7 MB |
| `bonsai-c`          | [tree-sitter-c](https://github.com/tree-sitter/tree-sitter-c)                                         | v0.24.2 |     230 KB |      +1.5 MB |
| `bonsai-dockerfile` | [tree-sitter-dockerfile](https://github.com/camdencheek/tree-sitter-dockerfile)                       | v0.2.0  |     140 KB |      +0.7 MB |
| `bonsai-go`         | [tree-sitter-go](https://github.com/tree-sitter/tree-sitter-go)                                       | v0.25.0 |     170 KB |      +0.8 MB |
| `bonsai-gotemplate` | [tree-sitter-go-template](https://github.com/ngalaiko/tree-sitter-go-template)                        | master  |     170 KB |      +0.8 MB |
| `bonsai-groovy`     | [tree-sitter-groovy](https://github.com/murtaza64/tree-sitter-groovy)                                 | initial |     260 KB |      +1.8 MB |
| `bonsai-java`       | [tree-sitter-java](https://github.com/tree-sitter/tree-sitter-java)                                   | v0.23.5 |     180 KB |      +1.0 MB |
| `bonsai-javascript` | [tree-sitter-javascript](https://github.com/tree-sitter/tree-sitter-javascript)                       | v0.25.0 |     190 KB |      +1.1 MB |
| `bonsai-kotlin`     | [tree-sitter-kotlin](https://github.com/tree-sitter-grammars/tree-sitter-kotlin)                      | v1.1.0  |     530 KB |      +4.7 MB |
| `bonsai-markdown`   | [tree-sitter-markdown](https://github.com/tree-sitter-grammars/tree-sitter-markdown) (block + inline) | v0.5.4  |     480 KB |      +3.0 MB |
| `bonsai-python`     | [tree-sitter-python](https://github.com/tree-sitter/tree-sitter-python)                               | v0.25.0 |     200 KB |      +1.1 MB |
| `bonsai-ruby`       | [tree-sitter-ruby](https://github.com/tree-sitter/tree-sitter-ruby)                                   | v0.23.1 |     340 KB |      +3.0 MB |
| `bonsai-rust`       | [tree-sitter-rust](https://github.com/tree-sitter/tree-sitter-rust)                                   | v0.24.2 |     260 KB |      +1.8 MB |
| `bonsai-terraform`  | [tree-sitter-hcl](https://github.com/tree-sitter-grammars/tree-sitter-hcl) (terraform dialect)        | v1.2.0  |     160 KB |      +0.7 MB |
| `bonsai-tsx`        | [tree-sitter-typescript](https://github.com/tree-sitter/tree-sitter-typescript) (tsx dialect)         | v0.23.2 |     290 KB |      +2.2 MB |
| `bonsai-typescript` | [tree-sitter-typescript](https://github.com/tree-sitter/tree-sitter-typescript) (typescript dialect)  | v0.23.2 |     280 KB |      +2.1 MB |
| `bonsai-yaml`       | [tree-sitter-yaml](https://github.com/tree-sitter-grammars/tree-sitter-yaml)                          | v0.7.2  |     170 KB |      +0.9 MB |

¹ stripped-binary delta (`-trimpath -ldflags='-s -w'`, darwin/arm64, Go
1.27) over a 1.6 mb baseline that imports no grammar module. module zip
is the size of the zip the Go module proxy serves. the `bonsai-markdown`
row covers the combined block + inline parsers (both module zips, and
`NewFullParser` for the binary), each individual grammar accounting for
roughly half.

## Performance

Against tree-sitter's C library through the official cgo binding
([go-tree-sitter](https://github.com/tree-sitter/go-tree-sitter)), bonsai is
faster on workloads that walk most of the parsed tree, like AST export or
syntax highlighting, because reading Go struct fields avoids per-node cgo
calls. Lighter work like pure syntax checking still favors cgo, since bonsai
always materializes the tree up front, though for typical input files the
difference is a fraction of a millisecond. Example workloads live in
[`bench/`](bench).

## Versioning

All modules, the runtime root and every language alike, release in
lockstep: one `vX.Y.Z` tag per module per release, with every
cross-module `require` pinned to exactly that version. The version
number carries no grammar information. Each language module records its
upstream pin in `build.env` and as generated constants
(`GrammarVersion`, `TreeSitterVersion`).

Release policy and mechanics: [RELEASING.md](RELEASING.md).

## Regenerating

Each language module's `*_gen.*` files are produced hermetically in
Docker from the pins in `bonsai-<lang>/build.env`:

```sh
go generate ./bonsai-python      # or: build/regen.sh python | all
```

CI rebuilds every language in a parallel job matrix on each PR and fails
if any generated byte differs from what's checked in.

## Licensing

The wasm→Go translation is mechanical: upstream authors retain copyright
over the code compiled into each module. Each generated module is a
derivative of the tree-sitter runtime and of its grammar (both MIT), so
their license texts ship inside the module (`LICENSE.tree-sitter`,
`LICENSE.grammar`) and are additionally embedded into consuming binaries
via `licenses_gen.go` (`LicenseTreeSitter`/`LicenseGrammar`), keeping the
required notices attached to compiled redistributions.
