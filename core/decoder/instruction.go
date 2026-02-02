package decoder

// Instruction represents a decoded WASM instruction
type Instruction struct {
	Opcode     byte      // Raw opcode byte (0x20, 0x41, etc.)
	Name       string    // Human-readable name ("local.get", "i32.const")
	Immediate  Immediate // Type-safe immediate value
	ByteOffset int       // Position in original bytecode
	ByteSize   int       // Total bytes consumed (opcode + immediates)
}

// Immediate is an interface for type-safe immediate handling
// All immediate types must implement this marker method
type Immediate interface {
	immediate() // Marker method
}

// NoImmediate represents instructions with no immediate values
// Used by: i32.add, i32.sub, i32.mul, end, drop, select, etc.
type NoImmediate struct{}

func (NoImmediate) immediate() {}

// IndexImmediate represents a single index immediate
// Used by: local.get, local.set, global.get, global.set, call, br, br_if, etc.
type IndexImmediate struct {
	Index uint32
}

func (IndexImmediate) immediate() {}

// I32Immediate represents a signed 32-bit integer constant
// Used by: i32.const
type I32Immediate struct {
	Value int32 // Signed value (encoded as signed LEB128)
}

func (I32Immediate) immediate() {}

// I64Immediate represents a signed 64-bit integer constant
// Used by: i64.const
type I64Immediate struct {
	Value int64 // Signed value (encoded as signed LEB128)
}

func (I64Immediate) immediate() {}

// F32Immediate represents a 32-bit floating point constant
// Used by: f32.const
type F32Immediate struct {
	Value float32 // IEEE 754 single-precision float
}

func (F32Immediate) immediate() {}

// F64Immediate represents a 64-bit floating point constant
// Used by: f64.const
type F64Immediate struct {
	Value float64 // IEEE 754 double-precision float
}

func (F64Immediate) immediate() {}

// MemArg represents memory access parameters
// Used by: all load/store instructions (i32.load, i64.store, etc.)
type MemArg struct {
	Align  uint32 // Alignment hint (power of 2 exponent: 2^Align)
	Offset uint32 // Memory offset in bytes
}

func (MemArg) immediate() {}

// BlockTypeImmediate represents a block type signature
// Used by: block, loop, if
type BlockTypeImmediate struct {
	Type int64 // Block result type (-64=void, -1=i32, -2=i64, -3=f32, -4=f64, >=0=type_index)
}

func (BlockTypeImmediate) immediate() {}

// BrTableImmediate represents a branch table for switch-like constructs
// Used by: br_table
type BrTableImmediate struct {
	Labels       []uint32 // Branch target label depths
	DefaultLabel uint32   // Default branch target (for out-of-bounds indices)
}

func (BrTableImmediate) immediate() {}

// CallIndirectImmediate represents an indirect function call
// Used by: call_indirect
type CallIndirectImmediate struct {
	TypeIndex  uint32 // Index into type section
	TableIndex uint32 // Index into table (always 0 in WASM 1.0)
}

func (CallIndirectImmediate) immediate() {}
