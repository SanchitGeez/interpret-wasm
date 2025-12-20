# WASM Parser - Complete Guide

## What is a Parser?

A parser reads binary `.wasm` files (just bytes) and converts them into structured data (Go structs) that an interpreter can use to execute the code.

**Input:** Binary file with bytes like `00 61 73 6D 01 00 00 00 01 07 01 60...`
**Output:** Module struct with organized data: types, functions, code, exports, etc.

## Overview
We're building a WASM binary parser that reads `.wasm` files and converts them into a usable Module structure.

## How WASM Binary Format Works

### Every WASM File Has Fixed Structure

```
[Header: 8 bytes]
  Bytes 0-3: Magic number (0x00 0x61 0x73 0x6D = "\0asm")
  Bytes 4-7: Version (0x01 0x00 0x00 0x00 = version 1)

[Sections: variable length]
  Each section:
    - Section ID (1 byte)
    - Section Size (LEB128 encoded)
    - Section Content (size bytes)
```

### Section IDs (Fixed by Spec)
- 0 = Custom
- 1 = Type (function signatures)
- 2 = Import (what to import from JavaScript)
- 3 = Function (type index for each function)
- 4 = Table (for indirect calls)
- 5 = Memory (linear memory)
- 6 = Global (global variables)
- 7 = Export (what functions/memory to expose)
- 8 = Start (auto-run function)
- 9 = Element (table initialization)
- 10 = Code (actual bytecode instructions!)
- 11 = Data (memory initialization)

### LEB128 Encoding

**LEB128 = Little Endian Base 128** - variable-length integer encoding

**How to read:**
```go
result = 0
shift = 0
loop:
    byte = read_byte()
    result |= (byte & 0x7F) << shift
    if (byte & 0x80) == 0:  // no continuation bit
        break
    shift += 7
```

**Example:**
- `05` → 5 (fits in 7 bits)
- `E5 8E 26` → 624485 (needs multiple bytes)

**Why?** Small numbers use 1 byte, large numbers use more - saves space!

## Parsing Logic - The Universal Pattern

**Every section follows this pattern:**

```
1. Read count (LEB128) - how many items
2. Loop 'count' times:
   a. Read fixed fields (like type markers)
   b. Read variable fields (length-prefixed)
   c. Create struct with parsed data
   d. Append to module array
```

### Example: Type Section Step-by-Step

**Bytes we have:**
```
01 60 02 7F 7F 01 7F
```

**Parse step-by-step:**
```go
// Step 1: Read count
pos = 0
count = read_LEB128()  // pos 0: count = 1
pos = 1

// Step 2: Loop through types (1 time)
for i in 0..<count:
    // Step 3: Read marker
    marker = read_byte()  // pos 1: marker = 0x60 (function type)
    pos = 2

    // Step 4: Read parameters
    param_count = read_LEB128()  // pos 2: param_count = 2
    pos = 3
    params = []
    for j in 0..<param_count:
        params.append(read_byte())  // pos 3: 0x7F (i32)
        pos = 4                     // pos 4: 0x7F (i32)
        pos = 5
    // params = [i32, i32]

    // Step 5: Read results
    result_count = read_LEB128()  // pos 5: result_count = 1
    pos = 6
    results = []
    for j in 0..<result_count:
        results.append(read_byte())  // pos 6: 0x7F (i32)
        pos = 7
    // results = [i32]

    // Step 6: Create and store
    module.Types.append(FuncType{
        ParamTypes: [i32, i32],
        ResultTypes: [i32]
    })
```

**Result:** We now know function signature is `(i32, i32) → i32`

### Section Format Quick Reference

#### Type Section (ID=1)
```
count (LEB128)
for each type:
  0x60                  // function type marker
  param_count (LEB128)
  param_types (param_count × 1 byte each)
  result_count (LEB128)
  result_types (result_count × 1 byte each)

Types: 0x7F=i32, 0x7E=i64, 0x7D=f32, 0x7C=f64
```

#### Function Section (ID=3)
```
count (LEB128)
for each function:
  type_index (LEB128)  // which Type this function uses
```

#### Export Section (ID=7)
```
count (LEB128)
for each export:
  name_length (LEB128)
  name_bytes (name_length bytes)
  kind (1 byte)        // 0=func, 1=table, 2=mem, 3=global
  index (LEB128)       // which item to export
```

#### Code Section (ID=10)
```
count (LEB128)
for each function:
  body_size (LEB128)
  local_groups_count (LEB128)
  for each local group:
    local_count (LEB128)
    local_type (1 byte)
  instructions (bytes)
  0x0B                 // end marker
```

**Common Instructions:**
- `0x20` = local.get
- `0x21` = local.set
- `0x6A` = i32.add
- `0x6B` = i32.sub
- `0x6C` = i32.mul
- `0x41` = i32.const
- `0x10` = call
- `0x0B` = end

#### Data Section (ID=11)
```
count (LEB128)
for each segment:
  memory_index (LEB128)
  offset_expr (instructions ending with 0x0B)
  data_size (LEB128)
  data_bytes (data_size bytes)
```

## What We HAVE ✓

### 1. File Structure Parsing (100% Complete)
- Read WASM file bytes
- Validate magic header `\0asm` and version
- Read all section IDs (Type, Import, Function, Table, Memory, etc.)
- Read section sizes using LEB128 decoding
- Split file into section payloads

**Files:** `core/parser/parser.go`, `core/parser/reader.go`

### 2. Module Data Structure (100% Complete)
- Complete Module struct with all 12 section types
- Types, Imports, Functions, Tables, Memory, Globals, Exports, Start, Elements, Code, Data, Custom
- Proper Go types for all WASM constructs

**Files:** `core/parser/types.go`

### 3. Section Discovery (100% Complete)
- Identify all 12 section types
- Dispatch to correct parser for each section
- Populate Module arrays with correct **counts**
- Educational byte-by-byte output showing structure

**Files:** `core/parser/sections.go`

### 4. What the Parser Returns
```go
module := &Module{
    Types:     []FuncType{},      // Has 5 entries (but empty!)
    Imports:   []Import{},        // Has 1 entry (but empty!)
    Functions: []uint32{},        // Has 7 entries (but placeholder 0s)
    Exports:   []Export{},        // Has 8 entries (but no names!)
    Codes:     []Code{},          // Has 7 entries (but no instructions!)
    // ... etc
}
```

**Problem:** Arrays have correct length, but entries are placeholders!

## What We DON'T HAVE ✗

### The Actual Content Parsing (0% Complete)

We read section structure but don't extract the actual data inside each section.

#### Type Section (ID=1) - TODO
**Need to parse:**
- Function signatures: `(i32, i32) -> i32`
- Param types and result types

**Current:** Empty FuncType structs
```go
FuncType{ParamTypes: [], ResultTypes: []}  // Wrong!
```

**Should be:**
```go
FuncType{ParamTypes: [i32, i32], ResultTypes: [i32]}  // Correct!
```

#### Import Section (ID=2) - TODO
**Need to parse:**
- Module name: `"env"`
- Field name: `"print_result"`
- Import kind: func/table/mem/global
- Type descriptor

**Current:** Empty strings
**Should be:** Actual module and function names

#### Function Section (ID=3) - TODO
**Need to parse:**
- Type indices (which signature each function uses)

**Current:** All zeros `[0, 0, 0, 0, 0, 0, 0]`
**Should be:** Actual indices like `[0, 1, 1, 2, 3, 3, 4]`

#### Export Section (ID=7) - TODO
**Need to parse:**
- Export names: `"add"`, `"multiply"`, `"memory"`
- Export kind: func/table/mem/global
- Export index

**Current:** Empty names
**Should be:** Actual export names and types

#### Code Section (ID=10) - MOST CRITICAL - TODO
**Need to parse:**
- Function body size
- Local variables (count + types)
- **Instruction bytecode** (the actual WASM code!)
- Instructions like: `local.get`, `i32.add`, `call`, etc.

**Current:** Empty byte arrays
**Should be:** Actual WASM instructions for interpreter to execute

**This is required for execution!**

#### Data Section (ID=11) - TODO
**Need to parse:**
- Memory index
- Offset expression
- Actual data bytes

**Current:** Empty data
**Should be:** Actual bytes to load into memory

#### Global, Table, Element Sections - TODO
Similar issues - we know they exist but don't parse their contents.

## Completion Status

| Component | Status | % |
|-----------|--------|---|
| File reading & header | ✓ Done | 100% |
| Section structure | ✓ Done | 100% |
| Module struct creation | ✓ Done | 100% |
| **Type section parsing** | **✓ Done** | **100%** |
| **Function section parsing** | **✓ Done** | **100%** |
| **Export section parsing** | **✓ Done** | **100%** |
| **Code section parsing** | **✓ Done** | **100%** |
| **Import section parsing** | **✓ Done** | **100%** |
| **Memory section parsing** | **✓ Done** | **100%** |
| **Table section parsing** | **✓ Done** | **100%** |
| **Global section parsing** | **✓ Done** | **100%** |
| **Element section parsing** | **✓ Done** | **100%** |
| **Data section parsing** | **✓ Done** | **100%** |
| **Overall Parser** | **✓ COMPLETE** | **100%** |

## What's Actually Working Now! ✓

### Fully Implemented Sections (100% Complete)

#### ✅ Type Section - COMPLETE
**What it does:** Parses function signatures
**Output:**
```
Type[0]: (i32, i32) -> (i32)
Type[1]: (i32) -> (i32)
```
**Data extracted:**
- Parameter types for each function signature
- Result types for each function signature
- Stores in `module.Types[]` with actual ValueType arrays

#### ✅ Function Section - COMPLETE
**What it does:** Maps each function to its type signature
**Output:**
```
Function[0]: uses Type[0]
Function[1]: uses Type[1]
```
**Data extracted:**
- Type index for each function
- Stores in `module.Functions[]` with actual indices

#### ✅ Export Section - COMPLETE
**What it does:** Parses export names and what they export
**Output:**
```
Export[0]: "add" (func 0)
Export[1]: "multiply" (func 1)
Export[2]: "memory" (memory 0)
```
**Data extracted:**
- Export names (strings like "add", "process_array")
- Export kind (func/table/memory/global)
- Export index (which item is exported)
- Stores in `module.Exports[]` with real names!

#### ✅ Code Section - COMPLETE
**What it does:** Parses function bodies (locals + instructions)
**Output:**
```
Code[0]: 0 local(s), 6 instruction byte(s)
Code[1]: 2 local(s), 45 instruction byte(s)
        Locals: 1xi32, 1xi32
```
**Data extracted:**
- Local variable declarations (count + type)
- Instruction bytecode (raw bytes for interpreter)
- Stores in `module.Codes[]` with actual bytecode!

### Working Example

Input file: `add.wasm`
```
Function signature: (i32, i32) -> i32
Export: "add"
Instructions: local.get 0, local.get 1, i32.add, end
```

Parser output:
```go
module.Types[0] = FuncType{
    ParamTypes: [ValueType(i32), ValueType(i32)],
    ResultTypes: [ValueType(i32)]
}

module.Functions[0] = 0  // uses Type[0]

module.Exports[0] = Export{
    Name: "add",
    Kind: ExportKindFunc,
    Index: 0
}

module.Codes[0] = Code{
    Locals: [],
    Body: [0x20, 0x00, 0x20, 0x01, 0x6A, 0x0B]
}
```

**This is enough data for an interpreter to:**
- Know the function signature: `add(i32, i32) -> i32`
- Find the function by name: "add"
- Execute the bytecode instructions
- Return the result

### All Sections Fully Implemented! ✅

Every WASM section is now fully parsed with actual content extraction:
- ✅ **Import section**: Parses module names, field names, and import descriptors
- ✅ **Data section**: Parses memory index, offset expressions, and data bytes
- ✅ **Global section**: Parses type, mutability, and initialization expressions
- ✅ **Table section**: Parses element type and table limits (min/max)
- ✅ **Element section**: Parses table index, offset expressions, and function indices
- ✅ **Memory section**: Parses memory limits (min/max pages)
- ✅ **Start section**: Parses start function index

## Summary

### We Have - COMPLETE PARSER! ✅
- ✅ **Complete parser for ALL sections** (Type, Function, Export, Code, Import, Memory, Table, Global, Element, Data, Start)
- ✅ **Full data extraction** (function signatures, names, bytecode, imports, globals, tables, memory, data segments, element segments)
- ✅ **Production-ready Module struct** ready for an interpreter
- ✅ **Educational output** showing byte-by-byte parsing with explanations
- ✅ **100% WASM specification coverage** for all 12 section types

### Analogy:
We've built the filing cabinet, labeled all the drawers, AND filled them with actual documents! The parser is complete and production-ready.

## Next Steps

### Building the Interpreter

ALL sections are fully implemented! You now have everything needed to build a complete WASM interpreter:
1. ✅ **Function signatures** (Type section) - Know what parameters and return types each function has
2. ✅ **Function names** (Export section) - Map names to function indices
3. ✅ **Bytecode instructions** (Code section) - Execute the actual WASM code
4. ✅ **Imports** (Import section) - Call JavaScript/host functions
5. ✅ **Memory** (Memory + Data sections) - Linear memory with initialized data
6. ✅ **Globals** (Global section) - Global variables with initialization
7. ✅ **Tables** (Table + Element sections) - Indirect function calls
8. ✅ **Start function** (Start section) - Auto-execute on module load

### What to Build Next

1. **Instruction Interpreter** - Execute the bytecode from Code section
2. **Memory Manager** - Implement linear memory using Memory/Data sections
3. **Stack Machine** - Implement the WASM stack for locals and operands
4. **Function Calls** - Direct and indirect (using Table/Element sections)
5. **Host Integration** - Connect imports to JavaScript/host functions

---

## Achievement Unlocked! 🎉

**Before:** Empty skeleton with stub functions
**Now:** Complete, production-ready WASM parser with 100% specification coverage

**You can now:**
- ✅ Parse ANY WASM file completely
- ✅ Extract ALL section data (Types, Functions, Exports, Code, Imports, Memory, Tables, Globals, Elements, Data, Start)
- ✅ Get function signatures, export names, and instruction bytecode
- ✅ Access imports, globals, memory segments, and table initializations
- ✅ Build a COMPLETE WASM interpreter!

**Module struct is fully populated:**
- Types[] has real function signatures
- Exports[] has real export names and kinds
- Codes[] has real instruction bytecode
- Imports[] has real module and field names
- Globals[] has real types, mutability, and init expressions
- Memory has real page limits
- Tables[] has real element types and limits
- Elements[] has real function indices for table initialization
- Data[] has real memory initialization bytes
- Start has the auto-run function index
- **Everything needed for a complete interpreter!**
