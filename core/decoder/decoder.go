package decoder

import (
	"fmt"
)

// DecodeInstructions decodes WASM bytecode into a slice of Instructions
// code: raw bytecode bytes from Code section
// verbose: if true, prints detailed educational output
// Returns: slice of decoded instructions or error
func DecodeInstructions(code []byte, verbose bool) ([]Instruction, error) {
	if verbose {
		fmt.Println("\n========== WASM Instruction Decoder - Educational Mode ==========")
		fmt.Printf("Total bytecode size: %d bytes\n\n", len(code))
		fmt.Println("--- Instruction Decoding ---")
	}

	reader := NewDecoderReader(code)
	instructions := make([]Instruction, 0, len(code)/2) // Pre-allocate estimate
	instrCount := 0

	for !reader.EOF() {
		startPos := reader.Pos()

		// Step 1: Read opcode byte
		opcode, err := reader.ReadByte()
		if err != nil {
			return nil, fmt.Errorf("failed to read opcode at position %d: %w", startPos, err)
		}

		// Step 2: Lookup opcode metadata
		info, ok := GetOpcodeInfo(opcode)
		if !ok {
			return nil, fmt.Errorf("unknown opcode 0x%02X at position %d", opcode, startPos)
		}

		if verbose {
			fmt.Printf("\nInstruction #%d (byte offset %d):\n", instrCount, startPos)
			fmt.Printf("  Byte %-4d: Opcode = 0x%02X (%s)\n", startPos, opcode, info.Name)
		}

		// Step 3: Decode immediate value based on type
		immediate, err := decodeImmediate(reader, info.ImmType, verbose, startPos+1)
		if err != nil {
			return nil, fmt.Errorf("failed to decode immediate for %s at position %d: %w",
				info.Name, startPos, err)
		}

		// Step 4: Create instruction
		endPos := reader.Pos()
		instr := Instruction{
			Opcode:     opcode,
			Name:       info.Name,
			Immediate:  immediate,
			ByteOffset: startPos,
			ByteSize:   endPos - startPos,
		}

		instructions = append(instructions, instr)

		if verbose {
			fmt.Printf("  Total bytes: %d\n", instr.ByteSize)
			printInstructionSummary(instr)
		}

		instrCount++
	}

	if verbose {
		fmt.Printf("\n========== Decoding Complete ==========\n")
		fmt.Printf("Decoded %d instruction(s) successfully\n\n", instrCount)
	}

	// Validate proper termination with 'end' (0x0B)
	if len(instructions) == 0 || instructions[len(instructions)-1].Opcode != 0x0B {
		return nil, fmt.Errorf("bytecode does not end with 'end' (0x0B) instruction")
	}

	return instructions, nil
}

// decodeImmediate decodes the immediate value based on its type
func decodeImmediate(reader *DecoderReader, immType ImmediateType, verbose bool, pos int) (Immediate, error) {
	switch immType {
	case ImmNone:
		// No immediate value
		return NoImmediate{}, nil

	case ImmIndex:
		// Single unsigned index (local, global, function, label, etc.)
		idx, err := reader.ReadU32()
		if err != nil {
			return nil, fmt.Errorf("failed to read index: %w", err)
		}
		if verbose {
			bytesRead := reader.Pos() - pos
			fmt.Printf("  Bytes %-4d-%-4d: Index = %d (LEB128, %d byte(s))\n",
				pos, reader.Pos()-1, idx, bytesRead)
		}
		return IndexImmediate{Index: idx}, nil

	case ImmI32:
		// Signed 32-bit integer constant
		val, err := reader.ReadI32()
		if err != nil {
			return nil, fmt.Errorf("failed to read i32 constant: %w", err)
		}
		if verbose {
			bytesRead := reader.Pos() - pos
			fmt.Printf("  Bytes %-4d-%-4d: Value = %d (signed LEB128, %d byte(s))\n",
				pos, reader.Pos()-1, val, bytesRead)
		}
		return I32Immediate{Value: val}, nil

	case ImmI64:
		// Signed 64-bit integer constant
		val, err := reader.ReadI64()
		if err != nil {
			return nil, fmt.Errorf("failed to read i64 constant: %w", err)
		}
		if verbose {
			bytesRead := reader.Pos() - pos
			fmt.Printf("  Bytes %-4d-%-4d: Value = %d (signed LEB128, %d byte(s))\n",
				pos, reader.Pos()-1, val, bytesRead)
		}
		return I64Immediate{Value: val}, nil

	case ImmF32:
		// 32-bit floating point constant
		val, err := reader.ReadF32()
		if err != nil {
			return nil, fmt.Errorf("failed to read f32 constant: %w", err)
		}
		if verbose {
			fmt.Printf("  Bytes %-4d-%-4d: Value = %f (IEEE 754 float32, 4 bytes)\n",
				pos, pos+3, val)
		}
		return F32Immediate{Value: val}, nil

	case ImmF64:
		// 64-bit floating point constant
		val, err := reader.ReadF64()
		if err != nil {
			return nil, fmt.Errorf("failed to read f64 constant: %w", err)
		}
		if verbose {
			fmt.Printf("  Bytes %-4d-%-4d: Value = %f (IEEE 754 float64, 8 bytes)\n",
				pos, pos+7, val)
		}
		return F64Immediate{Value: val}, nil

	case ImmMemArg:
		// Memory operation arguments (alignment + offset)
		align, err := reader.ReadU32()
		if err != nil {
			return nil, fmt.Errorf("failed to read alignment: %w", err)
		}
		alignEndPos := reader.Pos()

		offset, err := reader.ReadU32()
		if err != nil {
			return nil, fmt.Errorf("failed to read offset: %w", err)
		}

		if verbose {
			naturalAlign := uint32(1) << align
			fmt.Printf("  Bytes %-4d-%-4d: Align = %d (natural alignment = 2^%d = %d bytes)\n",
				pos, alignEndPos-1, align, align, naturalAlign)
			fmt.Printf("  Bytes %-4d-%-4d: Offset = %d (LEB128)\n",
				alignEndPos, reader.Pos()-1, offset)
		}

		return MemArg{Align: align, Offset: offset}, nil

	case ImmBlockType:
		// Block type signature (-64=void, -1=i32, -2=i64, -3=f32, -4=f64, >=0=type_index)
		blockType, err := reader.ReadI64()
		if err != nil {
			return nil, fmt.Errorf("failed to read block type: %w", err)
		}

		if verbose {
			bytesRead := reader.Pos() - pos
			var typeStr string
			switch blockType {
			case -64:
				typeStr = "empty (no result)"
			case -1:
				typeStr = "i32"
			case -2:
				typeStr = "i64"
			case -3:
				typeStr = "f32"
			case -4:
				typeStr = "f64"
			default:
				typeStr = fmt.Sprintf("type[%d]", blockType)
			}
			fmt.Printf("  Bytes %-4d-%-4d: BlockType = %s (signed LEB128, %d byte(s))\n",
				pos, reader.Pos()-1, typeStr, bytesRead)
		}

		return BlockTypeImmediate{Type: blockType}, nil

	case ImmBrTable:
		// Branch table for br_table instruction
		labelCount, err := reader.ReadU32()
		if err != nil {
			return nil, fmt.Errorf("failed to read br_table label count: %w", err)
		}

		countEndPos := reader.Pos()
		if verbose {
			fmt.Printf("  Bytes %-4d-%-4d: Label Count = %d (LEB128)\n",
				pos, countEndPos-1, labelCount)
		}

		// Read label depth array
		labels := make([]uint32, labelCount)
		for i := uint32(0); i < labelCount; i++ {
			label, err := reader.ReadU32()
			if err != nil {
				return nil, fmt.Errorf("failed to read br_table label %d: %w", i, err)
			}
			labels[i] = label

			if verbose {
				fmt.Printf("        Label[%d] = %d\n", i, label)
			}
		}

		// Read default label
		defaultLabel, err := reader.ReadU32()
		if err != nil {
			return nil, fmt.Errorf("failed to read br_table default label: %w", err)
		}

		if verbose {
			fmt.Printf("        Default Label = %d\n", defaultLabel)
		}

		return BrTableImmediate{Labels: labels, DefaultLabel: defaultLabel}, nil

	case ImmCallIndirect:
		// Indirect function call (type index + table index)
		typeIndex, err := reader.ReadU32()
		if err != nil {
			return nil, fmt.Errorf("failed to read call_indirect type index: %w", err)
		}

		tableIndex, err := reader.ReadU32()
		if err != nil {
			return nil, fmt.Errorf("failed to read call_indirect table index: %w", err)
		}

		if verbose {
			fmt.Printf("  Type Index = %d, Table Index = %d\n", typeIndex, tableIndex)
		}

		return CallIndirectImmediate{TypeIndex: typeIndex, TableIndex: tableIndex}, nil

	default:
		return nil, fmt.Errorf("unknown immediate type: %d", immType)
	}
}
