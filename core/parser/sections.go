package parser

import (
	"fmt"
	"strings"
)

// parseTypeSection parses the Type section (ID=1)
// Format: count + repeated FuncType
func parseTypeSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Type Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read type count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Type Count = %d (number of function signatures)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Parsing function signatures:\n")

		// Parse each function type
		for i := uint32(0); i < count; i++ {
			// Read function type marker (should be 0x60)
			marker, err := reader.ReadByte()
			if err != nil {
				return fmt.Errorf("failed to read type marker for type %d: %w", i, err)
			}
			if marker != 0x60 {
				return fmt.Errorf("invalid type marker for type %d: expected 0x60, got 0x%02X", i, marker)
			}

			// Read parameter types
			paramCount, err := reader.ReadU32()
			if err != nil {
				return fmt.Errorf("failed to read param count for type %d: %w", i, err)
			}

			params := make([]ValueType, paramCount)
			for j := uint32(0); j < paramCount; j++ {
				paramType, err := reader.ReadByte()
				if err != nil {
					return fmt.Errorf("failed to read param %d for type %d: %w", j, i, err)
				}
				params[j] = ValueType(paramType)
			}

			// Read result types
			resultCount, err := reader.ReadU32()
			if err != nil {
				return fmt.Errorf("failed to read result count for type %d: %w", i, err)
			}

			results := make([]ValueType, resultCount)
			for j := uint32(0); j < resultCount; j++ {
				resultType, err := reader.ReadByte()
				if err != nil {
					return fmt.Errorf("failed to read result %d for type %d: %w", j, i, err)
				}
				results[j] = ValueType(resultType)
			}

			// Add to module
			module.Types = append(module.Types, FuncType{
				ParamTypes:  params,
				ResultTypes: results,
			})

			// Print signature
			fmt.Printf("        Type[%d]: (%s) -> (%s)\n", i,
				formatValueTypes(params), formatValueTypes(results))
		}
	}

	return nil
}

// formatValueTypes formats a slice of value types for display
func formatValueTypes(types []ValueType) string {
	if len(types) == 0 {
		return ""
	}
	names := make([]string, len(types))
	for i, t := range types {
		switch t {
		case ValueTypeI32:
			names[i] = "i32"
		case ValueTypeI64:
			names[i] = "i64"
		case ValueTypeF32:
			names[i] = "f32"
		case ValueTypeF64:
			names[i] = "f64"
		default:
			names[i] = fmt.Sprintf("0x%02X", t)
		}
	}
	return strings.Join(names, ", ")
}

// parseFunctionSection parses the Function section (ID=3)
// Format: count + repeated type_index (u32)
func parseFunctionSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Function Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read function count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Function Count = %d (number of functions declared)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Parsing function type indices:\n")

		// Parse type index for each function
		for i := uint32(0); i < count; i++ {
			typeIndex, err := reader.ReadU32()
			if err != nil {
				return fmt.Errorf("failed to read type index for function %d: %w", i, err)
			}

			module.Functions = append(module.Functions, typeIndex)
			fmt.Printf("        Function[%d]: uses Type[%d]\n", i, typeIndex)
		}
	}

	return nil
}

// parseExportSection parses the Export section (ID=7)
// Format: count + repeated (name_len, name, kind, index)
func parseExportSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Export Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read export count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Export Count = %d (number of exported items)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Parsing export entries:\n")

		// Parse each export
		for i := uint32(0); i < count; i++ {
			// Read name length
			nameLen, err := reader.ReadU32()
			if err != nil {
				return fmt.Errorf("failed to read name length for export %d: %w", i, err)
			}

			// Read name bytes
			nameBytes, err := reader.ReadBytes(int(nameLen))
			if err != nil {
				return fmt.Errorf("failed to read name for export %d: %w", i, err)
			}
			name := string(nameBytes)

			// Read export kind
			kind, err := reader.ReadByte()
			if err != nil {
				return fmt.Errorf("failed to read kind for export %d: %w", i, err)
			}

			// Read export index
			index, err := reader.ReadU32()
			if err != nil {
				return fmt.Errorf("failed to read index for export %d: %w", i, err)
			}

			// Add to module
			module.Exports = append(module.Exports, Export{
				Name:  name,
				Kind:  ExportKind(kind),
				Index: index,
			})

			// Print export info
			kindName := formatExportKind(ExportKind(kind))
			fmt.Printf("        Export[%d]: \"%s\" (%s %d)\n", i, name, kindName, index)
		}
	}

	return nil
}

// formatExportKind formats an export kind for display
func formatExportKind(kind ExportKind) string {
	switch kind {
	case ExportKindFunc:
		return "func"
	case ExportKindTable:
		return "table"
	case ExportKindMem:
		return "memory"
	case ExportKindGlobal:
		return "global"
	default:
		return fmt.Sprintf("unknown(0x%02X)", kind)
	}
}

// parseCodeSection parses the Code section (ID=10)
// Format: count + repeated (body_size, locals, instructions)
func parseCodeSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Code Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read code count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Code Body Count = %d (number of function bodies)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Parsing function code bodies:\n")

		// Parse each function code body
		for i := uint32(0); i < count; i++ {
			// Read body size
			bodySize, err := reader.ReadU32()
			if err != nil {
				return fmt.Errorf("failed to read body size for function %d: %w", i, err)
			}

			// Remember position before reading body
			bodyStart := reader.Pos()

			// Read locals
			localGroupCount, err := reader.ReadU32()
			if err != nil {
				return fmt.Errorf("failed to read local group count for function %d: %w", i, err)
			}

			locals := make([]LocalEntry, 0)
			totalLocals := uint32(0)
			for j := uint32(0); j < localGroupCount; j++ {
				localCount, err := reader.ReadU32()
				if err != nil {
					return fmt.Errorf("failed to read local count for function %d, group %d: %w", i, j, err)
				}

				localType, err := reader.ReadByte()
				if err != nil {
					return fmt.Errorf("failed to read local type for function %d, group %d: %w", i, j, err)
				}

				locals = append(locals, LocalEntry{
					Count: localCount,
					Type:  ValueType(localType),
				})
				totalLocals += localCount
			}

			// Read instructions (rest of the body)
			bytesRead := reader.Pos() - bodyStart
			instrBytesLen := int(bodySize) - bytesRead
			if instrBytesLen < 0 {
				return fmt.Errorf("invalid body size for function %d: read %d bytes but size is %d", i, bytesRead, bodySize)
			}

			instructions, err := reader.ReadBytes(instrBytesLen)
			if err != nil {
				return fmt.Errorf("failed to read instructions for function %d: %w", i, err)
			}

			// Add to module
			module.Codes = append(module.Codes, Code{
				Locals: locals,
				Body:   instructions,
			})

			// Print code info
			fmt.Printf("        Code[%d]: %d local(s), %d instruction byte(s)\n", i, totalLocals, len(instructions))
			if len(locals) > 0 {
				fmt.Printf("                  Locals: ")
				for j, local := range locals {
					if j > 0 {
						fmt.Printf(", ")
					}
					fmt.Printf("%dx%s", local.Count, formatValueType(local.Type))
				}
				fmt.Println()
			}
		}
	}

	return nil
}

// formatValueType formats a single value type for display
func formatValueType(t ValueType) string {
	switch t {
	case ValueTypeI32:
		return "i32"
	case ValueTypeI64:
		return "i64"
	case ValueTypeF32:
		return "f32"
	case ValueTypeF64:
		return "f64"
	default:
		return fmt.Sprintf("0x%02X", t)
	}
}

// parseMemorySection parses the Memory section (ID=5)
// Format: count + repeated (limits)
func parseMemorySection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Memory Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read memory count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Memory Count = %d (number of linear memory instances)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Bytes %-4d-%-4d: Memory Limits (%d memory definition(s))\n",
			pos, startPos+len(payload)-1, count)

		// Set memory (usually only 1 memory instance in WASM 1.0)
		if count >= 1 {
			// TODO: Actually parse limits (flags + min + max)
			module.Memory = &MemoryType{
				Min: 0,
				Max: nil,
			}
			fmt.Printf("                     Added memory definition to module (full parsing TODO)\n")
		}
	}

	return nil
}

// parseImportSection parses the Import section (ID=2)
// Format: count + repeated (module_name, field_name, kind, type)
func parseImportSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Import Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read import count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Import Count = %d (number of imported items)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Bytes %-4d-%-4d: Import Entries (%d import(s))\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder imports
		for i := uint32(0); i < count; i++ {
			// TODO: Actually parse module_name, field_name, kind, type
			module.Imports = append(module.Imports, Import{
				Module: "",
				Name:   "",
				Desc:   ImportDesc{Kind: 0, Index: 0},
			})
		}
		fmt.Printf("                     Added %d import(s) to module (full parsing TODO)\n", count)
	}

	return nil
}

// parseTableSection parses the Table section (ID=4)
// Format: count + repeated (element_type, limits)
func parseTableSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Table Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read table count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Table Count = %d (number of tables)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Bytes %-4d-%-4d: Table Definitions (%d table(s))\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder tables
		for i := uint32(0); i < count; i++ {
			// TODO: Actually parse element_type and limits
			module.Tables = append(module.Tables, Table{
				ElemType: 0x70, // funcref
				Limits:   Limits{Min: 0, Max: nil},
			})
		}
		fmt.Printf("                     Added %d table(s) to module (full parsing TODO)\n", count)
	}

	return nil
}

// parseGlobalSection parses the Global section (ID=6)
// Format: count + repeated (type, mutability, init_expr)
func parseGlobalSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Global Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read global count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Global Count = %d (number of global variables)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Bytes %-4d-%-4d: Global Definitions (%d global(s))\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder globals
		for i := uint32(0); i < count; i++ {
			// TODO: Actually parse type, mutability, init_expr
			module.Globals = append(module.Globals, Global{
				Type:     ValueTypeI32,
				Mutable:  false,
				InitExpr: []byte{},
			})
		}
		fmt.Printf("                     Added %d global(s) to module (full parsing TODO)\n", count)
	}

	return nil
}

// parseStartSection parses the Start section (ID=8)
// Format: function_index (u32)
func parseStartSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Start Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	funcIndex, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read start function index: %w", err)
	}

	fmt.Printf("      Byte %-4d: Start Function Index = %d (function to run on instantiation)\n", pos, funcIndex)

	// Set start function index
	module.Start = &funcIndex
	fmt.Printf("                     Set start function to index %d\n", funcIndex)

	return nil
}

// parseElementSection parses the Element section (ID=9)
// Format: count + repeated (table_index, offset_expr, function_indices)
func parseElementSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Element Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read element count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Element Segment Count = %d (number of element segments)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Bytes %-4d-%-4d: Element Segments (%d segment(s))\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder element segments
		for i := uint32(0); i < count; i++ {
			// TODO: Actually parse table_index, offset_expr, function_indices
			module.Elements = append(module.Elements, Element{
				TableIndex: 0,
				OffsetExpr: []byte{},
				Indices:    []uint32{},
			})
		}
		fmt.Printf("                     Added %d element segment(s) to module (full parsing TODO)\n", count)
	}

	return nil
}

// parseDataSection parses the Data section (ID=11)
// Format: count + repeated (memory_index, offset_expr, data_bytes)
func parseDataSection(module *Module, payload []byte, startPos int) error {
	fmt.Printf("    ↳ Parsing Data Section Content:\n")

	reader := NewReader(payload)
	pos := startPos

	count, err := reader.ReadU32()
	if err != nil {
		return fmt.Errorf("failed to read data count: %w", err)
	}
	countBytes := reader.Pos()

	fmt.Printf("      Byte %-4d: Data Segment Count = %d (number of data segments)\n", pos, count)
	pos += countBytes

	if count > 0 {
		fmt.Printf("      Bytes %-4d-%-4d: Data Segments (%d segment(s))\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder data segments
		for i := uint32(0); i < count; i++ {
			// TODO: Actually parse memory_index, offset_expr, data_size, data_bytes
			module.Data = append(module.Data, DataSegment{
				MemoryIndex: 0,
				OffsetExpr:  []byte{},
				Data:        []byte{},
			})
		}
		fmt.Printf("                     Added %d data segment(s) to module (full parsing TODO)\n", count)
	}

	return nil
}
