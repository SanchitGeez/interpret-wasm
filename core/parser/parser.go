package parser

import (
	"fmt"
)

// ParseWasm parses a complete WASM binary
func ParseWasm(wasmBytes []byte) (*Module, error) {
	fmt.Println("\n========== WASM Binary Parser - Educational Mode ==========")
	fmt.Printf("Total file size: %d bytes\n\n", len(wasmBytes))

	// Print and parse header (bytes 0-7)
	fmt.Println("--- Header Section ---")
	fmt.Printf("Bytes 0-3:   Magic Number = 0x%02X 0x%02X 0x%02X 0x%02X (\\0asm)\n",
		wasmBytes[0], wasmBytes[1], wasmBytes[2], wasmBytes[3])
	fmt.Printf("Bytes 4-7:   Version = 0x%02X 0x%02X 0x%02X 0x%02X (version %d, little-endian)\n",
		wasmBytes[4], wasmBytes[5], wasmBytes[6], wasmBytes[7], wasmBytes[4])
	fmt.Println()

	// Create reader starting after header (position 8)
	reader := NewReader(wasmBytes[8:])
	globalPos := 8 // Track absolute position in file

	// Initialize module
	module := &Module{ //Composite Literal
		Types:          make([]FuncType, 0),
		Imports:        make([]Import, 0),
		Functions:      make([]uint32, 0),
		Tables:         make([]Table, 0),
		Memory:         nil, // Will be set if Memory section exists
		Globals:        make([]Global, 0),
		Exports:        make([]Export, 0),
		Start:          nil, // Will be set if Start section exists
		Elements:       make([]Element, 0),
		Codes:          make([]Code, 0),
		Data:           make([]DataSegment, 0),
		CustomSections: make([]CustomSection, 0),
	}

	fmt.Println("--- Section Parsing ---")
	sectionCount := 0

	// Parse all sections
	for !reader.EOF() {
		sectionCount++
		sectionStartPos := globalPos

		// Read section ID
		sectionID, err := reader.ReadByte()
		if err != nil {
			return nil, fmt.Errorf("failed to read section ID: %w", err)
		}
		fmt.Printf("\nSection #%d:\n", sectionCount)
		fmt.Printf("  Byte %-4d: Section ID = 0x%02X (%s)\n",
			globalPos, sectionID, getSectionName(sectionID))
		globalPos++

		// Read section size (LEB128)
		sectionSizeStartPos := globalPos
		sectionSize, err := reader.ReadU32()
		if err != nil {
			return nil, fmt.Errorf("failed to read section size: %w", err)
		}
		sizeBytes := reader.Pos() - (sectionSizeStartPos - 8) // Calculate how many bytes the size took
		fmt.Printf("  Byte %-4d: Section Size = %d bytes (LEB128 encoded in %d byte(s))\n",
			sectionSizeStartPos, sectionSize, sizeBytes)
		globalPos += sizeBytes

		// Read section payload
		sectionBytes, err := reader.ReadBytes(int(sectionSize))
		if err != nil {
			return nil, fmt.Errorf("failed to read section payload: %w", err)
		}
		payloadEndPos := globalPos + int(sectionSize) - 1
		fmt.Printf("  Bytes %-4d-%-4d: Section Content (%d bytes)\n",
			globalPos, payloadEndPos, sectionSize)
		globalPos += int(sectionSize)

		// Dispatch to appropriate section parser
		if err := parseSection(module, sectionID, sectionBytes, sectionStartPos+1+sizeBytes); err != nil {
			return nil, fmt.Errorf("failed to parse section %d: %w", sectionID, err)
		}
	}

	fmt.Printf("\n========== Parsing Complete ==========\n")
	fmt.Printf("Parsed %d section(s) successfully\n\n", sectionCount)

	// Print module summary
	fmt.Println("Module Summary:")
	fmt.Printf("  Types:     %d function signature(s)\n", len(module.Types))
	fmt.Printf("  Imports:   %d import(s)\n", len(module.Imports))
	fmt.Printf("  Functions: %d function(s)\n", len(module.Functions))
	fmt.Printf("  Tables:    %d table(s)\n", len(module.Tables))
	if module.Memory != nil {
		fmt.Printf("  Memory:    1 memory definition\n")
	} else {
		fmt.Printf("  Memory:    0 memory definitions\n")
	}
	fmt.Printf("  Globals:   %d global(s)\n", len(module.Globals))
	fmt.Printf("  Exports:   %d export(s)\n", len(module.Exports))
	if module.Start != nil {
		fmt.Printf("  Start:     function index %d\n", *module.Start)
	} else {
		fmt.Printf("  Start:     none\n")
	}
	fmt.Printf("  Elements:  %d element segment(s)\n", len(module.Elements))
	fmt.Printf("  Code:      %d code body/bodies\n", len(module.Codes))
	fmt.Printf("  Data:      %d data segment(s)\n", len(module.Data))
	fmt.Printf("  Custom:    %d custom section(s)\n\n", len(module.CustomSections))

	return module, nil
}

// getSectionName returns human-readable section name
func getSectionName(id byte) string {
	switch id {
	case SectionIDCustom:
		return "Custom"
	case SectionIDType:
		return "Type"
	case SectionIDImport:
		return "Import"
	case SectionIDFunction:
		return "Function"
	case SectionIDTable:
		return "Table"
	case SectionIDMemory:
		return "Memory"
	case SectionIDGlobal:
		return "Global"
	case SectionIDExport:
		return "Export"
	case SectionIDStart:
		return "Start"
	case SectionIDElement:
		return "Element"
	case SectionIDCode:
		return "Code"
	case SectionIDData:
		return "Data"
	default:
		return "Unknown"
	}
}

// parseSection dispatches to specific section parsers
func parseSection(module *Module, sectionID byte, payload []byte, payloadStartPos int) error {
	switch sectionID {
	case SectionIDCustom:
		// Custom sections (ID=0) can appear anywhere
		module.CustomSections = append(module.CustomSections, CustomSection{
			ID:      sectionID,
			Payload: payload,
		})
		fmt.Printf("    ↳ Custom Section (stored for later processing)\n")
		return nil
	case SectionIDType:
		return parseTypeSection(module, payload, payloadStartPos)
	case SectionIDImport:
		return parseImportSection(module, payload, payloadStartPos)
	case SectionIDFunction:
		return parseFunctionSection(module, payload, payloadStartPos)
	case SectionIDTable:
		return parseTableSection(module, payload, payloadStartPos)
	case SectionIDMemory:
		return parseMemorySection(module, payload, payloadStartPos)
	case SectionIDGlobal:
		return parseGlobalSection(module, payload, payloadStartPos)
	case SectionIDExport:
		return parseExportSection(module, payload, payloadStartPos)
	case SectionIDStart:
		return parseStartSection(module, payload, payloadStartPos)
	case SectionIDElement:
		return parseElementSection(module, payload, payloadStartPos)
	case SectionIDCode:
		return parseCodeSection(module, payload, payloadStartPos)
	case SectionIDData:
		return parseDataSection(module, payload, payloadStartPos)
	default:
		// Unknown section ID (should not happen with valid WASM)
		module.CustomSections = append(module.CustomSections, CustomSection{
			ID:      sectionID,
			Payload: payload,
		})
		fmt.Printf("    ↳ Unknown section ID (stored in CustomSections)\n")
		return nil
	}
}
