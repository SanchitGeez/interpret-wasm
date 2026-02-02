# WASM Parser - Byte-Level Visualization Guide

## Table of Contents
1. [Complete WASM File Structure](#complete-wasm-file-structure)
2. [Header Breakdown](#header-breakdown)
3. [LEB128 Encoding Visualized](#leb128-encoding-visualized)
4. [Section Structure Pattern](#section-structure-pattern)
5. [Type Section (ID=1) - Visual Breakdown](#type-section-visual)
6. [Function Section (ID=3) - Visual Breakdown](#function-section-visual)
7. [Export Section (ID=7) - Visual Breakdown](#export-section-visual)
8. [Code Section (ID=10) - Visual Breakdown](#code-section-visual)
9. [Complete Example: Simple Add Function](#complete-example)
10. [Memory & Data Sections](#memory-data-sections)
11. [Import & Global Sections](#import-global-sections)
12. [Full Parsing Flow Diagram](#full-parsing-flow)

---

## Complete WASM File Structure

```
┌─────────────────────────────────────────────────────────────────┐
│                         WASM BINARY FILE                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │ HEADER (8 bytes - ALWAYS FIRST)                          │  │
│  │ ┌────────────┬────────────────────────────────────────┐  │  │
│  │ │ Magic (4)  │ Version (4)                            │  │  │
│  │ │ \0asm      │ 0x01 0x00 0x00 0x00                   │  │  │
│  │ └────────────┴────────────────────────────────────────┘  │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                   │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │ SECTION 1: Type (Optional)                               │  │
│  │ ┌──────┬─────────┬──────────────────────────────────┐   │  │
│  │ │ ID=1 │ Size    │ Payload (function signatures)    │   │  │
│  │ └──────┴─────────┴──────────────────────────────────┘   │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                   │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │ SECTION 2: Import (Optional)                             │  │
│  │ ┌──────┬─────────┬──────────────────────────────────┐   │  │
│  │ │ ID=2 │ Size    │ Payload (imports)                │   │  │
│  │ └──────┴─────────┴──────────────────────────────────┘   │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                   │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │ SECTION 3: Function (Optional)                           │  │
│  │ ┌──────┬─────────┬──────────────────────────────────┐   │  │
│  │ │ ID=3 │ Size    │ Payload (type indices)           │   │  │
│  │ └──────┴─────────┴──────────────────────────────────┘   │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                   │
│  ... (more sections) ...                                         │
│                                                                   │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │ SECTION 10: Code (Optional but CRITICAL!)                │  │
│  │ ┌──────┬─────────┬──────────────────────────────────┐   │  │
│  │ │ ID=10│ Size    │ Payload (instruction bytecode!)  │   │  │
│  │ └──────┴─────────┴──────────────────────────────────┘   │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘

KEY:
  ┌─┐ = Container/Box
  │ │ = Vertical borders
  └─┘ = Bottom corners
```

---

## Header Breakdown

```
BYTE POSITION:    0    1    2    3    4    5    6    7
                  ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
              ┌────┬────┬────┬────┬────┬────┬────┬────┐
  HEX VALUES: │ 00 │ 61 │ 73 │ 6D │ 01 │ 00 │ 00 │ 00 │
              └────┴────┴────┴────┴────┴────┴────┴────┘
                  │                   │
                  └─── MAGIC ─────┘   └──── VERSION ────┘
                      (4 bytes)              (4 bytes)

ASCII VIEW:
              ┌────┬────┬────┬────┬────┬────┬────┬────┐
              │ \0 │ a  │ s  │ m  │ 01 │ 00 │ 00 │ 00 │
              └────┴────┴────┴────┴────┴────┴────┴────┘
                     "asm" string    Version 1 (little-endian)

VALIDATION:
  ✓ Bytes 0-3 MUST be: 0x00 0x61 0x73 0x6D  (the string "\0asm")
  ✓ Bytes 4-7 MUST be: 0x01 0x00 0x00 0x00  (version 1 in little-endian)

  If these don't match → NOT a valid WASM file!
```

---

## LEB128 Encoding Visualized

### How LEB128 Works (Bit-Level)

```
EXAMPLE 1: Small number (5)
═══════════════════════════

Single Byte: 0x05

BIT REPRESENTATION:
┌───┬───┬───┬───┬───┬───┬───┬───┐
│ 0 │ 0 │ 0 │ 0 │ 0 │ 1 │ 0 │ 1 │
└───┴───┴───┴───┴───┴───┴───┴───┘
  ↑                           ↑
  │                           └── Lower 7 bits = value (0000101 = 5)
  └────────────────────────────── Continuation bit = 0 (STOP, we're done!)

RESULT: 5
```

```
EXAMPLE 2: Large number (624485)
═══════════════════════════════════

Three Bytes: 0xE5 0x8E 0x26

BYTE 1: 0xE5
┌───┬───┬───┬───┬───┬───┬───┬───┐
│ 1 │ 1 │ 1 │ 0 │ 0 │ 1 │ 0 │ 1 │
└───┴───┴───┴───┴───┴───┴───┴───┘
  ↑   └────────┬────────────────┘
  │            └── Value bits: 1100101
  └── Continuation: 1 (CONTINUE!)

BYTE 2: 0x8E
┌───┬───┬───┬───┬───┬───┬───┬───┐
│ 1 │ 0 │ 0 │ 0 │ 1 │ 1 │ 1 │ 0 │
└───┴───┴───┴───┴───┴───┴───┴───┘
  ↑   └────────┬────────────────┘
  │            └── Value bits: 0001110
  └── Continuation: 1 (CONTINUE!)

BYTE 3: 0x26
┌───┬───┬───┬───┬───┬───┬───┬───┐
│ 0 │ 0 │ 1 │ 0 │ 0 │ 1 │ 1 │ 0 │
└───┴───┴───┴───┴───┴───┴───┴───┘
  ↑   └────────┬────────────────┘
  │            └── Value bits: 0100110
  └── Continuation: 0 (STOP!)

ASSEMBLY:
  Byte 1 bits (shift 0):  1100101       = 101
  Byte 2 bits (shift 7):  0001110 << 7  = 1792
  Byte 3 bits (shift 14): 0100110 << 14 = 622592
                                    ───────────
                          TOTAL:         624485

RESULT: 624485
```

### LEB128 Reading Algorithm (Visual)

```
START
  ↓
┌─────────────────────┐
│ result = 0          │
│ shift = 0           │
└──────────┬──────────┘
           ↓
      ┌────────────┐
      │ Read byte  │←──────────┐
      └─────┬──────┘           │
            ↓                  │
   ┌────────────────┐          │
   │ Extract lower  │          │
   │ 7 bits         │          │
   └────┬───────────┘          │
        ↓                      │
   ┌────────────────────┐      │
   │ result |= bits<<shift│     │
   │ shift += 7         │      │
   └────┬───────────────┘      │
        ↓                      │
   ┌────────────┐              │
   │ Check bit 7│              │
   │ (0x80)     │              │
   └────┬───────┘              │
        │                      │
   ┌────┴────┐                 │
   │ = 1?    │                 │
   └────┬────┘                 │
        │                      │
    YES │ NO                   │
        │  │                   │
        └──┘                   │
           │                   │
           ↓                   │
       ┌────────┐              │
       │ DONE!  │              │
       └────────┘              │
         RETURN result         │
```

---

## Section Structure Pattern

### Every Section Follows This Pattern:

```
┌─────────────────────────────────────────────────────────────┐
│                        ANY SECTION                           │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  Position N:                                                  │
│  ┌──────────────────┐                                        │
│  │  Section ID      │  1 byte (0-11)                         │
│  │  (1 byte)        │  Example: 0x01 = Type Section          │
│  └──────────────────┘                                        │
│           ↓                                                   │
│  Position N+1:                                                │
│  ┌──────────────────┐                                        │
│  │  Section Size    │  LEB128 encoded                        │
│  │  (variable)      │  Example: 0x07 = 7 bytes               │
│  └──────────────────┘                                        │
│           ↓                                                   │
│  Position N+2... (depends on LEB128 size):                   │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                 SECTION PAYLOAD                       │   │
│  │                                                        │   │
│  │  Always starts with: COUNT (LEB128)                   │   │
│  │  "How many items in this section?"                    │   │
│  │                                                        │   │
│  │  Then: ITEMS (repeated COUNT times)                   │   │
│  │  Each item format depends on section type             │   │
│  └──────────────────────────────────────────────────────┘   │
│                                                               │
└─────────────────────────────────────────────────────────────┘

UNIVERSAL PATTERN FOR ALL SECTIONS:
┌────────┐  ┌──────┐  ┌───────┐  ┌────────────────────┐
│   ID   │→│ Size │→│ Count │→│ Item1, Item2, ...  │
└────────┘  └──────┘  └───────┘  └────────────────────┘
  1 byte    LEB128     LEB128      (Count × Item size)
```

---

## Type Section (ID=1) - Visual Breakdown

### Example: Two Function Signatures

```
BYTE STREAM:
════════════
Position: 0    1    2    3    4    5    6    7    8    9    10   11   12   13   14
          ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
        ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
  HEX:  │ 01 │ 0D │ 02 │ 60 │ 02 │ 7F │ 7F │ 01 │ 7F │ 60 │ 01 │ 7F │ 01 │ 7F │    │
        └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
          │    │    │    │    │    │    │    │    │    │    │    │    │    │
          │    │    │    │    │    │    │    │    │    │    │    │    │    │
   ID=1 ──┘    │    │    │    │    │    │    │    │    │    │    │    │    │
   (Type)      │    │    │    │    │    │    │    │    │    │    │    │    │
               │    │    │    │    │    │    │    │    │    │    │    │    │
   Size=13 ────┘    │    │    │    │    │    │    │    │    │    │    │    │
   bytes            │    │    │    │    │    │    │    │    │    │    │    │
                    │    │    │    │    │    │    │    │    │    │    │    │
   Count=2 ─────────┘    │    │    │    │    │    │    │    │    │    │    │
   signatures            │    │    │    │    │    │    │    │    │    │    │
                         │    │    │    │    │    │    │    │    │    │    │
   ┌────────────────────┘    │    │    │    │    │    │    │    │    │    │
   │ TYPE 0                  │    │    │    │    │    │    │    │    │    │
   │ Marker=0x60 ────────────┘    │    │    │    │    │    │    │    │    │
   │ ParamCount=2 ─────────────────┘    │    │    │    │    │    │    │    │
   │ Param[0]=0x7F (i32) ────────────────┘    │    │    │    │    │    │    │
   │ Param[1]=0x7F (i32) ─────────────────────┘    │    │    │    │    │    │
   │ ResultCount=1 ────────────────────────────────┘    │    │    │    │    │
   │ Result[0]=0x7F (i32) ───────────────────────────────┘    │    │    │    │
   └──────────────────────────────────────────────────────────┘    │    │    │
                                                                    │    │    │
   ┌────────────────────────────────────────────────────────────────┘    │    │
   │ TYPE 1                                                               │    │
   │ Marker=0x60 ──────────────────────────────────────────────────────────┘    │
   │ ParamCount=1 ─────────────────────────────────────────────────────────────┘
   │ Param[0]=0x7F (i32)
   │ ResultCount=1
   │ Result[0]=0x7F (i32)
   └──────────────────────────────────────────────────────────────────────────


PARSED RESULT:
══════════════
┌─────────────────────────────────────────┐
│ module.Types[0]                         │
│ ┌─────────────────────────────────────┐ │
│ │ ParamTypes:  [i32, i32]             │ │
│ │ ResultTypes: [i32]                  │ │
│ │                                     │ │
│ │ Signature: (i32, i32) → i32        │ │
│ └─────────────────────────────────────┘ │
└─────────────────────────────────────────┘

┌─────────────────────────────────────────┐
│ module.Types[1]                         │
│ ┌─────────────────────────────────────┐ │
│ │ ParamTypes:  [i32]                  │ │
│ │ ResultTypes: [i32]                  │ │
│ │                                     │ │
│ │ Signature: (i32) → i32             │ │
│ └─────────────────────────────────────┘ │
└─────────────────────────────────────────┘
```

### Value Type Reference:

```
┌──────────┬──────────┬─────────────────────────┐
│   Hex    │   Type   │      Description        │
├──────────┼──────────┼─────────────────────────┤
│   0x7F   │   i32    │  32-bit integer         │
│   0x7E   │   i64    │  64-bit integer         │
│   0x7D   │   f32    │  32-bit float           │
│   0x7C   │   f64    │  64-bit float           │
└──────────┴──────────┴─────────────────────────┘
```

---

## Function Section (ID=3) - Visual Breakdown

### Example: Three Functions Linking to Types

```
BYTE STREAM:
════════════
Position: 0    1    2    3    4    5
          ↓    ↓    ↓    ↓    ↓    ↓
        ┌────┬────┬────┬────┬────┬────┐
  HEX:  │ 03 │ 04 │ 03 │ 00 │ 01 │ 00 │
        └────┴────┴────┴────┴────┴────┘
          │    │    │    │    │    │
          │    │    │    │    │    │
   ID=3 ──┘    │    │    │    │    │
   (Func)      │    │    │    │    │
               │    │    │    │    │
   Size=4 ─────┘    │    │    │    │
   bytes            │    │    │    │
                    │    │    │    │
   Count=3 ─────────┘    │    │    │
   functions             │    │    │
                         │    │    │
   Function[0] type=0 ───┘    │    │
   Function[1] type=1 ────────┘    │
   Function[2] type=0 ─────────────┘


VISUAL LINKAGE:
═══════════════

   TYPES                    FUNCTIONS
   ┌─────────────┐         ┌──────────────┐
   │ Type[0]:    │    ┌────│ Function[0]  │
   │ (i32,i32)→i32│   │    │ uses Type[0] │
   └─────────────┘   │    └──────────────┘
                     │
                     │    ┌──────────────┐
                     │    │ Function[2]  │
                     └────│ uses Type[0] │
                          └──────────────┘
   ┌─────────────┐
   │ Type[1]:    │         ┌──────────────┐
   │ (i32)→i32   │─────────│ Function[1]  │
   └─────────────┘         │ uses Type[1] │
                           └──────────────┘

PARSED RESULT:
══════════════
module.Functions = [0, 1, 0]
                    │  │  │
                    │  │  └─ Function #2 uses Type #0
                    │  └──── Function #1 uses Type #1
                    └─────── Function #0 uses Type #0
```

---

## Export Section (ID=7) - Visual Breakdown

### Example: Two Exports (Function + Memory)

```
BYTE STREAM:
════════════
Position: 0    1    2    3    4    5    6    7    8    9    10   11   12   13
          ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
        ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
  HEX:  │ 07 │ 0C │ 02 │ 03 │ 61 │ 64 │ 64 │ 00 │ 00 │ 06 │ 6D │ 65 │ 6D │... │
        └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
          │    │    │    │    │    │    │    │    │    │    │    │    │
          │    │    │    │    │    │    │    │    │    │    │    │    │
   ID=7 ──┘    │    │    │    │    │    │    │    │    │    │    │    │
   (Export)    │    │    │    │    │    │    │    │    │    │    │    │
               │    │    │    │    │    │    │    │    │    │    │    │
   Size=12 ────┘    │    │    │    │    │    │    │    │    │    │    │
   bytes            │    │    │    │    │    │    │    │    │    │    │
                    │    │    │    │    │    │    │    │    │    │    │
   Count=2 ─────────┘    │    │    │    │    │    │    │    │    │    │
   exports               │    │    │    │    │    │    │    │    │    │
                         │    │    │    │    │    │    │    │    │    │
   ┌────────────────────┘    │    │    │    │    │    │    │    │    │
   │ EXPORT 0                │    │    │    │    │    │    │    │    │
   │ NameLen=3 ──────────────┘    │    │    │    │    │    │    │    │
   │ Name[0]='a' (0x61) ───────────┘    │    │    │    │    │    │    │
   │ Name[1]='d' (0x64) ────────────────┘    │    │    │    │    │    │
   │ Name[2]='d' (0x64) ─────────────────────┘    │    │    │    │    │
   │ Kind=0x00 (func) ─────────────────────────────┘    │    │    │    │
   │ Index=0 ───────────────────────────────────────────┘    │    │    │
   └──────────────────────────────────────────────────────────┘    │    │
                                                                    │    │
   ┌────────────────────────────────────────────────────────────────┘    │
   │ EXPORT 1                                                             │
   │ NameLen=6 ────────────────────────────────────────────────────────────┘
   │ Name="memory" (0x6D 0x65 0x6D 0x6F 0x72 0x79)
   │ Kind=0x02 (memory)
   │ Index=0
   └──────────────────────────────────────────────────────────────────────


ASCII VIEW OF NAMES:
════════════════════
Bytes: 61 64 64  →  'a' 'd' 'd'  →  "add"
Bytes: 6D 65 6D 6F 72 79  →  'm' 'e' 'm' 'o' 'r' 'y'  →  "memory"


PARSED RESULT:
══════════════
┌─────────────────────────────────┐
│ module.Exports[0]               │
│ ┌─────────────────────────────┐ │
│ │ Name:  "add"                │ │
│ │ Kind:  ExportKindFunc (0)   │ │
│ │ Index: 0                    │ │
│ │                             │ │
│ │ → Exports Function #0       │ │
│ │   with name "add"           │ │
│ └─────────────────────────────┘ │
└─────────────────────────────────┘

┌─────────────────────────────────┐
│ module.Exports[1]               │
│ ┌─────────────────────────────┐ │
│ │ Name:  "memory"             │ │
│ │ Kind:  ExportKindMem (2)    │ │
│ │ Index: 0                    │ │
│ │                             │ │
│ │ → Exports Memory #0         │ │
│ │   with name "memory"        │ │
│ └─────────────────────────────┘ │
└─────────────────────────────────┘
```

### Export Kind Reference:

```
┌──────────┬─────────────┬────────────────────────┐
│   Hex    │    Kind     │     What's Exported    │
├──────────┼─────────────┼────────────────────────┤
│   0x00   │    func     │  A function            │
│   0x01   │    table    │  A function table      │
│   0x02   │    mem      │  Linear memory         │
│   0x03   │    global   │  Global variable       │
└──────────┴─────────────┴────────────────────────┘
```

---

## Code Section (ID=10) - Visual Breakdown

### Example: Simple Add Function

```
BYTE STREAM:
════════════
Position: 0    1    2    3    4    5    6    7    8    9    10   11
          ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
        ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
  HEX:  │ 0A │ 09 │ 01 │ 07 │ 00 │ 20 │ 00 │ 20 │ 01 │ 6A │ 0B │    │
        └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
          │    │    │    │    │    │    │    │    │    │    │
          │    │    │    │    │    │    │    │    │    │    │
   ID=10 ─┘    │    │    │    │    │    │    │    │    │    │
   (Code)      │    │    │    │    │    │    │    │    │    │
               │    │    │    │    │    │    │    │    │    │
   Size=9 ─────┘    │    │    │    │    │    │    │    │    │
   bytes            │    │    │    │    │    │    │    │    │
                    │    │    │    │    │    │    │    │    │
   Count=1 ─────────┘    │    │    │    │    │    │    │    │
   function              │    │    │    │    │    │    │    │
                         │    │    │    │    │    │    │    │
   ┌────────────────────┘    │    │    │    │    │    │    │
   │ CODE BODY 0             │    │    │    │    │    │    │
   │ BodySize=7 ─────────────┘    │    │    │    │    │    │
   │ LocalGroups=0 ────────────────┘    │    │    │    │    │
   │ (no local variables)                │    │    │    │    │
   │                                     │    │    │    │    │
   │ INSTRUCTIONS:                       │    │    │    │    │
   │ 0x20 (local.get) ────────────────────┘    │    │    │    │
   │   param: 0x00 (index 0) ──────────────────┘    │    │    │
   │ 0x20 (local.get) ───────────────────────────────┘    │    │
   │   param: 0x01 (index 1) ────────────────────────────┘    │
   │ 0x6A (i32.add) ──────────────────────────────────────────┘
   │ 0x0B (end) ───────────────────────────────────────────────┘
   └──────────────────────────────────────────────────────────


INSTRUCTION BREAKDOWN:
══════════════════════
┌─────────────────────────────────────────────────────────┐
│  INSTRUCTION FLOW (Stack-Based Execution)               │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  Stack: []                                                │
│  ┌──────────────────────┐                                │
│  │ 0x20 0x00            │  local.get 0                   │
│  │ (get parameter 0)    │  Push first param onto stack   │
│  └──────────────────────┘                                │
│  Stack: [param0]                                          │
│                                                           │
│  ┌──────────────────────┐                                │
│  │ 0x20 0x01            │  local.get 1                   │
│  │ (get parameter 1)    │  Push second param onto stack  │
│  └──────────────────────┘                                │
│  Stack: [param0, param1]                                  │
│                                                           │
│  ┌──────────────────────┐                                │
│  │ 0x6A                 │  i32.add                       │
│  │ (add)                │  Pop 2, add them, push result  │
│  └──────────────────────┘                                │
│  Stack: [param0 + param1]                                 │
│                                                           │
│  ┌──────────────────────┐                                │
│  │ 0x0B                 │  end                           │
│  │ (end/return)         │  Return top of stack           │
│  └──────────────────────┘                                │
│  Return: [param0 + param1]                                │
│                                                           │
└─────────────────────────────────────────────────────────┘


EXAMPLE EXECUTION:
══════════════════
If we call this function with add(5, 3):

Step 1: local.get 0  →  Push 5          Stack: [5]
Step 2: local.get 1  →  Push 3          Stack: [5, 3]
Step 3: i32.add      →  Pop 5,3         Stack: []
                        Add them
                        Push 8          Stack: [8]
Step 4: end          →  Return 8

Result: 8 ✓


PARSED RESULT:
══════════════
┌─────────────────────────────────────┐
│ module.Codes[0]                     │
│ ┌─────────────────────────────────┐ │
│ │ Locals: []                      │ │
│ │ Body:   [0x20, 0x00, 0x20,     │ │
│ │          0x01, 0x6A, 0x0B]     │ │
│ │                                 │ │
│ │ → This is ready for the        │ │
│ │   interpreter to execute!      │ │
│ └─────────────────────────────────┘ │
└─────────────────────────────────────┘
```

### Common Instruction Opcodes:

```
┌──────────┬─────────────────┬────────────────────────────────┐
│   Hex    │   Instruction   │         Description            │
├──────────┼─────────────────┼────────────────────────────────┤
│   0x20   │   local.get     │  Push local variable to stack  │
│   0x21   │   local.set     │  Pop stack to local variable   │
│   0x41   │   i32.const     │  Push constant i32             │
│   0x6A   │   i32.add       │  Add two i32                   │
│   0x6B   │   i32.sub       │  Subtract two i32              │
│   0x6C   │   i32.mul       │  Multiply two i32              │
│   0x10   │   call          │  Call function by index        │
│   0x0B   │   end           │  End block/function            │
└──────────┴─────────────────┴────────────────────────────────┘
```

---

## Complete Example: Simple Add Function

### Full WASM File Visualization

```
═══════════════════════════════════════════════════════════════════
                    COMPLETE add.wasm FILE
═══════════════════════════════════════════════════════════════════

BYTE POSITION:  0    1    2    3    4    5    6    7    8    9   10  ...
                ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
              ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
    SECTION:  │         HEADER (8 bytes)          │  Type Section    │
              ├────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┤
   HEX VIEW:  │ 00 │ 61 │ 73 │ 6D │ 01 │ 00 │ 00 │ 00 │ 01 │ 07 │ 01 │
              └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
      MEANS:    \0   a    s    m    Ver 1 (LE)         T  Sz  Cnt

              ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
    SECTION:  │  Type Section (cont.)      │  Function Section         │
              ├────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┤
   HEX VIEW:  │ 60 │ 02 │ 7F │ 7F │ 01 │ 7F │ 03 │ 02 │ 01 │ 00 │ 07 │
              └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
      MEANS:   FT  PC  i32 i32  RC  i32  F  Sz  Cnt TIdx  E

              ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
    SECTION:  │     Export Section          │    Code Section           │
              ├────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┤
   HEX VIEW:  │ 07 │ 01 │ 03 │ 61 │ 64 │ 64 │ 00 │ 00 │ 0A │ 09 │ 01 │
              └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
      MEANS:    E  Cnt NLen  a    d    d   Kind Idx  C  Sz  Cnt

              ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
    SECTION:  │    Code Section (function body)                  │
              ├────┬────┬────┬────┬────┬────┬────┬────┬────┬────┤
   HEX VIEW:  │ 07 │ 00 │ 20 │ 00 │ 20 │ 01 │ 6A │ 0B │         │
              └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
      MEANS:   BSz  LC  loc0     loc1     add  end

LEGEND:
  \0asm = Magic number
  Ver 1 = Version 1 (little-endian)
  T     = Type section (ID=1)
  F     = Function section (ID=3)
  E     = Export section (ID=7)
  C     = Code section (ID=10)
  Sz    = Size (LEB128)
  Cnt   = Count (LEB128)
  FT    = Function type marker (0x60)
  PC    = Parameter count
  RC    = Result count
  TIdx  = Type index
  NLen  = Name length
  Kind  = Export kind
  Idx   = Index
  BSz   = Body size
  LC    = Local count
  loc0  = local.get 0
  loc1  = local.get 1
  add   = i32.add
  end   = end marker
```

### Visual Flow from Bytes to Execution:

```
┌─────────────────────────────────────────────────────────────────┐
│                    PARSING FLOW                                  │
└─────────────────────────────────────────────────────────────────┘

STEP 1: READ HEADER
┌────────────────┐
│ 00 61 73 6D   │  →  Validate: This is WASM!
│ 01 00 00 00   │  →  Validate: Version 1
└────────────────┘

STEP 2: READ TYPE SECTION
┌────────────────┐
│ 01 07 01      │  →  Section ID=1, Size=7, Count=1
│ 60            │  →  Function type marker
│ 02 7F 7F      │  →  2 params: i32, i32
│ 01 7F         │  →  1 result: i32
└────────────────┘
         ↓
    Store in: module.Types[0] = FuncType{
                  ParamTypes: [i32, i32],
                  ResultTypes: [i32]
              }

STEP 3: READ FUNCTION SECTION
┌────────────────┐
│ 03 02 01      │  →  Section ID=3, Size=2, Count=1
│ 00            │  →  Function 0 uses Type 0
└────────────────┘
         ↓
    Store in: module.Functions[0] = 0

STEP 4: READ EXPORT SECTION
┌────────────────┐
│ 07 07 01      │  →  Section ID=7, Size=7, Count=1
│ 03 61 64 64   │  →  Name length=3, Name="add"
│ 00 00         │  →  Kind=func, Index=0
└────────────────┘
         ↓
    Store in: module.Exports[0] = Export{
                  Name: "add",
                  Kind: ExportKindFunc,
                  Index: 0
              }

STEP 5: READ CODE SECTION
┌────────────────────────┐
│ 0A 09 01              │  →  Section ID=10, Size=9, Count=1
│ 07                    │  →  Function body size=7
│ 00                    │  →  No local variables
│ 20 00 20 01 6A 0B    │  →  Instructions!
└────────────────────────┘
         ↓
    Store in: module.Codes[0] = Code{
                  Locals: [],
                  Body: [0x20, 0x00, 0x20, 0x01, 0x6A, 0x0B]
              }

STEP 6: CONSTRUCT COMPLETE MODULE
┌─────────────────────────────────────────────────────────┐
│ module = &Module{                                        │
│     Types: [                                             │
│         FuncType{ParamTypes:[i32,i32], ResultTypes:[i32]}│
│     ],                                                   │
│     Functions: [0],                                      │
│     Exports: [                                           │
│         Export{Name:"add", Kind:Func, Index:0}          │
│     ],                                                   │
│     Codes: [                                             │
│         Code{Locals:[], Body:[0x20,0x00,0x20,0x01,...]} │
│     ]                                                    │
│ }                                                        │
└─────────────────────────────────────────────────────────┘
         ↓
    READY FOR INTERPRETER! 🎉
```

---

## Memory & Data Sections

### Memory Section (ID=5):

```
BYTE STREAM:
════════════
Position: 0    1    2    3    4
          ↓    ↓    ↓    ↓    ↓
        ┌────┬────┬────┬────┬────┐
  HEX:  │ 05 │ 03 │ 01 │ 00 │ 01 │
        └────┴────┴────┴────┴────┘
          │    │    │    │    │
   ID=5 ──┘    │    │    │    │
   (Memory)    │    │    │    │
   Size=3 ─────┘    │    │    │
   Count=1 ─────────┘    │    │
   Flags=0x00 ───────────┘    │
   (no max limit)             │
   Min=1 page ─────────────────┘
   (1 page = 64KB)

VISUAL:
═══════
┌─────────────────────────────────────┐
│ LINEAR MEMORY                       │
│ ┌─────────────────────────────────┐ │
│ │  Page 0 (64KB)                  │ │
│ │  ┌───────────────────────────┐  │ │
│ │  │  Empty at start           │  │ │
│ │  │  Can grow dynamically     │  │ │
│ │  │  No maximum limit         │  │ │
│ │  └───────────────────────────┘  │ │
│ └─────────────────────────────────┘ │
└─────────────────────────────────────┘

PARSED:
module.Memory = &MemoryType{
    Min: 1,    // 1 page minimum (64KB)
    Max: nil   // No maximum limit
}
```

### Data Section (ID=11):

```
BYTE STREAM:
════════════
Position: 0    1    2    3    4    5    6    7    8    9   10   11   12   13
          ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
        ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
  HEX:  │ 0B │ 0C │ 01 │ 00 │ 41 │ 00 │ 0B │ 05 │ 48 │ 65 │ 6C │ 6C │ 6F │... │
        └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
          │    │    │    │    │    │    │    │    │    │    │    │    │
   ID=11 ─┘    │    │    │    │    │    │    │    │    │    │    │    │
   (Data)      │    │    │    │    │    │    │    │    │    │    │    │
   Size=12 ────┘    │    │    │    │    │    │    │    │    │    │    │
   Count=1 ─────────┘    │    │    │    │    │    │    │    │    │    │
   MemIdx=0 ─────────────┘    │    │    │    │    │    │    │    │    │
   OffsetExpr: ────────────────┴────┴────┘    │    │    │    │    │    │
     i32.const 0 (0x41 0x00)                  │    │    │    │    │    │
     end (0x0B)                                │    │    │    │    │    │
   DataSize=5 ────────────────────────────────┘    │    │    │    │    │
   Data="Hello" ─────────────────────────────────────┴────┴────┴────┴────┘
     (0x48='H', 0x65='e', 0x6C='l', 0x6C='l', 0x6F='o')

VISUAL MEMORY LAYOUT:
═════════════════════
After loading this data segment:

Memory Address:  0    1    2    3    4    5    6    7   ...
                 ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
              ┌────┬────┬────┬────┬────┬────┬────┬────┬─────
  Contents:   │ H  │ e  │ l  │ l  │ o  │ 00 │ 00 │ 00 │ ...
              └────┴────┴────┴────┴────┴────┴────┴────┴─────
  Hex:        │ 48 │ 65 │ 6C │ 6C │ 6F │ 00 │ 00 │ 00 │ ...
              └────┴────┴────┴────┴────┴────┴────┴────┴─────
                ↑────────────┬──────────┘
                │            │
           Offset=0    "Hello" (5 bytes)

PARSED:
module.Data[0] = DataSegment{
    MemoryIndex: 0,
    OffsetExpr: [0x41, 0x00, 0x0B],  // i32.const 0; end
    Data: [0x48, 0x65, 0x6C, 0x6C, 0x6F]  // "Hello"
}
```

---

## Import & Global Sections

### Import Section (ID=2):

```
BYTE STREAM:
════════════
Position: 0    1    2    3    4    5    6    7    8    9   10   11   12   13   14
          ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
        ┌────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┬────┐
  HEX:  │ 02 │ 0D │ 01 │ 03 │ 65 │ 6E │ 76 │ 03 │ 6C │ 6F │ 67 │ 00 │ 00 │... │... │
        └────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┴────┘
          │    │    │    │    │    │    │    │    │    │    │    │    │
   ID=2 ──┘    │    │    │    │    │    │    │    │    │    │    │    │
   (Import)    │    │    │    │    │    │    │    │    │    │    │    │
   Size=13 ────┘    │    │    │    │    │    │    │    │    │    │    │
   Count=1 ─────────┘    │    │    │    │    │    │    │    │    │    │
   ModuleNameLen=3 ───────┘    │    │    │    │    │    │    │    │    │
   ModuleName="env" ────────────┴────┴────┘    │    │    │    │    │    │
     (0x65='e', 0x6E='n', 0x76='v')            │    │    │    │    │    │
   FieldNameLen=3 ─────────────────────────────┘    │    │    │    │    │
   FieldName="log" ──────────────────────────────────┴────┴────┘    │    │
     (0x6C='l', 0x6F='o', 0x67='g')                                 │    │
   Kind=0x00 (function) ────────────────────────────────────────────┘    │
   TypeIndex=0 ───────────────────────────────────────────────────────────┘

VISUAL LINKAGE:
═══════════════
┌─────────────────────────────────┐
│ EXTERNAL (JavaScript/Host)      │
│ ┌─────────────────────────────┐ │
│ │ Module: "env"               │ │
│ │ Function: "log"             │ │
│ │ (provided by host)          │ │
│ └─────────────────────────────┘ │
└─────────────────────────────────┘
                ↓
        ┌──────────────┐
        │ Import as:   │
        │ Function #0  │
        │ Type: Type[0]│
        └──────────────┘

PARSED:
module.Imports[0] = Import{
    Module: "env",
    Name: "log",
    Desc: ImportDesc{
        Kind: 0x00,  // function
        Index: 0     // uses Type[0]
    }
}

USAGE IN CODE:
When WASM code executes "call 0", it calls the imported "env.log" function!
```

### Global Section (ID=6):

```
BYTE STREAM:
════════════
Position: 0    1    2    3    4    5    6    7
          ↓    ↓    ↓    ↓    ↓    ↓    ↓    ↓
        ┌────┬────┬────┬────┬────┬────┬────┬────┐
  HEX:  │ 06 │ 06 │ 01 │ 7F │ 01 │ 41 │ 2A │ 0B │
        └────┴────┴────┴────┴────┴────┴────┴────┘
          │    │    │    │    │    │    │    │
   ID=6 ──┘    │    │    │    │    │    │    │
   (Global)    │    │    │    │    │    │    │
   Size=6 ─────┘    │    │    │    │    │    │
   Count=1 ─────────┘    │    │    │    │    │
   ValueType=0x7F (i32) ──┘    │    │    │    │
   Mutable=0x01 (true) ─────────┘    │    │    │
   InitExpr: ────────────────────────┴────┴────┘
     i32.const 42 (0x41 0x2A)
     end (0x0B)

VISUAL:
═══════
┌─────────────────────────────────┐
│ GLOBAL VARIABLE                 │
│ ┌─────────────────────────────┐ │
│ │ Type: i32                   │ │
│ │ Mutable: Yes                │ │
│ │ Initial Value: 42           │ │
│ │                             │ │
│ │ Can be read/written by:     │ │
│ │ - global.get <idx>          │ │
│ │ - global.set <idx>          │ │
│ └─────────────────────────────┘ │
└─────────────────────────────────┘

PARSED:
module.Globals[0] = Global{
    Type: ValueTypeI32,
    Mutable: true,
    InitExpr: [0x41, 0x2A, 0x0B]  // i32.const 42; end
}

INITIALIZATION:
When module loads:
  globals[0] = 42  (executes init expression)
```

---

## Full Parsing Flow Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                    COMPLETE PARSING FLOW                             │
└─────────────────────────────────────────────────────────────────────┘

                            ┌──────────────┐
                            │ WASM Binary  │
                            │ File (.wasm) │
                            └──────┬───────┘
                                   │
                                   ↓
                    ┌──────────────────────────┐
                    │ Read File into []byte    │
                    └──────────┬───────────────┘
                               │
                               ↓
            ╔══════════════════════════════════════╗
            ║  STEP 1: VALIDATE HEADER (8 bytes)  ║
            ╚══════════════════════════════════════╝
                               │
                ┌──────────────┼──────────────┐
                │              │              │
                ↓              ↓              ↓
         ┌────────────┐ ┌────────────┐ ┌─────────────┐
         │ Magic OK?  │ │ Version OK?│ │ Create      │
         │ \0asm      │ │ = 1        │ │ Module{}    │
         └─────┬──────┘ └─────┬──────┘ └──────┬──────┘
               │              │               │
               └──────┬───────┘               │
                      │                       │
                      ↓                       │
               ┌─────────────┐                │
               │ Valid WASM? │                │
               └──────┬──────┘                │
                 YES  │  NO                   │
                      │  └──→ ERROR           │
                      ↓                       │
                      └───────────────────────┘
                                   │
                                   ↓
            ╔══════════════════════════════════════╗
            ║  STEP 2: PARSE SECTIONS (loop)      ║
            ╚══════════════════════════════════════╝
                                   │
                    ┌──────────────┴──────────────┐
                    │                             │
                    ↓                             ↓
            ┌───────────────┐           ┌─────────────────┐
            │ Read Section  │           │ More sections?  │←──┐
            │ ID (1 byte)   │           └────────┬────────┘   │
            └───────┬───────┘                NO  │  YES       │
                    │                            │            │
                    ↓                            │            │
            ┌───────────────┐                    ↓            │
            │ Read Section  │              ┌──────────┐       │
            │ Size (LEB128) │              │   DONE   │       │
            └───────┬───────┘              └──────────┘       │
                    │                                         │
                    ↓                                         │
            ┌────────────────┐                                │
            │ Read Payload   │                                │
            │ (Size bytes)   │                                │
            └────────┬───────┘                                │
                     │                                        │
                     ↓                                        │
            ╔═══════════════════╗                             │
            ║  DISPATCH PARSER  ║                             │
            ╚═══════════════════╝                             │
                     │                                        │
      ┌──────────────┼──────────────┬──────────────┬─────────┴─────┐
      │              │              │              │               │
      ↓              ↓              ↓              ↓               ↓
┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────┐
│  Type    │  │ Function │  │  Export  │  │   Code   │  │  Import      │
│ Section  │  │ Section  │  │ Section  │  │ Section  │  │  Memory      │
│ Parser   │  │ Parser   │  │ Parser   │  │ Parser   │  │  Global, ... │
└────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘  └──────┬───────┘
     │             │             │             │               │
     ↓             ↓             ↓             ↓               ↓
┌─────────┐  ┌──────────┐  ┌──────────┐  ┌────────┐  ┌─────────────┐
│ Parse   │  │ Parse    │  │ Parse    │  │ Parse  │  │ Parse       │
│ count,  │  │ count,   │  │ count,   │  │ count, │  │ respective  │
│ types   │  │ indices  │  │ names,   │  │ locals,│  │ section     │
│         │  │          │  │ kinds    │  │ code   │  │ data        │
└────┬────┘  └────┬─────┘  └────┬─────┘  └───┬────┘  └──────┬──────┘
     │            │             │            │              │
     ↓            ↓             ↓            ↓              ↓
┌─────────────────────────────────────────────────────────────────┐
│             POPULATE MODULE STRUCT FIELDS                        │
├─────────────────────────────────────────────────────────────────┤
│  module.Types[]      ← Type section                              │
│  module.Functions[]  ← Function section                          │
│  module.Exports[]    ← Export section                            │
│  module.Codes[]      ← Code section                              │
│  module.Imports[]    ← Import section                            │
│  module.Memory       ← Memory section                            │
│  module.Globals[]    ← Global section                            │
│  ... etc ...                                                     │
└─────────────────────┬───────────────────────────────────────────┘
                      │
                      └──────────────────────────────────────────┐
                                                                 │
                                   ↓                             │
            ╔══════════════════════════════════════╗             │
            ║  STEP 3: RETURN COMPLETE MODULE     ║             │
            ╚══════════════════════════════════════╝             │
                                   │                             │
                                   ↓                             │
                    ┌──────────────────────────┐                 │
                    │ Fully Populated Module:  │                 │
                    │  ✓ Types                │                 │
                    │  ✓ Functions            │                 │
                    │  ✓ Exports              │                 │
                    │  ✓ Codes (bytecode!)    │                 │
                    │  ✓ All other sections   │                 │
                    └──────────┬───────────────┘                 │
                               │                                 │
                               ↓                                 │
                    ┌──────────────────────┐                     │
                    │  READY FOR           │                     │
                    │  INTERPRETER!        │                     │
                    └──────────────────────┘                     │
                               │                                 │
                               ↓                                 │
                    ╔═══════════════════════╗                    │
                    ║  CAN NOW EXECUTE      ║                    │
                    ║  WASM CODE!           ║                    │
                    ╚═══════════════════════╝                    │
```

---

## Summary: Byte-to-Execution Journey

```
┌───────────────────────────────────────────────────────────────────────┐
│                    THE COMPLETE JOURNEY                                │
├───────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  INPUT:  Raw bytes                                                     │
│          00 61 73 6D 01 00 00 00 01 07 01 60 02 7F ...                │
│          (meaningless to humans)                                       │
│                                                                         │
│          ↓                                                              │
│                                                                         │
│  PARSER: Reads structure, extracts content                             │
│          - Validates header (\0asm, version 1)                        │
│          - Identifies sections (Type, Function, Export, Code, ...)    │
│          - Parses each section's payload                              │
│          - Extracts actual data (signatures, names, bytecode)         │
│                                                                         │
│          ↓                                                              │
│                                                                         │
│  OUTPUT: Complete Module struct                                        │
│          Types:     [FuncType{ParamTypes:[i32,i32], ...}]             │
│          Functions: [0]                                                │
│          Exports:   [Export{Name:"add", Kind:Func, ...}]              │
│          Codes:     [Code{Body:[0x20, 0x00, 0x20, 0x01, ...]}]        │
│          (fully populated, ready to use!)                             │
│                                                                         │
│          ↓                                                              │
│                                                                         │
│  INTERPRETER: Executes the bytecode                                    │
│          - Creates stack machine                                       │
│          - Executes instructions one by one                            │
│          - Returns results                                             │
│                                                                         │
│          Example: add(5, 3)                                            │
│          0x20 0x00 → Push 5                                            │
│          0x20 0x01 → Push 3                                            │
│          0x6A      → Add them (5 + 3 = 8)                             │
│          0x0B      → Return 8                                          │
│                                                                         │
│  RESULT: 8 ✓                                                           │
│                                                                         │
└───────────────────────────────────────────────────────────────────────┘
```

---

## Key Takeaways

1. **Every WASM file has the same structure**: Header → Sections
2. **Every section follows the same pattern**: ID → Size → Count → Items
3. **LEB128 saves space**: Small numbers = 1 byte, large numbers = more bytes
4. **Parser extracts EVERYTHING**: Not just structure, but actual content!
5. **The Code section is GOLD**: Contains the actual executable bytecode
6. **Module struct is complete**: Ready for an interpreter to execute

**You now understand WASM at the byte level!** 🎉
