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

### Build (Future)

```bash
go build -o yourwasm ./core
./yourwasm run samples/add.wasm 10 32
./yourwasm disasm samples/sum.wasm
./yourwasm viz samples/fib.wasm 10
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
- [ ] Days 1-2: Parser & disassembler
- [ ] Days 3-5: Interpreter (stack, control flow, calls, memory)
- [ ] Day 6: CLI & tests
- [ ] Days 7-8: Visualizer

See [DEVELOPER_GUIDE.md](DEVELOPER_GUIDE.md) for roadmap.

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

- **[ARCHITECTURE.md](ARCHITECTURE.md)**: System design
- **[DEVELOPER_GUIDE.md](DEVELOPER_GUIDE.md)**: Implementation roadmap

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
