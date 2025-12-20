package parser

import "fmt"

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
		fmt.Printf("      Bytes %-4d-%-4d: Function Type Definitions (%d type(s))\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder types
		for i := uint32(0); i < count; i++ {
			// TODO: Actually parse each type (0x60 + params + results)
			// For now, just add placeholder
			module.Types = append(module.Types, FuncType{
				ParamTypes:  []ValueType{},
				ResultTypes: []ValueType{},
			})
		}
		fmt.Printf("                     Added %d type signature(s) to module (full parsing TODO)\n", count)
	}

	return nil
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
		fmt.Printf("      Bytes %-4d-%-4d: Type Indices (%d function(s))\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder function indices
		for i := uint32(0); i < count; i++ {
			// TODO: Actually read the type index for each function
			module.Functions = append(module.Functions, 0) // placeholder index
		}
		fmt.Printf("                     Added %d function(s) to module (full parsing TODO)\n", count)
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
		fmt.Printf("      Bytes %-4d-%-4d: Export Entries (%d export(s))\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder exports
		for i := uint32(0); i < count; i++ {
			// TODO: Actually parse name, kind, and index
			module.Exports = append(module.Exports, Export{
				Name:  "",
				Kind:  0,
				Index: 0,
			})
		}
		fmt.Printf("                     Added %d export(s) to module (full parsing TODO)\n", count)
	}

	return nil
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
		fmt.Printf("      Bytes %-4d-%-4d: Function Bodies (%d body/bodies)\n",
			pos, startPos+len(payload)-1, count)

		// Populate module with placeholder code bodies
		for i := uint32(0); i < count; i++ {
			// TODO: Actually parse body_size, locals, and instructions
			module.Codes = append(module.Codes, Code{
				Locals: []LocalEntry{},
				Body:   []byte{},
			})
		}
		fmt.Printf("                     Added %d code body/bodies to module (full parsing TODO)\n", count)
	}

	return nil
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
