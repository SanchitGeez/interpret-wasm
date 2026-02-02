#!/usr/bin/env node

/**
 * WebAssembly Test Runner
 *
 * This script tests all sample WASM files to verify they execute correctly.
 * Run: node test-runner.js
 */

const fs = require('fs');
const path = require('path');

// ANSI color codes for output
const colors = {
  reset: '\x1b[0m',
  green: '\x1b[32m',
  red: '\x1b[31m',
  yellow: '\x1b[33m',
  blue: '\x1b[34m',
  cyan: '\x1b[36m',
};

// Test cases for each WASM file
const tests = [
  {
    file: 'add.wasm',
    func: 'add',
    args: [10, 32],
    expected: 42,
    description: 'Add two numbers'
  },
  {
    file: 'add.wasm',
    func: 'add',
    args: [100, 200],
    expected: 300,
    description: 'Add two larger numbers'
  },
  {
    file: 'sum.wasm',
    func: 'sum',
    args: [10],
    expected: 55,
    description: 'Sum from 1 to 10 (1+2+3+...+10)'
  },
  {
    file: 'sum.wasm',
    func: 'sum',
    args: [5],
    expected: 15,
    description: 'Sum from 1 to 5 (1+2+3+4+5)'
  },
  {
    file: 'sum.wasm',
    func: 'sum',
    args: [100],
    expected: 5050,
    description: 'Sum from 1 to 100'
  },
  {
    file: 'max.wasm',
    func: 'max',
    args: [42, 17],
    expected: 42,
    description: 'Maximum of 42 and 17'
  },
  {
    file: 'max.wasm',
    func: 'max',
    args: [5, 99],
    expected: 99,
    description: 'Maximum of 5 and 99'
  },
  {
    file: 'forty_two.wasm',
    func: 'forty_two',
    args: [],
    expected: 42,
    description: 'Returns constant 42'
  },
];

async function loadWasm(filepath) {
  const wasmBuffer = fs.readFileSync(filepath);
  const wasmModule = await WebAssembly.instantiate(wasmBuffer);
  return wasmModule.instance;
}

async function runTest(test) {
  const filepath = path.join(__dirname, 'samples', test.file);

  try {
    const instance = await loadWasm(filepath);
    const func = instance.exports[test.func];

    if (!func) {
      throw new Error(`Function '${test.func}' not found in exports`);
    }

    const result = func(...test.args);
    const passed = result === test.expected;

    return {
      passed,
      result,
      expected: test.expected,
      error: null
    };
  } catch (error) {
    return {
      passed: false,
      result: null,
      expected: test.expected,
      error: error.message
    };
  }
}

async function runAllTests() {
  console.log(`${colors.cyan}╔═══════════════════════════════════════════════════════════╗${colors.reset}`);
  console.log(`${colors.cyan}║         WebAssembly Test Runner (Node.js)                ║${colors.reset}`);
  console.log(`${colors.cyan}╚═══════════════════════════════════════════════════════════╝${colors.reset}\n`);

  let passed = 0;
  let failed = 0;

  for (const test of tests) {
    const argsStr = test.args.join(', ');
    const testName = `${test.file}::${test.func}(${argsStr})`;

    process.stdout.write(`${colors.blue}Testing:${colors.reset} ${testName.padEnd(35)} `);

    const result = await runTest(test);

    if (result.passed) {
      console.log(`${colors.green}✓ PASS${colors.reset} (${result.result})`);
      passed++;
    } else {
      console.log(`${colors.red}✗ FAIL${colors.reset}`);
      console.log(`  ${colors.yellow}Description:${colors.reset} ${test.description}`);
      console.log(`  ${colors.yellow}Expected:${colors.reset} ${result.expected}`);
      if (result.error) {
        console.log(`  ${colors.red}Error:${colors.reset} ${result.error}`);
      } else {
        console.log(`  ${colors.yellow}Got:${colors.reset} ${result.result}`);
      }
      failed++;
    }
  }

  console.log(`\n${colors.cyan}═══════════════════════════════════════════════════════════${colors.reset}`);
  console.log(`${colors.green}Passed:${colors.reset} ${passed}/${tests.length}`);
  if (failed > 0) {
    console.log(`${colors.red}Failed:${colors.reset} ${failed}/${tests.length}`);
  }
  console.log(`${colors.cyan}═══════════════════════════════════════════════════════════${colors.reset}\n`);

  process.exit(failed > 0 ? 1 : 0);
}

// Run tests
runAllTests().catch(error => {
  console.error(`${colors.red}Fatal error:${colors.reset}`, error);
  process.exit(1);
});
