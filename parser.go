package bonsai

import (
	"encoding/binary"
	"errors"
)

const (
	recSize = 36

	flagNamed     = 1 << 0
	flagIsMissing = 1 << 1
	flagHasError  = 1 << 2

	symError = 0xffff
)

// ErrParseFailed is returned by Parse when tree-sitter rejects the input
// outright (returns a NULL tree pointer). The grammar is permissive enough
// that this is rare. Most malformed source yields a tree containing error
// nodes rather than a failed parse.
var ErrParseFailed = errors.New("bonsai: parse failed")

// Parser owns one wasm module instance plus a TSParser*. NOT safe for
// concurrent use. Pool a Parser per goroutine. Reuse a Parser across
// files. Module instantiation is the expensive part, and once warm a
// Parser holds onto its linear-memory high-water mark.
//
// Grammar-specific construction lives in each grammar's package
// (e.g. bonsai-python.NewParser).
type Parser struct {
	mod      Module
	mem      *Memory
	ts       int32 // TSParser*
	countPtr int32 // reusable 4-byte out-param in linear memory
	inject   injectFn
	kinds    []string
	fields   []string
}

// NewFromModule wires up a parser around an already-instantiated wasm
// module and the language pointer the grammar exposes. Called by each
// grammar package after constructing its module.
func NewFromModule(mod Module, mem *Memory, langPtr int32) *Parser {
	p := &Parser{mod: mod, mem: mem}
	// Reactor modules require an explicit _initialize call after
	// instantiation. It runs global ctors and the dlmalloc bootstrap.
	p.mod.X_initialize()
	p.ts = p.mod.Xts_parser_new()
	if p.mod.Xts_parser_set_language(p.ts, langPtr) == 0 {
		panic("bonsai: language/ABI mismatch with compiled core")
	}
	p.countPtr = p.alloc(4)
	p.kinds = make([]string, p.mod.Xts_language_symbol_count(langPtr))
	for i := range p.kinds {
		p.kinds[i] = p.readCStr(p.mod.Xts_language_symbol_name(langPtr, int32(i)))
	}
	p.fields = make([]string, p.mod.Xts_language_field_count(langPtr)+1)
	for i := 1; i < len(p.fields); i++ {
		p.fields[i] = p.readCStr(p.mod.Xts_language_field_name_for_id(langPtr, int32(i)))
	}
	return p
}

// Parse builds an owned Node snapshot from src. After Parse returns, no
// wasm-side data backs the snapshot. The tree has been freed.
//
// If p was configured with sub-parsers via With, Parse applies them
// automatically, returning the unified tree.
//
// Parse is not concurrent-safe with itself on the same Parser.
func (p *Parser) Parse(src []byte) (*Node, error) {
	if p.inject != nil {
		return p.parseWithInject(src, p.inject)
	}
	return p.parsePlain(src)
}

// parsePlain runs one primary parse with no injection. ParseWithInject
// calls this to produce the host tree before walking it.
func (p *Parser) parsePlain(src []byte) (*Node, error) {
	srcPtr := p.alloc(int32(len(src)))
	p.writeBytes(srcPtr, src)

	bufPtr := p.mod.Xbonsai_parse_and_dump(p.ts, srcPtr, int32(len(src)), p.countPtr)
	p.free(srcPtr)
	if bufPtr == 0 {
		return nil, ErrParseFailed
	}

	n := int(p.read32(p.countPtr))
	if n == 0 {
		return nil, ErrParseFailed
	}

	start := int(uint32(bufPtr))
	raw := p.buf()[start : start+n*recSize]
	nodes := make([]Node, n)
	var kids []*Node
	if n > 1 {
		kids = make([]*Node, n-1)
	}
	var kidOff uint32

	for i := range n {
		rec := raw[:recSize]
		raw = raw[recSize:]
		sym := binary.LittleEndian.Uint16(rec[0:2])
		fieldID := binary.LittleEndian.Uint16(rec[2:4])
		flagsKids := binary.LittleEndian.Uint32(rec[4:8])
		var kind string
		if sym == symError {
			kind = "ERROR"
		} else if int(sym) < len(p.kinds) {
			kind = p.kinds[sym]
		}
		var field string
		if int(fieldID) < len(p.fields) {
			field = p.fields[fieldID]
		}
		var ch []*Node
		if c := flagsKids >> 3; c > 0 {
			ch = kids[kidOff : kidOff : kidOff+c]
			kidOff += c
		}
		var parent *Node
		if parentIdx := int32(binary.LittleEndian.Uint32(rec[32:36])); parentIdx >= 0 {
			parent = &nodes[parentIdx]
		}
		nodes[i] = Node{
			Kind:      kind,
			Field:     field,
			Parent:    parent,
			Children:  ch,
			StartByte: binary.LittleEndian.Uint32(rec[8:12]),
			EndByte:   binary.LittleEndian.Uint32(rec[12:16]),
			StartPoint: Point{
				Row: binary.LittleEndian.Uint32(rec[16:20]),
				Col: binary.LittleEndian.Uint32(rec[20:24]),
			},
			EndPoint: Point{
				Row: binary.LittleEndian.Uint32(rec[24:28]),
				Col: binary.LittleEndian.Uint32(rec[28:32]),
			},
			Named:     flagsKids&flagNamed != 0,
			IsError:   sym == symError,
			IsMissing: flagsKids&flagIsMissing != 0,
			hasError:  flagsKids&flagHasError != 0,
		}
		if parent != nil {
			parent.Children = append(parent.Children, &nodes[i])
		}
	}

	return &nodes[0], nil
}
