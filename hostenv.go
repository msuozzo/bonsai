package bonsai

// MemoryAPI is the interface the wasm-module side calls when it needs
// linear memory. Declared as a type alias (note the `=`) so that, when
// HostEnv.Xmemory returns MemoryAPI, the return type unifies with each
// grammar's generated `Memory` alias and HostEnv structurally satisfies
// every grammar's Xenv interface.
type MemoryAPI = interface {
	Slice() *[]byte
	Grow(delta, max int64) int64
}

// HostEnv satisfies the Xenv interface that every tree-sitter wasm
// module imports, providing host-backed linear memory.
type HostEnv struct {
	Mem *Memory
}

// Xmemory returns the host-backed linear memory to the wasm module.
func (h *HostEnv) Xmemory() MemoryAPI { return h.Mem }
