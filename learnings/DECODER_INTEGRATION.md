# Decoder Integration Guide

## Overview

This document explains how the **parser** and **decoder** are integrated in the WASM interpreter project. Understanding this architecture is crucial for working with the codebase.

## Architecture: Pipeline vs Integrated

### Why Pipeline Architecture?

We chose a **pipeline architecture** where parsing and decoding are separate stages:

```
File → Parser → Module (raw bytes) → Decoder → Module (decoded instructions)
```

**Benefits:**
1. **Separation of Concerns** - Parser handles binary format, decoder handles opcodes
2. **Educational** - You can see each stage clearly
3. **Testable** - Each component can be tested independently
4. **Flexible** - Can parse without decoding if needed
5. **No Circular Dependencies** - Parser and decoder don't import each other

### Alternative (Not Used): Integrated

```
File → Parser (calls decoder internally) → Module (fully decoded)
```

**Why we didn't choose this:**
- Tight coupling between parser and decoder
- Harder to understand the stages
- Less flexible for future extensions

---

## Code Flow

### 1. File Reading (main.go)

```go
wasmBytes, err := readWasmFile("samples/add.wasm")
// Returns: []byte with validated WASM magic number and version
```

**What it does:**
- Reads file into memory
- Validates magic number `\0asm`
- Validates version (must be 1)

---

### 2. Parsing Stage (parser package)

```go
module, err := parser.ParseWasm(wasmBytes)
// Returns: *parser.Module with all sections parsed
```

**What it does:**
- Parses WASM binary format
- Extracts all 12 section types
- Populates Module struct with:
  - Types (function signatures)
  - Functions (type indices)
  - Exports (public API)
  - Code (raw bytecode in `Body []byte`)
  - Memory, Globals, Tables, etc.

**Key point:** At this stage, `Code.Body` contains **raw bytes** like `[0x20, 0x00, 0x20, 0x01, 0x6A, 0x0B]`

**Module structure after parsing:**
```go
module.Codes[0] = Code{
    Locals: []LocalEntry{},
    Body: [0x20, 0x00, 0x20, 0x01, 0x6A, 0x0B],  // Raw bytes
    Instructions: nil  // Not populated yet!
}
```

---

### 3. Decoding Stage (decoder package)

```go
err := decoder.DecodeModule(module, verbose)
// Modifies: module.Codes[i].Instructions for each function
```

**What it does:**
- Takes parsed module
- For each function's bytecode (`Code.Body`)
- Decodes raw bytes into structured `Instruction` objects
- Stores result in `Code.Instructions`

**Module structure after decoding:**
```go
module.Codes[0] = Code{
    Locals: []LocalEntry{},
    Body: [0x20, 0x00, 0x20, 0x01, 0x6A, 0x0B],  // Still there (raw)
    Instructions: []Instruction{  // Now populated!
        {Opcode: 0x20, Name: "local.get", Immediate: IndexImmediate{Index: 0}},
        {Opcode: 0x20, Name: "local.get", Immediate: IndexImmediate{Index: 1}},
        {Opcode: 0x6A, Name: "i32.add", Immediate: NoImmediate{}},
        {Opcode: 0x0B, Name: "end", Immediate: NoImmediate{}},
    }
}
```

**Key transformation:**
```
Raw bytes:  [0x20, 0x00, 0x20, 0x01, 0x6A, 0x0B]
    ↓
Decoded:    [local.get 0, local.get 1, i32.add, end]
```

---

## How the Interface Works (Avoiding Circular Dependencies)

### The Problem

If decoder imported parser types directly:
```go
// This would create a circular dependency!
import "cli/core/parser"

func DecodeModule(module *parser.Module) { ... }
```

### The Solution: Interface

**In decoder/module.go:**
```go
type ModuleInterface interface {
    GetCodesCount() int
    GetCodeBody(index int) []byte
    GetCodeLocals(index int) interface{}
    SetCodeInstructions(index int, instructions interface{})
}

func DecodeModule(module ModuleInterface, verbose bool) error {
    // Works with any type that implements the interface
}
```

**In parser/types.go:**
```go
// parser.Module implements the interface
func (m *Module) GetCodesCount() int { return len(m.Codes) }
func (m *Module) GetCodeBody(index int) []byte { return m.Codes[index].Body }
func (m *Module) GetCodeLocals(index int) interface{} { return m.Codes[index].Locals }
func (m *Module) SetCodeInstructions(index int, instructions interface{}) {
    m.Codes[index].Instructions = instructions
}
```

**Why interface{} for instructions?**
- Parser package doesn't know about `decoder.Instruction` type
- Using `interface{}` keeps packages decoupled
- At runtime, it's actually `[]decoder.Instruction`

---

## CLI Commands

### 1. Parse Only
```bash
go run core/main.go parse samples/add.wasm
```

**Pipeline stages:**
```
File → Parser → ✓
```

**Output:**
- Shows parsing progress
- Displays module structure
- Does NOT decode instructions

**Use case:** Check if file is valid WASM

---

### 2. Decode (Verbose)
```bash
go run core/main.go decode -v samples/add.wasm
```

**Pipeline stages:**
```
File → Parser → Decoder → ✓
```

**Output:**
- Shows byte-by-byte parsing
- Shows byte-by-byte instruction decoding
- Educational mode for learning

**Use case:** Understand WASM format deeply

---

### 3. Disassemble
```bash
go run core/main.go disasm samples/sum.wasm
```

**Pipeline stages:**
```
File → Parser → Decoder → Disassembler → ✓
```

**Output:**
- Clean disassembly view
- Shows function names and signatures
- Lists all instructions with immediates

**Use case:** Read WASM code like assembly

**Example output:**
```
--- Function #0: add (i32, i32) -> (i32) ---
Instructions (4):
    0: local.get           0
    1: local.get           1
    2: i32.add
    3: end
```

---

## File Locations

### Parser Package (`core/parser/`)
- `parser.go` - Main parsing logic and orchestration
- `sections.go` - Section-specific parsers (Type, Function, Export, Code, etc.)
- `types.go` - Module struct and all WASM type definitions
- `reader.go` - Binary reading utilities (LEB128, etc.)

**Key functions:**
- `ParseWasm([]byte) (*Module, error)` - Entry point
- `parseSection(module, sectionID, payload)` - Dispatcher

---

### Decoder Package (`core/decoder/`)
- `decoder.go` - Main instruction decoding logic
- `module.go` - Module-level decoder (integrates with parser)
- `instruction.go` - Instruction struct and immediate types
- `opcodes.go` - Complete opcode mapping (180+ opcodes)
- `leb128.go` - LEB128 readers for immediates
- `verbose.go` - Educational output formatting

**Key functions:**
- `DecodeModule(ModuleInterface, verbose) error` - Entry point
- `DecodeInstructions([]byte, verbose) ([]Instruction, error)` - Core decoder

---

### Main Program (`core/main.go`)
- CLI command handling
- Pipeline orchestration
- Disassembly formatting

**Key functions:**
- `cmdParseFn()` - Parse command
- `cmdDecodeFn()` - Decode command
- `cmdDisasmFn()` - Disassemble command
- `printDisassembly()` - Format output

---

## Code Reading Guide

### To understand parsing:
1. Start at `parser/parser.go:ParseWasm()`
2. Follow to `parser/sections.go:parseSection()`
3. Look at specific parsers like `parseCodeSection()`

### To understand decoding:
1. Start at `decoder/module.go:DecodeModule()`
2. Follow to `decoder/decoder.go:DecodeInstructions()`
3. Look at `decoder/opcodes.go` for opcode mapping

### To understand CLI:
1. Start at `main.go:main()`
2. Follow to command handlers like `cmdDisasmFn()`
3. Look at `printDisassembly()` for output formatting

---

## Data Structures

### Code struct (before decoding)
```go
type Code struct {
    Locals       []LocalEntry  // Local variable declarations
    Body         []byte        // Raw bytecode: [0x20, 0x00, ...]
    Instructions interface{}   // nil (not decoded yet)
}
```

### Code struct (after decoding)
```go
type Code struct {
    Locals       []LocalEntry  // Local variable declarations
    Body         []byte        // Raw bytecode (preserved)
    Instructions interface{}   // []decoder.Instruction (populated!)
}
```

### Instruction struct
```go
type Instruction struct {
    Opcode     byte        // Raw byte: 0x20
    Name       string      // Human name: "local.get"
    Immediate  Immediate   // Type-safe value: IndexImmediate{Index: 0}
    ByteOffset int         // Position in bytecode
    ByteSize   int         // Bytes consumed
}
```

---

## Testing the Integration

### Quick test (all files)
```bash
for file in samples/*.wasm; do
    echo "Testing: $file"
    go run core/main.go disasm "$file" | grep "Function #"
done
```

### Deep test (verbose)
```bash
go run core/main.go decode -v samples/add.wasm
```

### Verify instruction count
```bash
go run core/main.go disasm samples/sum.wasm | grep "Instructions"
# Should show: Instructions (23):
```

---

## Common Patterns

### Pattern 1: Parse + Use Raw Bytes
```go
module, _ := parser.ParseWasm(wasmBytes)
rawCode := module.Codes[0].Body  // [0x20, 0x00, ...]
// Use raw bytes for custom processing
```

### Pattern 2: Parse + Decode + Use Instructions
```go
module, _ := parser.ParseWasm(wasmBytes)
decoder.DecodeModule(module, false)
instructions := module.Codes[0].Instructions.([]decoder.Instruction)
// Use decoded instructions for interpretation
```

### Pattern 3: Full Pipeline
```go
// 1. Read
wasmBytes, _ := os.ReadFile("file.wasm")

// 2. Parse
module, _ := parser.ParseWasm(wasmBytes)

// 3. Decode
decoder.DecodeModule(module, false)

// 4. Use
for _, code := range module.Codes {
    instrs := code.Instructions.([]decoder.Instruction)
    for _, instr := range instrs {
        // Execute instruction
    }
}
```

---

## Next Steps: Building the Interpreter

Now that we have decoded instructions, the next step is to **execute** them:

```go
// Current state: We can parse and decode
instructions := module.Codes[0].Instructions.([]decoder.Instruction)

// Next: Build a VM that executes these instructions
vm := NewVM()
result, err := vm.Execute(instructions, args)
```

See `ARCHITECTURE.md` for interpreter design.

---

## Summary

**What we built:**
1. ✅ Parser that extracts raw bytecode
2. ✅ Decoder that converts bytes to instructions
3. ✅ Clean interface to avoid circular dependencies
4. ✅ Pipeline architecture for flexibility
5. ✅ CLI with parse/decode/disasm commands
6. ✅ Educational verbose mode

**What this enables:**
- Understanding WASM format byte-by-byte
- Disassembling WASM files
- Foundation for interpreter (next step!)

**Architecture benefits:**
- Clear separation of concerns
- Testable components
- Educational progressive pipeline
- Foundation for execution stage
