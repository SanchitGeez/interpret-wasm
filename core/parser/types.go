package parser

// Module represents a parsed WASM module
type Module struct {
	Types          []FuncType      // Section 1: Function type signatures
	Imports        []Import        // Section 2: Imported items
	Functions      []uint32        // Section 3: Type indices for each function
	Tables         []Table         // Section 4: Table definitions
	Memory         *MemoryType     // Section 5: Linear memory definition
	Globals        []Global        // Section 6: Global variables
	Exports        []Export        // Section 7: Exported functions/memory/etc
	Start          *uint32         // Section 8: Start function index (optional)
	Elements       []Element       // Section 9: Table element initialization
	Codes          []Code          // Section 10: Function bodies
	Data           []DataSegment   // Section 11: Linear memory data initialization
	CustomSections []CustomSection // Section 0: Custom/unknown sections
}

// FuncType represents a function signature (params -> results)
type FuncType struct {
	ParamTypes  []ValueType // Parameter types
	ResultTypes []ValueType // Return types
}

// ValueType represents WASM value types
type ValueType byte

const (
	ValueTypeI32 ValueType = 0x7F
	ValueTypeI64 ValueType = 0x7E
	ValueTypeF32 ValueType = 0x7D
	ValueTypeF64 ValueType = 0x7C
)

// Export represents an exported function, table, memory, or global
type Export struct {
	Name  string
	Kind  ExportKind
	Index uint32
}

// ExportKind indicates what type of item is exported
type ExportKind byte

const (
	ExportKindFunc   ExportKind = 0x00
	ExportKindTable  ExportKind = 0x01
	ExportKindMem    ExportKind = 0x02
	ExportKindGlobal ExportKind = 0x03
)

// Code represents a function body
type Code struct {
	Locals       []LocalEntry // Local variable declarations
	Body         []byte       // Raw bytecode
	Instructions interface{}  // Decoded instructions (populated by decoder package)
}

// LocalEntry represents local variable declarations
type LocalEntry struct {
	Count uint32
	Type  ValueType
}

// MemoryType represents linear memory limits
type MemoryType struct {
	Min uint32
	Max *uint32 // nil if no maximum
}

// CustomSection holds unknown/custom sections
type CustomSection struct {
	ID      byte
	Payload []byte
}

// Import represents an imported item (function, table, memory, or global)
type Import struct {
	Module string
	Name   string
	Desc   ImportDesc
}

// ImportDesc describes what is being imported
type ImportDesc struct {
	Kind  byte   // 0=func, 1=table, 2=mem, 3=global
	Index uint32 // Type index for functions, or other descriptor
}

// Table represents a table definition
type Table struct {
	ElemType byte   // Element type (0x70 = funcref)
	Limits   Limits // Min/max limits
}

// Limits represents size limits for memory or tables
type Limits struct {
	Min uint32
	Max *uint32 // nil if no maximum
}

// Global represents a global variable
type Global struct {
	Type       ValueType // Value type (i32, i64, f32, f64)
	Mutable    bool      // true if mutable, false if const
	InitExpr   []byte    // Initialization expression (raw bytes for now)
}

// Element represents a table element segment
type Element struct {
	TableIndex uint32   // Table index (usually 0)
	OffsetExpr []byte   // Offset expression (raw bytes for now)
	Indices    []uint32 // Function indices to place in table
}

// DataSegment represents a linear memory data segment
type DataSegment struct {
	MemoryIndex uint32 // Memory index (usually 0)
	OffsetExpr  []byte // Offset expression (raw bytes for now)
	Data        []byte // Raw data bytes
}

// Section IDs (constants for clarity)
const (
	SectionIDCustom   byte = 0
	SectionIDType     byte = 1
	SectionIDImport   byte = 2
	SectionIDFunction byte = 3
	SectionIDTable    byte = 4
	SectionIDMemory   byte = 5
	SectionIDGlobal   byte = 6
	SectionIDExport   byte = 7
	SectionIDStart    byte = 8
	SectionIDElement  byte = 9
	SectionIDCode     byte = 10
	SectionIDData     byte = 11
)

// Interface methods for decoder integration
// These allow the decoder to populate instructions without circular dependencies

func (m *Module) GetCodesCount() int {
	return len(m.Codes)
}

func (m *Module) GetCodeBody(index int) []byte {
	if index < 0 || index >= len(m.Codes) {
		return nil
	}
	return m.Codes[index].Body
}

func (m *Module) GetCodeLocals(index int) interface{} {
	if index < 0 || index >= len(m.Codes) {
		return nil
	}
	return m.Codes[index].Locals
}

func (m *Module) SetCodeInstructions(index int, instructions interface{}) {
	if index >= 0 && index < len(m.Codes) {
		m.Codes[index].Instructions = instructions
	}
}
