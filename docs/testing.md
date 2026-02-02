# Testing Guide - How to Test the WASM Interpreter

## Prerequisites

Make sure you're in the project root directory:
```bash
cd /home/sanchit/Projects/interpret-wasm
pwd
# Should show: /home/sanchit/Projects/interpret-wasm
```

---

## Quick Test (30 seconds)

### 1. Test the Help Command
```bash
go run core/main.go help
```

**Expected output:**
```
WebAssembly Interpreter & Disassembler

Usage: go run core/main.go [command] [options] <file.wasm>

Commands:
  parse    Parse WASM file and show module structure
  decode   Parse + decode all instructions (verbose)
  disasm   Parse + decode + show disassembly
  help     Show this help message
...
```

✅ **If you see this, the CLI is working!**

---

### 2. Test Parsing (Simple)
```bash
go run core/main.go parse samples/add.wasm
```

**Expected output:**
```
✓ Loaded WASM file: samples/add.wasm (41 bytes)

========== WASM Binary Parser - Educational Mode ==========
Total file size: 41 bytes

--- Header Section ---
Bytes 0-3:   Magic Number = 0x00 0x61 0x73 0x6D (\0asm)
...

Section #1:
  Byte 8   : Section ID = 0x01 (Type)
  ...
  Type[0]: (i32, i32) -> (i32)

✓ Parsing complete!
```

✅ **If you see this, the parser is working!**

---

### 3. Test Disassembly
```bash
go run core/main.go disasm samples/add.wasm
```

**Expected output (last part):**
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

✅ **If you see this, decoder integration is working!**

---

## Comprehensive Test (2 minutes)

### Test All Sample Files

Run this command to test all 7 sample files:

```bash
for file in samples/*.wasm; do
    echo "========================================="
    echo "Testing: $file"
    echo "========================================="
    go run core/main.go disasm "$file" | grep -A 3 "Function #0"
    echo ""
done
```

**Expected output:**
```
=========================================
Testing: samples/add.wasm
=========================================
--- Function #0: add (i32, i32) -> (i32) ---
Instructions (4):
    0: local.get           0
    1: local.get           1

=========================================
Testing: samples/sum.wasm
=========================================
--- Function #0: sum (i32) -> (i32) ---
Locals: 2xi32
Instructions (23):
    0: i32.const           1

...
```

✅ **If all 7 files show output, everything is working!**

---

## Detailed Testing (Educational Mode)

### Test Verbose Decoding

This shows byte-by-byte instruction decoding:

```bash
go run core/main.go decode -v samples/add.wasm
```

**Scroll through the output** - you'll see:

1. **Parser output** (parsing sections)
2. **Decoder output** (decoding instructions byte-by-byte)

**Look for this section:**
```
========== WASM Instruction Decoder - Educational Mode ==========
Total bytecode size: 6 bytes

--- Instruction Decoding ---

Instruction #0 (byte offset 0):
  Byte 0   : Opcode = 0x20 (local.get)
  Bytes 1   -1   : Index = 0 (LEB128, 1 byte(s))
  Total bytes: 2
  Summary: local.get local 0

Instruction #1 (byte offset 2):
  Byte 2   : Opcode = 0x20 (local.get)
  Bytes 3   -3   : Index = 1 (LEB128, 1 byte(s))
  Total bytes: 2
  Summary: local.get local 1

Instruction #2 (byte offset 4):
  Byte 4   : Opcode = 0x6A (i32.add)
  Total bytes: 1
  Summary: i32.add

Instruction #3 (byte offset 5):
  Byte 5   : Opcode = 0x0B (end)
  Total bytes: 1
  Summary: end

✓ Decoding complete!
```

✅ **This shows the decoder working in educational mode!**

---

## Test Individual Files

### Simple Addition (add.wasm)
```bash
go run core/main.go disasm samples/add.wasm
```

**What it does:** Returns a + b

**Expected instructions:**
```
    0: local.get           0
    1: local.get           1
    2: i32.add
    3: end
```

---

### Loop Example (sum.wasm)
```bash
go run core/main.go disasm samples/sum.wasm
```

**What it does:** Returns 1+2+3+...+n

**Expected instructions (23 total):**
```
    0: i32.const           1
    1: local.set           1
    2: i32.const           0
    3: local.set           2
    4: block               void
    5: loop                void
    6: local.get           1
    7: local.get           0
    8: i32.gt_s
    9: br_if               1
   ...
```

✅ **You should see control flow instructions: block, loop, br_if**

---

### Conditional Example (max.wasm)
```bash
go run core/main.go disasm samples/max.wasm
```

**What it does:** Returns max(a, b)

**Expected instructions:**
```
    0: local.get           0
    1: local.get           1
    2: i32.gt_s
    3: if                  i32
    4: local.get           0
    5: else
    6: local.get           1
    7: end
    8: end
```

✅ **You should see if/else instructions**

---

### Complex Example (comprehensive.wasm)
```bash
go run core/main.go disasm samples/comprehensive.wasm
```

**What it does:** Multiple functions with memory, tables, globals

**Expected:**
```
7 Function(s) in module:

--- Function #0: func_0 (i32, i32) -> (i32) ---
Instructions (9):
...

--- Function #1: func_1 (i32, i32) -> (i32) ---
Instructions (9):
...
```

✅ **You should see 7 functions with different instruction types**

---

## Verify Specific Features

### Check Memory Operations
```bash
go run core/main.go disasm samples/comprehensive.wasm | grep -A 5 "i32.load"
```

**Expected:**
```
    7: i32.load            align=2, offset=0
```

✅ **Memory operations are decoded**

---

### Check Global Operations
```bash
go run core/main.go disasm samples/comprehensive.wasm | grep "global"
```

**Expected:**
```
    0: global.get          4
    9: global.get          1
   12: global.set          1
```

✅ **Global operations are decoded**

---

### Check Control Flow
```bash
go run core/main.go disasm samples/sum.wasm | grep -E "block|loop|br"
```

**Expected:**
```
    4: block               void
    5: loop                void
    9: br_if               1
   18: br                  0
```

✅ **Control flow is decoded**

---

## Troubleshooting

### Error: "package cli/core/parser is not in GOROOT"

**Problem:** Running from wrong directory

**Solution:**
```bash
cd /home/sanchit/Projects/interpret-wasm
go run core/main.go help
```

---

### Error: "no such file: samples/add.wasm"

**Problem:** Running from wrong directory or samples missing

**Solution:**
```bash
# Check if samples exist
ls samples/

# Should show:
# add.wasm  comprehensive.wasm  fact.wasm  fib.wasm  forty_two.wasm  max.wasm  sum.wasm
```

---

### Error: Compilation errors

**Problem:** Code has syntax errors

**Solution:**
```bash
# Check for errors
go build -o /dev/null core/main.go

# If errors appear, check git status
git status

# Revert if needed
git checkout core/main.go core/parser/types.go
```

---

### Output looks wrong

**Problem:** Parser or decoder not working

**Solution:**
```bash
# Test parser only (no decoder)
go run core/main.go parse samples/add.wasm

# If parser works but decoder doesn't:
go run core/main.go decode -v samples/add.wasm

# Check for error messages
```

---

## Automated Test Script

Create a test script:

```bash
cat > test_all.sh << 'EOF'
#!/bin/bash

echo "========================================="
echo "WASM Interpreter - Automated Test Suite"
echo "========================================="
echo ""

# Test 1: Help command
echo "Test 1: Help Command"
go run core/main.go help > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "  ✓ Help command works"
else
    echo "  ✗ Help command failed"
    exit 1
fi
echo ""

# Test 2: Parse command
echo "Test 2: Parse Command"
go run core/main.go parse samples/add.wasm > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "  ✓ Parse command works"
else
    echo "  ✗ Parse command failed"
    exit 1
fi
echo ""

# Test 3: Decode command
echo "Test 3: Decode Command"
go run core/main.go decode samples/add.wasm > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "  ✓ Decode command works"
else
    echo "  ✗ Decode command failed"
    exit 1
fi
echo ""

# Test 4: Disasm command
echo "Test 4: Disasm Command"
go run core/main.go disasm samples/add.wasm > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "  ✓ Disasm command works"
else
    echo "  ✗ Disasm command failed"
    exit 1
fi
echo ""

# Test 5: All sample files
echo "Test 5: All Sample Files"
success=0
total=0
for file in samples/*.wasm; do
    total=$((total + 1))
    go run core/main.go disasm "$file" > /dev/null 2>&1
    if [ $? -eq 0 ]; then
        success=$((success + 1))
        echo "  ✓ $(basename $file)"
    else
        echo "  ✗ $(basename $file)"
    fi
done
echo ""

echo "========================================="
echo "Results: $success/$total tests passed"
echo "========================================="

if [ $success -eq $total ]; then
    echo "✓ All tests passed!"
    exit 0
else
    echo "✗ Some tests failed"
    exit 1
fi
EOF

chmod +x test_all.sh
```

Run the test script:
```bash
./scripts/test.sh
```

**Expected output:**
```
=========================================
WASM Interpreter - Automated Test Suite
=========================================

Test 1: Help Command
  ✓ Help command works

Test 2: Parse Command
  ✓ Parse command works

Test 3: Decode Command
  ✓ Decode command works

Test 4: Disasm Command
  ✓ Disasm command works

Test 5: All Sample Files
  ✓ add.wasm
  ✓ comprehensive.wasm
  ✓ fact.wasm
  ✓ fib.wasm
  ✓ forty_two.wasm
  ✓ max.wasm
  ✓ sum.wasm

=========================================
Results: 7/7 tests passed
=========================================
✓ All tests passed!
```

---

## What Success Looks Like

### ✅ Parser Working
- No errors when running `parse` command
- Shows section types and counts
- Displays "✓ Parsing complete!"

### ✅ Decoder Working
- No errors when running `decode` command
- Shows instruction opcodes
- Displays "✓ Decoding complete!"

### ✅ Integration Working
- `disasm` command shows readable output
- Function names appear (like "add", "sum")
- Instructions have proper names (local.get, i32.add)
- Immediates are shown (indices, constants)

### ✅ All Features Working
- All 7 sample files disassemble without errors
- Control flow instructions appear (block, loop, if, br)
- Memory operations appear (i32.load, i32.store)
- Global operations appear (global.get, global.set)

---

## Manual Verification Checklist

Use this checklist to verify everything works:

```
[ ] Help command shows usage
[ ] Parse command works on add.wasm
[ ] Decode command works on add.wasm
[ ] Disasm command works on add.wasm
[ ] Disasm shows 4 instructions for add.wasm
[ ] Disasm shows 23 instructions for sum.wasm
[ ] Control flow (block, loop) appears in sum.wasm
[ ] Conditional (if, else) appears in max.wasm
[ ] All 7 sample files disassemble successfully
[ ] Verbose mode shows byte-by-byte decoding
[ ] No compilation errors
[ ] No runtime errors
```

**If all checkboxes pass: 🎉 Everything is working perfectly!**

---

## Quick Reference

```bash
# From project root (/home/sanchit/Projects/interpret-wasm)

# Show help
go run core/main.go help

# Test one file
go run core/main.go disasm samples/add.wasm

# Test all files
for f in samples/*.wasm; do go run core/main.go disasm "$f" | grep "Function #"; done

# Verbose mode (educational)
go run core/main.go decode -v samples/add.wasm

# Run automated tests
./scripts/test.sh
```

---

## Next Steps After Testing

Once everything works:

1. **Read the docs:**
   - `QUICKSTART.md` - Quick reference
   - `DECODER_INTEGRATION.md` - Architecture deep-dive

2. **Understand the code:**
   - Start at `core/main.go`
   - Follow to `core/parser/parser.go`
   - Then `core/decoder/module.go`

3. **Build the interpreter:**
   - See `ARCHITECTURE.md` for design
   - Implement stack machine
   - Execute instructions

**Happy testing!** 🚀
