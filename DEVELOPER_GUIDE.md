# Developer Guide

## Quick Start

```bash
node test-runner.js  # Test samples work
~/.wasmtime/bin/wasmtime --invoke add samples/add.wasm 10 32  # → 42
```

## Roadmap (8 days)

```
Day 0: ✅ Setup (tools, samples, docs)

Days 1-2: Parser & Disassembler
  □ Binary reader (LEB128)
  □ Parse sections (Type, Function, Export, Code, Memory)
  □ Disassembler

Days 3-5: Interpreter
  □ Stack machine + arithmetic
  □ Control flow (block/loop/if/br)
  □ Function calls
  □ Linear memory

Day 6: CLI & Tests
  □ Commands (run, disasm)
  □ Unit + integration tests

Days 7-8: Visualizer (optional)
  □ Execution tracing
  □ Terminal UI
```

## Implementation

### Parser (Days 1-2)

```go
// core/loader/reader.go
func (r *Reader) ReadU32() (uint32, error) {
    result, shift := uint32(0), uint(0)
    for {
        b, _ := r.ReadByte()
        result |= uint32(b&0x7F) << shift
        if b&0x80 == 0 { break }
        shift += 7
    }
    return result, nil
}

// core/loader/module.go
type Module struct {
    Types     []FuncType
    Functions []uint32
    Exports   []Export
    Codes     []Code
}
```

### Interpreter (Days 3-5)

```go
// core/runtime/stack.go
type Stack struct { values []Value }
func (s *Stack) PushI32(v int32) { s.values = append(s.values, Value{I32: v}) }
func (s *Stack) PopI32() int32   { v := s.values[len(s.values)-1]; s.values = s.values[:len(s.values)-1]; return v.I32 }

// core/runtime/vm.go
type VM struct {
    stack  *Stack
    frames []*Frame
    memory *Memory
}

func (vm *VM) Execute(inst Instruction) {
    switch inst {
    case I32Add:
        b, a := vm.stack.PopI32(), vm.stack.PopI32()
        vm.stack.PushI32(a + b)
    case LocalGet:
        vm.stack.Push(vm.currentFrame.locals[idx])
    }
}
```

## Key Gotchas

1. **LEB128**: Continuation bit is `0x80`
2. **Labels**: `br 0` = innermost block (relative indexing)
3. **Block vs Loop**: `br` jumps to end vs start
4. **Memory**: Little-endian, bounds check everything

## Testing

```bash
# Unit tests
go test ./...

# Integration
./yourwasm run samples/add.wasm 10 32  # → 42
./yourwasm run samples/sum.wasm 10     # → 55
```

## Debugging

```bash
xxd samples/add.wasm              # Hex dump
wasm2wat samples/add.wasm         # Disassemble
dlv debug ./core -- run samples/add.wasm 10 32
```

## Resume Blurb

Built a WebAssembly interpreter in Go—binary parsing, stack-based VM, disassembler, and runtime visualizer.
