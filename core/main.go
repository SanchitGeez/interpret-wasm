package main
import (
	"bufio"
	"bytes"
	"fmt"
	"os"
)

func read_wasm(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Validate wasm magic number and version
	if len(content) < 8 {
		return nil, fmt.Errorf("invalid wasm file: file too short")
	}

	// wasm magic number: \0asm
	magicNumber := []byte{0x00, 0x61, 0x73, 0x6d}
	if !bytes.Equal(content[:4], magicNumber) {
		return nil, fmt.Errorf("invalid wasm file: invalid magic number")
	}

	// wasm version 1
	version := []byte{0x01, 0x00, 0x00, 0x00}
	if !bytes.Equal(content[4:8], version) {
		return nil, fmt.Errorf("invalid wasm file: invalid version")
	}

	parser_wasm(content)

	return content, nil
}


func parser_wasm(wasmBytes []byte) error {
	// Placeholder for wasm parsing logic
	// In a real implementation, this would involve parsing the wasm binary format
	fmt.Println("Parsing wasm module... (not implemented)")
	return nil
}


func main() {
		scanner := bufio.NewScanner(os.Stdin)
		fmt.Println("Hello. Welcome to the Web Assembly Interpreter!")

		for {
			fmt.Print("Enter the file path of the Web Assembly module (or 'exit' to quit): ")
			scanned := scanner.Scan()
			if !scanned {
				break
			}

			// Read the input file path
			line := scanner.Text()
			if line == "exit" {
				fmt.Println("Exiting the interpreter. Goodbye!")
				break
			}

			wasmBytes, err := read_wasm(line)
			if err != nil {
				fmt.Printf("Error reading file: %v\n", err)
				continue
			}

			fmt.Printf("Read %d bytes from %s\n", len(wasmBytes), line)
		}



}