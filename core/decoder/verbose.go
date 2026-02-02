package decoder

import (
	"fmt"
	"strings"
)

// printInstructionSummary prints a human-readable summary of an instruction
// This is called during verbose decoding to show what each instruction does
func printInstructionSummary(instr Instruction) {
	fmt.Printf("  Summary: ")

	switch imm := instr.Immediate.(type) {
	case NoImmediate:
		// Simple instruction with no parameters
		fmt.Printf("%s\n", instr.Name)

	case IndexImmediate:
		// Instruction with an index parameter
		var indexType string
		if strings.HasPrefix(instr.Name, "local.") {
			indexType = "local"
		} else if strings.HasPrefix(instr.Name, "global.") {
			indexType = "global"
		} else if instr.Name == "call" {
			indexType = "function"
		} else if instr.Name == "br" || instr.Name == "br_if" {
			indexType = "label depth"
		} else {
			indexType = "index"
		}
		fmt.Printf("%s %s %d\n", instr.Name, indexType, imm.Index)

	case I32Immediate:
		// i32 constant
		fmt.Printf("%s %d\n", instr.Name, imm.Value)

	case I64Immediate:
		// i64 constant
		fmt.Printf("%s %d\n", instr.Name, imm.Value)

	case F32Immediate:
		// f32 constant
		fmt.Printf("%s %f\n", instr.Name, imm.Value)

	case F64Immediate:
		// f64 constant
		fmt.Printf("%s %f\n", instr.Name, imm.Value)

	case MemArg:
		// Memory operation
		naturalAlign := uint32(1) << imm.Align
		fmt.Printf("%s (align=%d bytes, offset=%d)\n", instr.Name, naturalAlign, imm.Offset)

	case BlockTypeImmediate:
		// Block/loop/if with result type
		var typeStr string
		switch imm.Type {
		case -64:
			typeStr = "void"
		case -1:
			typeStr = "i32"
		case -2:
			typeStr = "i64"
		case -3:
			typeStr = "f32"
		case -4:
			typeStr = "f64"
		default:
			typeStr = fmt.Sprintf("type[%d]", imm.Type)
		}
		fmt.Printf("%s -> %s\n", instr.Name, typeStr)

	case BrTableImmediate:
		// Branch table
		fmt.Printf("%s (labels: %v, default: %d)\n",
			instr.Name, imm.Labels, imm.DefaultLabel)

	case CallIndirectImmediate:
		// Indirect function call
		fmt.Printf("%s type[%d] table[%d]\n",
			instr.Name, imm.TypeIndex, imm.TableIndex)
	}
}

// PrintDecodedInstructions prints a formatted list of all decoded instructions
// This provides a clean summary view of the entire function
func PrintDecodedInstructions(instructions []Instruction) {
	fmt.Println("\n========== Decoded Instructions Summary ==========")
	fmt.Printf("Total instructions: %d\n\n", len(instructions))

	for i, instr := range instructions {
		fmt.Printf("%4d: %-20s ", i, instr.Name)

		switch imm := instr.Immediate.(type) {
		case NoImmediate:
			fmt.Println()

		case IndexImmediate:
			fmt.Printf("(index %d)\n", imm.Index)

		case I32Immediate:
			fmt.Printf("(value %d)\n", imm.Value)

		case I64Immediate:
			fmt.Printf("(value %d)\n", imm.Value)

		case F32Immediate:
			fmt.Printf("(value %f)\n", imm.Value)

		case F64Immediate:
			fmt.Printf("(value %f)\n", imm.Value)

		case MemArg:
			naturalAlign := uint32(1) << imm.Align
			fmt.Printf("(align=%d, offset=%d)\n", naturalAlign, imm.Offset)

		case BlockTypeImmediate:
			var typeStr string
			switch imm.Type {
			case -64:
				typeStr = "void"
			case -1:
				typeStr = "i32"
			case -2:
				typeStr = "i64"
			case -3:
				typeStr = "f32"
			case -4:
				typeStr = "f64"
			default:
				typeStr = fmt.Sprintf("type[%d]", imm.Type)
			}
			fmt.Printf("(-> %s)\n", typeStr)

		case BrTableImmediate:
			fmt.Printf("(%d labels + default)\n", len(imm.Labels))

		case CallIndirectImmediate:
			fmt.Printf("(type %d, table %d)\n", imm.TypeIndex, imm.TableIndex)
		}
	}

	fmt.Println()
}

// PrintInstructionDisassembly prints instructions in a disassembly-style format
// Similar to output from tools like wasm-objdump
func PrintInstructionDisassembly(instructions []Instruction) {
	fmt.Println("\n========== Instruction Disassembly ==========\n")

	for i, instr := range instructions {
		// Print offset and opcode
		fmt.Printf("%04x: %02x ", instr.ByteOffset, instr.Opcode)

		// Print instruction name
		fmt.Printf("%-20s ", instr.Name)

		// Print immediate value
		switch imm := instr.Immediate.(type) {
		case NoImmediate:
			// No immediate to print

		case IndexImmediate:
			fmt.Printf("%d", imm.Index)

		case I32Immediate:
			fmt.Printf("%d", imm.Value)

		case I64Immediate:
			fmt.Printf("%d", imm.Value)

		case F32Immediate:
			fmt.Printf("%f", imm.Value)

		case F64Immediate:
			fmt.Printf("%f", imm.Value)

		case MemArg:
			fmt.Printf("align=%d offset=%d", imm.Align, imm.Offset)

		case BlockTypeImmediate:
			switch imm.Type {
			case -64:
				fmt.Printf("void")
			case -1:
				fmt.Printf("i32")
			case -2:
				fmt.Printf("i64")
			case -3:
				fmt.Printf("f32")
			case -4:
				fmt.Printf("f64")
			default:
				fmt.Printf("type[%d]", imm.Type)
			}

		case BrTableImmediate:
			fmt.Printf("%v default=%d", imm.Labels, imm.DefaultLabel)

		case CallIndirectImmediate:
			fmt.Printf("type=%d table=%d", imm.TypeIndex, imm.TableIndex)
		}

		// Print comment about what this instruction does
		if i < len(instructions)-1 {
			fmt.Printf("\t; %s", getInstructionComment(instr))
		}

		fmt.Println()
	}

	fmt.Println()
}

// getInstructionComment returns a brief comment explaining what an instruction does
func getInstructionComment(instr Instruction) string {
	switch {
	case strings.HasPrefix(instr.Name, "local.get"):
		return "get local variable"
	case strings.HasPrefix(instr.Name, "local.set"):
		return "set local variable"
	case strings.HasPrefix(instr.Name, "global.get"):
		return "get global variable"
	case strings.HasPrefix(instr.Name, "global.set"):
		return "set global variable"
	case strings.HasPrefix(instr.Name, "i32.const"):
		return "push constant"
	case strings.HasPrefix(instr.Name, "i32.add"):
		return "add two i32 values"
	case strings.HasPrefix(instr.Name, "i32.sub"):
		return "subtract i32 values"
	case strings.HasPrefix(instr.Name, "i32.mul"):
		return "multiply i32 values"
	case strings.HasPrefix(instr.Name, "i32.load"):
		return "load i32 from memory"
	case strings.HasPrefix(instr.Name, "i32.store"):
		return "store i32 to memory"
	case instr.Name == "call":
		return "call function"
	case instr.Name == "end":
		return "end block/function"
	case instr.Name == "return":
		return "return from function"
	case instr.Name == "drop":
		return "drop value from stack"
	case instr.Name == "select":
		return "select one of two values"
	default:
		return ""
	}
}
