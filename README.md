# WebAssembly Interpreter

A WebAssembly bytecode interpreter built from scratch in Go.

## Features

- Binary parser for WASM modules
- Stack-based VM execution
- Disassembler & visualizer
- CLI: `run`, `disasm`, `viz`

## Quick Start

### Test Samples

**Node.js**:
```bash
node test-runner.js
```

**Wasmtime**:
```bash
~/.wasmtime/bin/wasmtime --invoke add samples/add.wasm 10 32  # → 42
~/.wasmtime/bin/wasmtime --invoke sum samples/sum.wasm 10    # → 55
```

### Build & Use (Now Available!)

```bash
# Parse WASM file (validate and show structure)
go run core/main.go parse samples/add.wasm

# Decode with verbose output (educational mode)
go run core/main.go decode -v samples/add.wasm

# Disassemble (readable output)
go run core/main.go disasm samples/sum.wasm
```

**Example output:**
```
--- Function #0: add (i32, i32) -> (i32) ---
Instructions (4):
    0: local.get           0
    1: local.get           1
    2: i32.add
    3: end
```

## Samples

| File | Function | Example |
|------|----------|---------|
| `add.wasm` | `add(a, b)` | `add(10, 32) → 42` |
| `sum.wasm` | `sum(n)` | `sum(10) → 55` |
| `fib.wasm` | `fib(n)` | `fib(10) → 55` |
| `max.wasm` | `max(a, b)` | `max(42, 17) → 42` |

## Architecture

```
CLI → Loader → Decoder → Interpreter
                ↓
        Module (types, code, exports)
                ↓
        Stack Machine + Memory
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for details.

## Status

- [x] Day 0: Setup, samples, test runners, docs
- [x] **Days 1-2: Parser & decoder (COMPLETE!)** ✅
  - [x] Complete WASM binary parser (all 12 sections)
  - [x] Instruction decoder (180+ opcodes)
  - [x] Disassembler with clean output
  - [x] CLI with parse/decode/disasm commands
- [ ] Days 3-5: Interpreter (stack, control flow, calls, memory)
- [ ] Day 6: Enhanced CLI & tests
- [ ] Days 7-8: Visualizer

**Current Progress: ~40% Complete**

See [QUICKSTART.md](QUICKSTART.md) for usage guide.

## Project Structure

```
interpret-wasm/
├── core/              # Go implementation
│   └── main.go
├── samples/           # WASM test files
├── test-runner.js     # Node.js tests
├── ARCHITECTURE.md    # Design
├── DEVELOPER_GUIDE.md # Implementation guide
└── README.md
```

## Documentation

- **[QUICKSTART.md](QUICKSTART.md)**: Quick start guide and CLI usage
- **[ARCHITECTURE.md](ARCHITECTURE.md)**: System design
- **[DEVELOPER_GUIDE.md](DEVELOPER_GUIDE.md)**: Implementation roadmap
- **[learnings/DECODER_INTEGRATION.md](learnings/DECODER_INTEGRATION.md)**: Parser + Decoder architecture
- **[learnings/PARSER_STATUS.md](learnings/PARSER_STATUS.md)**: Complete parser implementation guide
- **[learnings/WASM_BYTE_VISUALIZATION.md](learnings/WASM_BYTE_VISUALIZATION.md)**: Byte-level format guide

## Tech Stack

- Go 1.25.3
- Node.js v24 (testing)
- wasmtime (validation)

## Resume Blurb

Built a WebAssembly interpreter in Go—binary parsing, stack-based VM, disassembler, and runtime visualizer.

## Resources

- [WASM Spec](https://webassembly.github.io/spec/)
- [Binary Format](https://webassembly.github.io/spec/core/binary/)
- [WABT Tools](https://github.com/WebAssembly/wabt)
