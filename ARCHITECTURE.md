# Architecture

## Overview

WebAssembly interpreter: binary parser → decoder → stack-based VM → output (run/disasm/viz).

## System Flow

```
.wasm file → Loader → Module → Decoder → Interpreter → Result
                                              ↓
                                    Stack + Memory + Frames
```

## Components

### 1. Loader/Parser
Reads WASM binary format:
- Header: `\0asm` + version
- Sections: Type (signatures), Function (indices), Export (names), Code (bytecode), Memory

```go
type Module struct {
    types     []FuncType          // (params) → (results)
    functions []uint32            // type indices
    exports   map[string]Export
    codes     []Code              // bytecode
    memory    *MemoryType
}
```

### 2. Decoder
Converts bytecode to instructions:
```
0x20 0x00 0x20 0x01 0x6A → local.get(0), local.get(1), i32.add
```

Core instructions: `i32.const`, `local.get/set`, `i32.add/sub/mul`, `block/loop/if`, `br/br_if`, `call`, `i32.load/store`

### 3. Interpreter (Stack Machine)
```
┌──────────────────┐
│ Operand Stack    │  [val₁, val₂, ...]
│ Call Stack       │  [frame₁, ...]
│ Linear Memory    │  [byte₀, ...]
│ PC               │  instruction index
└──────────────────┘

Frame: locals[], pc, label_stack
```

Execution:
```
while !finished:
    inst = fetch(pc++)
    execute(inst)
```

Example:
```
add(10, 32):
  local.get 0  → stack=[10]
  local.get 1  → stack=[10,32]
  i32.add      → stack=[42]
  end          → return 42
```

## Key Design Decisions

1. **Subset approach**: i32-only (arithmetic, locals, calls, control flow, memory)
2. **Safety**: Bounds-checked memory, type-validated stack, validated jumps
3. **Control flow**: Label stack for blocks/loops, `br N` = jump to Nth label (0=innermost)
4. **Memory**: `Vec<u8>` with explicit bounds checking

## Common Pitfalls

**LEB128**: Stop when `(byte & 0x80) == 0`
```go
result = 0; shift = 0
for b := read(); ; b = read() {
    result |= (b & 0x7F) << shift
    if b & 0x80 == 0 { break }
    shift += 7
}
```

**Block vs Loop**: `br` in block → jump to end; `br` in loop → jump to start

**Label indexing**: `br 0` = innermost, `br 1` = second-from-top

## Testing

```bash
# Node.js
node test-runner.js

# Wasmtime
~/.wasmtime/bin/wasmtime --invoke sum samples/sum.wasm 10
```
