# WASM Interpreter - Quick Start Guide

## Quick Commands

### Show Help
```bash
go run core/main.go help
```

### Parse a WASM file
```bash
go run core/main.go parse samples/add.wasm
```
Shows parsing progress and module structure.

### Decode with verbose output (educational)
```bash
go run core/main.go decode -v samples/add.wasm
```
Shows byte-by-byte parsing and instruction decoding.

### Disassemble (readable output)
```bash
go run core/main.go disasm samples/sum.wasm
```
Shows clean disassembly with function names and instructions.

---

## Sample Files

| File | Function | What it does |
|------|----------|--------------|
| `add.wasm` | `add(a, b)` | Returns a + b |
| `sum.wasm` | `sum(n)` | Returns 1+2+3+...+n (uses loop) |
| `fib.wasm` | `fib(n)` | Fibonacci number (recursive) |
| `fact.wasm` | `factorial(n)` | Factorial (recursive) |
| `max.wasm` | `max(a, b)` | Maximum of two numbers (uses if) |
| `forty_two.wasm` | `forty_two()` | Returns constant 42 |
| `comprehensive.wasm` | Multiple | Complex file with memory, tables, globals |

---

## Project Structure

```
interpret-wasm/
├── core/
│   ├── main.go              # CLI entry point
│   ├── parser/              # WASM binary parser
│   │   ├── parser.go        # Main parser logic
│   │   ├── sections.go      # Section parsers
│   │   ├── types.go         # Module struct
│   │   └── reader.go        # Binary utilities
│   └── decoder/             # Instruction decoder
│       ├── decoder.go       # Instruction decoder
│       ├── module.go        # Module integration
│       ├── instruction.go   # Instruction types
│       ├── opcodes.go       # Opcode mapping
│       ├── leb128.go        # LEB128 readers
│       └── verbose.go       # Educational output
├── samples/                 # Test WASM files
├── learnings/               # Documentation
│   ├── PARSER_STATUS.md           # Parser implementation status
│   ├── DECODER_INTEGRATION.md     # Integration architecture
│   ├── WASM_BYTE_VISUALIZATION.md # Byte-level format guide
│   └── WASM_STRUCTURE.md          # WASM format overview
├── ARCHITECTURE.md          # System design
├── DEVELOPER_GUIDE.md       # Implementation roadmap
└── README.md                # Project overview
```

---

## Pipeline Architecture

```
┌──────────┐    ┌────────┐    ┌─────────┐    ┌──────────┐
│ WASM     │ → │ Parser │ → │ Decoder │ → │ Display  │
│ File     │    │        │    │         │    │ Results  │
└──────────┘    └────────┘    └─────────┘    └──────────┘
  41 bytes      Module with    Module with    Disassembly
                raw bytes      Instructions
```

**Stage 1: Parser**
- Reads WASM binary format
- Validates magic number and version
- Parses all 12 section types
- Extracts raw bytecode

**Stage 2: Decoder**
- Converts raw bytes to instructions
- Decodes opcodes and immediates
- Handles 180+ instruction types
- Stores structured instruction objects

**Stage 3: Display**
- Formats output for humans
- Shows function signatures
- Lists instructions with immediates

---

## Understanding the Output

### Parse Command
```
✓ Loaded WASM file: samples/add.wasm (41 bytes)

========== WASM Binary Parser - Educational Mode ==========
--- Header Section ---
Bytes 0-3:   Magic Number = 0x00 0x61 0x73 0x6D (\0asm)
Bytes 4-7:   Version = 0x01 0x00 0x00 0x00 (version 1)

--- Section Parsing ---
Section #1: Type (7 bytes)
  Type[0]: (i32, i32) -> (i32)

Section #2: Function (2 bytes)
  Function[0]: uses Type[0]

Section #3: Export (7 bytes)
  Export[0]: "add" (func 0)

Section #4: Code (9 bytes)
  Code[0]: 0 local(s), 6 instruction byte(s)

✓ Parsing complete!
```

### Decode Command (with -v)
```
========== WASM Instruction Decoder - Educational Mode ==========
Total bytecode size: 6 bytes

Instruction #0 (byte offset 0):
  Byte 0   : Opcode = 0x20 (local.get)
  Bytes 1-1: Index = 0 (LEB128, 1 byte)
  Summary: local.get local 0

Instruction #1 (byte offset 2):
  Byte 2   : Opcode = 0x20 (local.get)
  Bytes 3-3: Index = 1 (LEB128, 1 byte)
  Summary: local.get local 1

Instruction #2 (byte offset 4):
  Byte 4   : Opcode = 0x6A (i32.add)
  Summary: i32.add

Instruction #3 (byte offset 5):
  Byte 5   : Opcode = 0x0B (end)
  Summary: end

✓ Decoding complete!
```

### Disasm Command
```
========== DISASSEMBLY ==========

1 Function(s) in module:

--- Function #0: add (i32, i32) -> (i32) ---
Instructions (4):
    0: local.get           0
    1: local.get           1
    2: i32.add
    3: end
```

---

## What Each Instruction Means

### Common Instructions

| Instruction | Opcode | What it does | Example |
|------------|--------|--------------|---------|
| `local.get` | 0x20 | Push local variable to stack | `local.get 0` → push param 0 |
| `local.set` | 0x21 | Pop stack to local variable | `local.set 1` → save to local 1 |
| `i32.const` | 0x41 | Push constant | `i32.const 42` → push 42 |
| `i32.add` | 0x6A | Add two i32 values | pop b, pop a, push a+b |
| `i32.sub` | 0x6B | Subtract | pop b, pop a, push a-b |
| `i32.mul` | 0x6C | Multiply | pop b, pop a, push a*b |
| `i32.lt_s` | 0x48 | Less than (signed) | pop b, pop a, push a<b |
| `i32.gt_s` | 0x4A | Greater than (signed) | pop b, pop a, push a>b |
| `block` | 0x02 | Begin block | `block void` |
| `loop` | 0x03 | Begin loop | `loop void` |
| `if` | 0x04 | Conditional | `if void` |
| `br` | 0x0C | Branch (jump) | `br 0` → jump to end of block |
| `br_if` | 0x0D | Conditional branch | `br_if 0` → jump if top of stack is true |
| `call` | 0x10 | Call function | `call 2` → call function 2 |
| `end` | 0x0B | End block/function | marks end |

### Example: add function
```
local.get 0    # Push parameter 0 to stack
local.get 1    # Push parameter 1 to stack
i32.add        # Pop both, add them, push result
end            # Return top of stack
```

**Execution trace:**
```
Stack: []
local.get 0 → Stack: [10]       (assuming param 0 = 10)
local.get 1 → Stack: [10, 32]   (assuming param 1 = 32)
i32.add     → Stack: [42]       (pop 10 and 32, push 10+32)
end         → Return 42
```

---

## Testing All Samples

```bash
# Test all WASM files
for file in samples/*.wasm; do
    echo "Testing: $file"
    go run core/main.go disasm "$file" | grep "Function #"
done
```

Expected output:
```
Testing: samples/add.wasm
--- Function #0: add (i32, i32) -> (i32) ---

Testing: samples/sum.wasm
--- Function #0: sum (i32) -> (i32) ---

Testing: samples/fib.wasm
--- Function #0: fib (i32) -> (i32) ---

...
```

---

## Next Steps

### Current Status (✅ Complete)
- Parser: 100% complete
- Decoder: 100% complete
- Integration: 100% complete
- CLI: 100% complete

### What's Next (⏳ Not Started)
- **Interpreter** - Execute decoded instructions
- **Stack Machine** - Runtime execution engine
- **Function Calls** - Call and return handling
- **Memory Operations** - Linear memory support
- **Visualizer** - Debug tool for execution

### Building the Interpreter

See `ARCHITECTURE.md` for interpreter design.

Quick overview:
```go
// What we have now:
instructions := module.Codes[0].Instructions.([]decoder.Instruction)

// What to build next:
vm := NewVM()
result := vm.Execute(instructions, args)
// result = 42 (for add(10, 32))
```

---

## Learning Resources

- **[testing.md](testing.md)** - Comprehensive testing guide
- **[integration.md](integration.md)** - Integration summary
- **[architecture.md](architecture.md)** - System design
- **[../learnings/PARSER_STATUS.md](../learnings/PARSER_STATUS.md)** - Complete parser guide
- **[../learnings/DECODER_INTEGRATION.md](../learnings/DECODER_INTEGRATION.md)** - Architecture deep-dive
- **[../learnings/WASM_BYTE_VISUALIZATION.md](../learnings/WASM_BYTE_VISUALIZATION.md)** - Byte-level format

---

## Getting Help

### Common Issues

**Import errors:**
```
package cli/core/decoder is not in GOROOT
```
Solution: Run from project root: `go run core/main.go ...`

**No such file:**
```
no such file or directory: samples/add.wasm
```
Solution: Run from project root where samples/ directory exists

**Compilation errors:**
```
declared and not used: module
```
Solution: Run `go build` to check for issues

### Debug Mode

For maximum educational output:
```bash
go run core/main.go decode -v samples/add.wasm 2>&1 | less
```

This shows:
- Byte-by-byte parsing
- Section structure
- Instruction decoding
- LEB128 decoding steps

---

## Summary

**What you can do now:**
- ✅ Parse any WASM file
- ✅ Decode all instructions
- ✅ Disassemble to readable format
- ✅ Understand WASM format deeply

**What you'll build next:**
- ⏳ Execute instructions
- ⏳ Run WASM programs
- ⏳ Visualize execution

**Completion:** ~40% (Parser + Decoder complete, Interpreter pending)
