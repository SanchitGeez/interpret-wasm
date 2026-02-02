package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"cli/core/decoder"
	"cli/core/parser"
)

// CLI commands
const (
	cmdParse   = "parse"   // Parse WASM file and show structure
	cmdDecode  = "decode"  // Parse + decode instructions
	cmdDisasm  = "disasm"  // Parse + decode + disassemble (human-readable)
	cmdHelp    = "help"    // Show help
)

func printUsage() {
	fmt.Println("WebAssembly Interpreter & Disassembler")
	fmt.Println("\nUsage: go run core/main.go [command] [options] <file.wasm>")
	fmt.Println("\nCommands:")
	fmt.Println("  parse    Parse WASM file and show module structure")
	fmt.Println("  decode   Parse + decode all instructions (verbose)")
	fmt.Println("  disasm   Parse + decode + show disassembly")
	fmt.Println("  help     Show this help message")
	fmt.Println("\nOptions:")
	fmt.Println("  -v       Verbose output (shows byte-by-byte parsing)")
	fmt.Println("\nExamples:")
	fmt.Println("  go run core/main.go parse samples/add.wasm")
	fmt.Println("  go run core/main.go decode -v samples/add.wasm")
	fmt.Println("  go run core/main.go disasm samples/sum.wasm")
}

func readWasmFile(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Validate WASM magic number and version
	if len(content) < 8 {
		return nil, fmt.Errorf("invalid WASM file: file too short")
	}

	// WASM magic number: \0asm
	magicNumber := []byte{0x00, 0x61, 0x73, 0x6d}
	if !bytes.Equal(content[:4], magicNumber) {
		return nil, fmt.Errorf("invalid WASM file: invalid magic number")
	}

	// WASM version 1
	version := []byte{0x01, 0x00, 0x00, 0x00}
	if !bytes.Equal(content[4:8], version) {
		return nil, fmt.Errorf("invalid WASM file: unsupported version (expected version 1)")
	}

	return content, nil
}

func cmdParseFn(wasmPath string, verbose bool) error {
	// Read WASM file
	wasmBytes, err := readWasmFile(wasmPath)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Loaded WASM file: %s (%d bytes)\n\n", wasmPath, len(wasmBytes))

	// Parse module
	_, err = parser.ParseWasm(wasmBytes)
	if err != nil {
		return fmt.Errorf("parsing failed: %w", err)
	}

	fmt.Println("✓ Parsing complete!")
	return nil
}

func cmdDecodeFn(wasmPath string, verbose bool) error {
	// Read WASM file
	wasmBytes, err := readWasmFile(wasmPath)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Loaded WASM file: %s (%d bytes)\n\n", wasmPath, len(wasmBytes))

	// Parse module
	module, err := parser.ParseWasm(wasmBytes)
	if err != nil {
		return fmt.Errorf("parsing failed: %w", err)
	}

	fmt.Println("✓ Parsing complete!")

	// Decode instructions
	err = decoder.DecodeModule(module, verbose)
	if err != nil {
		return fmt.Errorf("decoding failed: %w", err)
	}

	fmt.Println("✓ Decoding complete!")
	return nil
}

func cmdDisasmFn(wasmPath string, verbose bool) error {
	// Read WASM file
	wasmBytes, err := readWasmFile(wasmPath)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Loaded WASM file: %s (%d bytes)\n\n", wasmPath, len(wasmBytes))

	// Parse module (quiet mode for disasm)
	originalVerbose := verbose
	module, err := parser.ParseWasm(wasmBytes)
	if err != nil {
		return fmt.Errorf("parsing failed: %w", err)
	}

	// Decode instructions (quiet mode)
	err = decoder.DecodeModule(module, false)
	if err != nil {
		return fmt.Errorf("decoding failed: %w", err)
	}

	// Display disassembly
	fmt.Println("\n========== DISASSEMBLY ==========")
	printDisassembly(module, originalVerbose)

	return nil
}

func printDisassembly(module *parser.Module, verbose bool) {
	fmt.Printf("\n%d Function(s) in module:\n", len(module.Codes))

	for i := 0; i < module.GetCodesCount(); i++ {
		// Get function name from exports
		funcName := fmt.Sprintf("func_%d", i)
		for _, exp := range module.Exports {
			if exp.Kind == parser.ExportKindFunc && exp.Index == uint32(i) {
				funcName = exp.Name
				break
			}
		}

		// Get function signature
		var signature string
		if i < len(module.Functions) {
			typeIdx := module.Functions[i]
			if int(typeIdx) < len(module.Types) {
				funcType := module.Types[typeIdx]
				signature = formatFuncType(funcType)
			}
		}

		fmt.Printf("\n--- Function #%d: %s %s ---\n", i, funcName, signature)

		// Get locals
		locals := module.GetCodeLocals(i)
		if localEntries, ok := locals.([]parser.LocalEntry); ok && len(localEntries) > 0 {
			fmt.Print("Locals: ")
			for j, local := range localEntries {
				if j > 0 {
					fmt.Print(", ")
				}
				fmt.Printf("%dx%s", local.Count, formatValueType(local.Type))
			}
			fmt.Println()
		}

		// Get instructions
		instructions := module.Codes[i].Instructions
		if instrList, ok := instructions.([]decoder.Instruction); ok {
			fmt.Printf("Instructions (%d):\n", len(instrList))
			for j, instr := range instrList {
				fmt.Printf("  %3d: %-20s", j, instr.Name)
				printImmediate(instr.Immediate, verbose)
				fmt.Println()
			}
		}
	}
}

func formatFuncType(ft parser.FuncType) string {
	params := "("
	for i, pt := range ft.ParamTypes {
		if i > 0 {
			params += ", "
		}
		params += formatValueType(pt)
	}
	params += ")"

	results := ""
	if len(ft.ResultTypes) > 0 {
		results = " -> ("
		for i, rt := range ft.ResultTypes {
			if i > 0 {
				results += ", "
			}
			results += formatValueType(rt)
		}
		results += ")"
	}

	return params + results
}

func formatValueType(vt parser.ValueType) string {
	switch vt {
	case parser.ValueTypeI32:
		return "i32"
	case parser.ValueTypeI64:
		return "i64"
	case parser.ValueTypeF32:
		return "f32"
	case parser.ValueTypeF64:
		return "f64"
	default:
		return fmt.Sprintf("unknown(0x%02X)", vt)
	}
}

func printImmediate(imm decoder.Immediate, verbose bool) {
	switch v := imm.(type) {
	case decoder.NoImmediate:
		// No output needed
	case decoder.IndexImmediate:
		fmt.Printf("%d", v.Index)
	case decoder.I32Immediate:
		fmt.Printf("%d", v.Value)
	case decoder.I64Immediate:
		fmt.Printf("%d", v.Value)
	case decoder.F32Immediate:
		fmt.Printf("%f", v.Value)
	case decoder.F64Immediate:
		fmt.Printf("%f", v.Value)
	case decoder.MemArg:
		fmt.Printf("align=%d, offset=%d", v.Align, v.Offset)
	case decoder.BlockTypeImmediate:
		blockType := "void"
		switch v.Type {
		case -1:
			blockType = "i32"
		case -2:
			blockType = "i64"
		case -3:
			blockType = "f32"
		case -4:
			blockType = "f64"
		case -64:
			blockType = "void"
		default:
			blockType = fmt.Sprintf("type[%d]", v.Type)
		}
		fmt.Printf("%s", blockType)
	case decoder.BrTableImmediate:
		fmt.Printf("labels=%v, default=%d", v.Labels, v.DefaultLabel)
	case decoder.CallIndirectImmediate:
		fmt.Printf("type=%d, table=%d", v.TypeIndex, v.TableIndex)
	}
}

func main() {
	// Check for command
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	// Handle help command
	if command == cmdHelp {
		printUsage()
		os.Exit(0)
	}

	// Parse flags for the specific command
	var verbose bool
	var fs *flag.FlagSet

	switch command {
	case cmdParse, cmdDecode, cmdDisasm:
		fs = flag.NewFlagSet(command, flag.ExitOnError)
		fs.BoolVar(&verbose, "v", false, "Verbose output")
		fs.Parse(os.Args[2:])
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}

	// Get WASM file path
	if fs.NArg() < 1 {
		fmt.Println("Error: WASM file path required\n")
		printUsage()
		os.Exit(1)
	}
	wasmPath := fs.Arg(0)

	// Execute command
	var err error
	switch command {
	case cmdParse:
		err = cmdParseFn(wasmPath, verbose)
	case cmdDecode:
		err = cmdDecodeFn(wasmPath, verbose)
	case cmdDisasm:
		err = cmdDisasmFn(wasmPath, verbose)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
