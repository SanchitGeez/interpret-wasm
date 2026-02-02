package decoder

import (
	"fmt"
)

// ModuleInterface is a minimal interface for the Module type
// This avoids circular dependencies between parser and decoder packages
type ModuleInterface interface {
	GetCodesCount() int
	GetCodeBody(index int) []byte
	GetCodeLocals(index int) interface{}
	SetCodeInstructions(index int, instructions interface{})
}

// DecodeModule decodes all function bodies in a module
// This is the main entry point for decoding a parsed WASM module
//
// Parameters:
//   - module: The parsed module (uses interface to avoid circular deps)
//   - verbose: If true, prints detailed educational output
//
// Returns:
//   - error if decoding fails
//
// The module's Code sections will have their Instructions field populated
func DecodeModule(module ModuleInterface, verbose bool) error {
	if verbose {
		fmt.Println("\n========== WASM Module Decoder ==========")
		fmt.Printf("Decoding %d function(s)\n", module.GetCodesCount())
	}

	for i := 0; i < module.GetCodesCount(); i++ {
		if verbose {
			fmt.Printf("\n--- Function #%d ---\n", i)
			locals := module.GetCodeLocals(i)
			fmt.Printf("Local variables: %v\n", locals)
		}

		// Get raw bytecode for this function
		body := module.GetCodeBody(i)

		// Decode instructions
		instructions, err := DecodeInstructions(body, verbose)
		if err != nil {
			return fmt.Errorf("failed to decode function #%d: %w", i, err)
		}

		// Store decoded instructions back in module
		module.SetCodeInstructions(i, instructions)

		if verbose {
			fmt.Printf("\nDecoded %d instruction(s) for function #%d\n", len(instructions), i)
		}
	}

	if verbose {
		fmt.Println("\n========== Module Decoding Complete ==========")
	}

	return nil
}
