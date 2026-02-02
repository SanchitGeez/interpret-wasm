#!/bin/bash

echo "========================================="
echo "WASM Interpreter - Automated Test Suite"
echo "========================================="
echo ""

# Test 1: Help command
echo "Test 1: Help Command"
go run core/main.go help > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "  ✓ Help command works"
else
    echo "  ✗ Help command failed"
    exit 1
fi
echo ""

# Test 2: Parse command
echo "Test 2: Parse Command"
go run core/main.go parse samples/add.wasm > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "  ✓ Parse command works"
else
    echo "  ✗ Parse command failed"
    exit 1
fi
echo ""

# Test 3: Decode command
echo "Test 3: Decode Command"
go run core/main.go decode samples/add.wasm > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "  ✓ Decode command works"
else
    echo "  ✗ Decode command failed"
    exit 1
fi
echo ""

# Test 4: Disasm command
echo "Test 4: Disasm Command"
go run core/main.go disasm samples/add.wasm > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "  ✓ Disasm command works"
else
    echo "  ✗ Disasm command failed"
    exit 1
fi
echo ""

# Test 5: All sample files
echo "Test 5: All Sample Files"
success=0
total=0
for file in samples/*.wasm; do
    total=$((total + 1))
    go run core/main.go disasm "$file" > /dev/null 2>&1
    if [ $? -eq 0 ]; then
        success=$((success + 1))
        echo "  ✓ $(basename $file)"
    else
        echo "  ✗ $(basename $file)"
    fi
done
echo ""

echo "========================================="
echo "Results: $success/$total tests passed"
echo "========================================="

if [ $success -eq $total ]; then
    echo "✓ All tests passed!"
    exit 0
else
    echo "✗ Some tests failed"
    exit 1
fi
