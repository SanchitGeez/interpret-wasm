package decoder

// OpcodeCategory represents the category of an instruction
type OpcodeCategory byte

const (
	CategoryControl    OpcodeCategory = iota // Control flow instructions
	CategoryConstant                         // Constant value instructions
	CategoryVariable                         // Variable access instructions
	CategoryMemory                           // Memory access instructions
	CategoryNumeric                          // Numeric operations
	CategoryConversion                       // Type conversion instructions
	CategoryParametric                       // Parametric instructions (drop, select)
)

// ImmediateType represents the type of immediate value an instruction takes
type ImmediateType byte

const (
	ImmNone         ImmediateType = iota // No immediate
	ImmIndex                             // Single index (local, global, func, etc.)
	ImmI32                               // Signed 32-bit integer
	ImmI64                               // Signed 64-bit integer
	ImmF32                               // 32-bit float
	ImmF64                               // 64-bit float
	ImmMemArg                            // Memory argument (align + offset)
	ImmBlockType                         // Block type signature
	ImmBrTable                           // Branch table
	ImmCallIndirect                      // Call indirect (type index + table index)
)

// OpcodeInfo contains metadata about an instruction opcode
type OpcodeInfo struct {
	Opcode   byte           // The opcode byte
	Name     string         // Human-readable instruction name
	Category OpcodeCategory // Instruction category
	ImmType  ImmediateType  // Type of immediate value
}

// opcodeTable is a map-based lookup table for O(1) opcode metadata retrieval
var opcodeTable = map[byte]OpcodeInfo{
	// ====================================================================
	// CONTROL FLOW INSTRUCTIONS (0x00-0x11)
	// ====================================================================

	0x00: {0x00, "unreachable", CategoryControl, ImmNone},
	0x01: {0x01, "nop", CategoryControl, ImmNone},
	0x02: {0x02, "block", CategoryControl, ImmBlockType},
	0x03: {0x03, "loop", CategoryControl, ImmBlockType},
	0x04: {0x04, "if", CategoryControl, ImmBlockType},
	0x05: {0x05, "else", CategoryControl, ImmNone},
	0x0B: {0x0B, "end", CategoryControl, ImmNone},
	0x0C: {0x0C, "br", CategoryControl, ImmIndex},
	0x0D: {0x0D, "br_if", CategoryControl, ImmIndex},
	0x0E: {0x0E, "br_table", CategoryControl, ImmBrTable},
	0x0F: {0x0F, "return", CategoryControl, ImmNone},
	0x10: {0x10, "call", CategoryControl, ImmIndex},
	0x11: {0x11, "call_indirect", CategoryControl, ImmCallIndirect},

	// ====================================================================
	// PARAMETRIC INSTRUCTIONS (0x1A-0x1B)
	// ====================================================================

	0x1A: {0x1A, "drop", CategoryParametric, ImmNone},
	0x1B: {0x1B, "select", CategoryParametric, ImmNone},

	// ====================================================================
	// VARIABLE ACCESS INSTRUCTIONS (0x20-0x24)
	// ====================================================================

	0x20: {0x20, "local.get", CategoryVariable, ImmIndex},
	0x21: {0x21, "local.set", CategoryVariable, ImmIndex},
	0x22: {0x22, "local.tee", CategoryVariable, ImmIndex},
	0x23: {0x23, "global.get", CategoryVariable, ImmIndex},
	0x24: {0x24, "global.set", CategoryVariable, ImmIndex},

	// ====================================================================
	// MEMORY INSTRUCTIONS (0x28-0x40)
	// ====================================================================

	// i32 memory operations
	0x28: {0x28, "i32.load", CategoryMemory, ImmMemArg},
	0x29: {0x29, "i64.load", CategoryMemory, ImmMemArg},
	0x2A: {0x2A, "f32.load", CategoryMemory, ImmMemArg},
	0x2B: {0x2B, "f64.load", CategoryMemory, ImmMemArg},

	// i32 partial loads (8-bit and 16-bit)
	0x2C: {0x2C, "i32.load8_s", CategoryMemory, ImmMemArg},
	0x2D: {0x2D, "i32.load8_u", CategoryMemory, ImmMemArg},
	0x2E: {0x2E, "i32.load16_s", CategoryMemory, ImmMemArg},
	0x2F: {0x2F, "i32.load16_u", CategoryMemory, ImmMemArg},

	// i64 partial loads (8-bit, 16-bit, and 32-bit)
	0x30: {0x30, "i64.load8_s", CategoryMemory, ImmMemArg},
	0x31: {0x31, "i64.load8_u", CategoryMemory, ImmMemArg},
	0x32: {0x32, "i64.load16_s", CategoryMemory, ImmMemArg},
	0x33: {0x33, "i64.load16_u", CategoryMemory, ImmMemArg},
	0x34: {0x34, "i64.load32_s", CategoryMemory, ImmMemArg},
	0x35: {0x35, "i64.load32_u", CategoryMemory, ImmMemArg},

	// Store operations
	0x36: {0x36, "i32.store", CategoryMemory, ImmMemArg},
	0x37: {0x37, "i64.store", CategoryMemory, ImmMemArg},
	0x38: {0x38, "f32.store", CategoryMemory, ImmMemArg},
	0x39: {0x39, "f64.store", CategoryMemory, ImmMemArg},

	// Partial stores
	0x3A: {0x3A, "i32.store8", CategoryMemory, ImmMemArg},
	0x3B: {0x3B, "i32.store16", CategoryMemory, ImmMemArg},
	0x3C: {0x3C, "i64.store8", CategoryMemory, ImmMemArg},
	0x3D: {0x3D, "i64.store16", CategoryMemory, ImmMemArg},
	0x3E: {0x3E, "i64.store32", CategoryMemory, ImmMemArg},

	// Memory size operations
	0x3F: {0x3F, "memory.size", CategoryMemory, ImmIndex},
	0x40: {0x40, "memory.grow", CategoryMemory, ImmIndex},

	// ====================================================================
	// CONSTANT INSTRUCTIONS (0x41-0x44)
	// ====================================================================

	0x41: {0x41, "i32.const", CategoryConstant, ImmI32},
	0x42: {0x42, "i64.const", CategoryConstant, ImmI64},
	0x43: {0x43, "f32.const", CategoryConstant, ImmF32},
	0x44: {0x44, "f64.const", CategoryConstant, ImmF64},

	// ====================================================================
	// i32 COMPARISON OPERATIONS (0x45-0x4F)
	// ====================================================================

	0x45: {0x45, "i32.eqz", CategoryNumeric, ImmNone},
	0x46: {0x46, "i32.eq", CategoryNumeric, ImmNone},
	0x47: {0x47, "i32.ne", CategoryNumeric, ImmNone},
	0x48: {0x48, "i32.lt_s", CategoryNumeric, ImmNone},
	0x49: {0x49, "i32.lt_u", CategoryNumeric, ImmNone},
	0x4A: {0x4A, "i32.gt_s", CategoryNumeric, ImmNone},
	0x4B: {0x4B, "i32.gt_u", CategoryNumeric, ImmNone},
	0x4C: {0x4C, "i32.le_s", CategoryNumeric, ImmNone},
	0x4D: {0x4D, "i32.le_u", CategoryNumeric, ImmNone},
	0x4E: {0x4E, "i32.ge_s", CategoryNumeric, ImmNone},
	0x4F: {0x4F, "i32.ge_u", CategoryNumeric, ImmNone},

	// ====================================================================
	// i64 COMPARISON OPERATIONS (0x50-0x5A)
	// ====================================================================

	0x50: {0x50, "i64.eqz", CategoryNumeric, ImmNone},
	0x51: {0x51, "i64.eq", CategoryNumeric, ImmNone},
	0x52: {0x52, "i64.ne", CategoryNumeric, ImmNone},
	0x53: {0x53, "i64.lt_s", CategoryNumeric, ImmNone},
	0x54: {0x54, "i64.lt_u", CategoryNumeric, ImmNone},
	0x55: {0x55, "i64.gt_s", CategoryNumeric, ImmNone},
	0x56: {0x56, "i64.gt_u", CategoryNumeric, ImmNone},
	0x57: {0x57, "i64.le_s", CategoryNumeric, ImmNone},
	0x58: {0x58, "i64.le_u", CategoryNumeric, ImmNone},
	0x59: {0x59, "i64.ge_s", CategoryNumeric, ImmNone},
	0x5A: {0x5A, "i64.ge_u", CategoryNumeric, ImmNone},

	// ====================================================================
	// f32 COMPARISON OPERATIONS (0x5B-0x60)
	// ====================================================================

	0x5B: {0x5B, "f32.eq", CategoryNumeric, ImmNone},
	0x5C: {0x5C, "f32.ne", CategoryNumeric, ImmNone},
	0x5D: {0x5D, "f32.lt", CategoryNumeric, ImmNone},
	0x5E: {0x5E, "f32.gt", CategoryNumeric, ImmNone},
	0x5F: {0x5F, "f32.le", CategoryNumeric, ImmNone},
	0x60: {0x60, "f32.ge", CategoryNumeric, ImmNone},

	// ====================================================================
	// f64 COMPARISON OPERATIONS (0x61-0x66)
	// ====================================================================

	0x61: {0x61, "f64.eq", CategoryNumeric, ImmNone},
	0x62: {0x62, "f64.ne", CategoryNumeric, ImmNone},
	0x63: {0x63, "f64.lt", CategoryNumeric, ImmNone},
	0x64: {0x64, "f64.gt", CategoryNumeric, ImmNone},
	0x65: {0x65, "f64.le", CategoryNumeric, ImmNone},
	0x66: {0x66, "f64.ge", CategoryNumeric, ImmNone},

	// ====================================================================
	// i32 NUMERIC OPERATIONS (0x67-0x78)
	// ====================================================================

	0x67: {0x67, "i32.clz", CategoryNumeric, ImmNone},
	0x68: {0x68, "i32.ctz", CategoryNumeric, ImmNone},
	0x69: {0x69, "i32.popcnt", CategoryNumeric, ImmNone},
	0x6A: {0x6A, "i32.add", CategoryNumeric, ImmNone},
	0x6B: {0x6B, "i32.sub", CategoryNumeric, ImmNone},
	0x6C: {0x6C, "i32.mul", CategoryNumeric, ImmNone},
	0x6D: {0x6D, "i32.div_s", CategoryNumeric, ImmNone},
	0x6E: {0x6E, "i32.div_u", CategoryNumeric, ImmNone},
	0x6F: {0x6F, "i32.rem_s", CategoryNumeric, ImmNone},
	0x70: {0x70, "i32.rem_u", CategoryNumeric, ImmNone},
	0x71: {0x71, "i32.and", CategoryNumeric, ImmNone},
	0x72: {0x72, "i32.or", CategoryNumeric, ImmNone},
	0x73: {0x73, "i32.xor", CategoryNumeric, ImmNone},
	0x74: {0x74, "i32.shl", CategoryNumeric, ImmNone},
	0x75: {0x75, "i32.shr_s", CategoryNumeric, ImmNone},
	0x76: {0x76, "i32.shr_u", CategoryNumeric, ImmNone},
	0x77: {0x77, "i32.rotl", CategoryNumeric, ImmNone},
	0x78: {0x78, "i32.rotr", CategoryNumeric, ImmNone},

	// ====================================================================
	// i64 NUMERIC OPERATIONS (0x79-0x8A)
	// ====================================================================

	0x79: {0x79, "i64.clz", CategoryNumeric, ImmNone},
	0x7A: {0x7A, "i64.ctz", CategoryNumeric, ImmNone},
	0x7B: {0x7B, "i64.popcnt", CategoryNumeric, ImmNone},
	0x7C: {0x7C, "i64.add", CategoryNumeric, ImmNone},
	0x7D: {0x7D, "i64.sub", CategoryNumeric, ImmNone},
	0x7E: {0x7E, "i64.mul", CategoryNumeric, ImmNone},
	0x7F: {0x7F, "i64.div_s", CategoryNumeric, ImmNone},
	0x80: {0x80, "i64.div_u", CategoryNumeric, ImmNone},
	0x81: {0x81, "i64.rem_s", CategoryNumeric, ImmNone},
	0x82: {0x82, "i64.rem_u", CategoryNumeric, ImmNone},
	0x83: {0x83, "i64.and", CategoryNumeric, ImmNone},
	0x84: {0x84, "i64.or", CategoryNumeric, ImmNone},
	0x85: {0x85, "i64.xor", CategoryNumeric, ImmNone},
	0x86: {0x86, "i64.shl", CategoryNumeric, ImmNone},
	0x87: {0x87, "i64.shr_s", CategoryNumeric, ImmNone},
	0x88: {0x88, "i64.shr_u", CategoryNumeric, ImmNone},
	0x89: {0x89, "i64.rotl", CategoryNumeric, ImmNone},
	0x8A: {0x8A, "i64.rotr", CategoryNumeric, ImmNone},

	// ====================================================================
	// f32 NUMERIC OPERATIONS (0x8B-0x98)
	// ====================================================================

	0x8B: {0x8B, "f32.abs", CategoryNumeric, ImmNone},
	0x8C: {0x8C, "f32.neg", CategoryNumeric, ImmNone},
	0x8D: {0x8D, "f32.ceil", CategoryNumeric, ImmNone},
	0x8E: {0x8E, "f32.floor", CategoryNumeric, ImmNone},
	0x8F: {0x8F, "f32.trunc", CategoryNumeric, ImmNone},
	0x90: {0x90, "f32.nearest", CategoryNumeric, ImmNone},
	0x91: {0x91, "f32.sqrt", CategoryNumeric, ImmNone},
	0x92: {0x92, "f32.add", CategoryNumeric, ImmNone},
	0x93: {0x93, "f32.sub", CategoryNumeric, ImmNone},
	0x94: {0x94, "f32.mul", CategoryNumeric, ImmNone},
	0x95: {0x95, "f32.div", CategoryNumeric, ImmNone},
	0x96: {0x96, "f32.min", CategoryNumeric, ImmNone},
	0x97: {0x97, "f32.max", CategoryNumeric, ImmNone},
	0x98: {0x98, "f32.copysign", CategoryNumeric, ImmNone},

	// ====================================================================
	// f64 NUMERIC OPERATIONS (0x99-0xA6)
	// ====================================================================

	0x99: {0x99, "f64.abs", CategoryNumeric, ImmNone},
	0x9A: {0x9A, "f64.neg", CategoryNumeric, ImmNone},
	0x9B: {0x9B, "f64.ceil", CategoryNumeric, ImmNone},
	0x9C: {0x9C, "f64.floor", CategoryNumeric, ImmNone},
	0x9D: {0x9D, "f64.trunc", CategoryNumeric, ImmNone},
	0x9E: {0x9E, "f64.nearest", CategoryNumeric, ImmNone},
	0x9F: {0x9F, "f64.sqrt", CategoryNumeric, ImmNone},
	0xA0: {0xA0, "f64.add", CategoryNumeric, ImmNone},
	0xA1: {0xA1, "f64.sub", CategoryNumeric, ImmNone},
	0xA2: {0xA2, "f64.mul", CategoryNumeric, ImmNone},
	0xA3: {0xA3, "f64.div", CategoryNumeric, ImmNone},
	0xA4: {0xA4, "f64.min", CategoryNumeric, ImmNone},
	0xA5: {0xA5, "f64.max", CategoryNumeric, ImmNone},
	0xA6: {0xA6, "f64.copysign", CategoryNumeric, ImmNone},

	// ====================================================================
	// CONVERSION OPERATIONS (0xA7-0xBF)
	// ====================================================================

	// i32 conversions
	0xA7: {0xA7, "i32.wrap_i64", CategoryConversion, ImmNone},
	0xA8: {0xA8, "i32.trunc_f32_s", CategoryConversion, ImmNone},
	0xA9: {0xA9, "i32.trunc_f32_u", CategoryConversion, ImmNone},
	0xAA: {0xAA, "i32.trunc_f64_s", CategoryConversion, ImmNone},
	0xAB: {0xAB, "i32.trunc_f64_u", CategoryConversion, ImmNone},

	// i64 conversions
	0xAC: {0xAC, "i64.extend_i32_s", CategoryConversion, ImmNone},
	0xAD: {0xAD, "i64.extend_i32_u", CategoryConversion, ImmNone},
	0xAE: {0xAE, "i64.trunc_f32_s", CategoryConversion, ImmNone},
	0xAF: {0xAF, "i64.trunc_f32_u", CategoryConversion, ImmNone},
	0xB0: {0xB0, "i64.trunc_f64_s", CategoryConversion, ImmNone},
	0xB1: {0xB1, "i64.trunc_f64_u", CategoryConversion, ImmNone},

	// f32 conversions
	0xB2: {0xB2, "f32.convert_i32_s", CategoryConversion, ImmNone},
	0xB3: {0xB3, "f32.convert_i32_u", CategoryConversion, ImmNone},
	0xB4: {0xB4, "f32.convert_i64_s", CategoryConversion, ImmNone},
	0xB5: {0xB5, "f32.convert_i64_u", CategoryConversion, ImmNone},
	0xB6: {0xB6, "f32.demote_f64", CategoryConversion, ImmNone},

	// f64 conversions
	0xB7: {0xB7, "f64.convert_i32_s", CategoryConversion, ImmNone},
	0xB8: {0xB8, "f64.convert_i32_u", CategoryConversion, ImmNone},
	0xB9: {0xB9, "f64.convert_i64_s", CategoryConversion, ImmNone},
	0xBA: {0xBA, "f64.convert_i64_u", CategoryConversion, ImmNone},
	0xBB: {0xBB, "f64.promote_f32", CategoryConversion, ImmNone},

	// Reinterpretations
	0xBC: {0xBC, "i32.reinterpret_f32", CategoryConversion, ImmNone},
	0xBD: {0xBD, "i64.reinterpret_f64", CategoryConversion, ImmNone},
	0xBE: {0xBE, "f32.reinterpret_i32", CategoryConversion, ImmNone},
	0xBF: {0xBF, "f64.reinterpret_i64", CategoryConversion, ImmNone},
}

// GetOpcodeInfo retrieves metadata for a given opcode
// Returns the OpcodeInfo and a boolean indicating if the opcode was found
func GetOpcodeInfo(opcode byte) (OpcodeInfo, bool) {
	info, ok := opcodeTable[opcode]
	return info, ok
}
