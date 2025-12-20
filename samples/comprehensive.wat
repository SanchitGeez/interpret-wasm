;; Statistics Calculator with Array Processing
;; This module demonstrates all WASM sections while computing statistics
;; on an array of numbers: sum, count, min, max, and average

(module
  ;; ===== IMPORT SECTION (Section 2) =====
  ;; Import a logging function from JavaScript environment
  (import "env" "print_result" (func $print_result (param i32)))

  ;; ===== TABLE SECTION (Section 4) =====
  ;; Function table for indirect calls to different operations
  ;; Index 0: compute_min, Index 1: compute_max, Index 2: compute_sum
  (table 3 funcref)

  ;; ===== MEMORY SECTION (Section 5) =====
  ;; Linear memory to store array of numbers
  ;; 1 page = 64KB, enough for our data
  (memory 1)

  ;; ===== GLOBAL SECTION (Section 6) =====
  ;; Statistics tracking globals
  (global $array_count (mut i32) (i32.const 0))      ;; number of elements processed
  (global $running_sum (mut i32) (i32.const 0))      ;; running sum
  (global $current_min (mut i32) (i32.const 2147483647))  ;; min value (start with i32 max)
  (global $current_max (mut i32) (i32.const -2147483648)) ;; max value (start with i32 min)
  (global $array_start i32 (i32.const 100))          ;; where array starts in memory (const)

  ;; ===== FUNCTION SECTION (Section 3) & CODE SECTION (Section 10) =====

  ;; Helper: compute minimum of two values
  (func $compute_min (param $a i32) (param $b i32) (result i32)
    local.get $a
    local.get $b
    i32.lt_s
    if (result i32)
      local.get $a
    else
      local.get $b
    end
  )

  ;; Helper: compute maximum of two values
  (func $compute_max (param $a i32) (param $b i32) (result i32)
    local.get $a
    local.get $b
    i32.gt_s
    if (result i32)
      local.get $a
    else
      local.get $b
    end
  )

  ;; Helper: compute sum of two values
  (func $compute_sum (param $a i32) (param $b i32) (result i32)
    local.get $a
    local.get $b
    i32.add
  )

  ;; Process a single number from the array at given index
  (func $process_number (param $index i32)
    (local $value i32)
    (local $offset i32)

    ;; Calculate memory offset: array_start + (index * 4)
    global.get $array_start
    local.get $index
    i32.const 4
    i32.mul
    i32.add
    local.set $offset

    ;; Load value from memory
    local.get $offset
    i32.load
    local.set $value

    ;; Update sum
    global.get $running_sum
    local.get $value
    i32.add
    global.set $running_sum

    ;; Update min
    global.get $current_min
    local.get $value
    call $compute_min
    global.set $current_min

    ;; Update max
    global.get $current_max
    local.get $value
    call $compute_max
    global.set $current_max

    ;; Increment count
    global.get $array_count
    i32.const 1
    i32.add
    global.set $array_count
  )

  ;; Main function: process entire array and compute statistics
  (func $process_array (param $num_elements i32) (result i32)
    (local $i i32)

    ;; Reset statistics
    i32.const 0
    global.set $array_count
    i32.const 0
    global.set $running_sum
    i32.const 2147483647
    global.set $current_min
    i32.const -2147483648
    global.set $current_max

    ;; Loop through array
    i32.const 0
    local.set $i

    loop $process_loop
      ;; Process current element
      local.get $i
      call $process_number

      ;; Increment index
      local.get $i
      i32.const 1
      i32.add
      local.set $i

      ;; Continue if i < num_elements
      local.get $i
      local.get $num_elements
      i32.lt_s
      br_if $process_loop
    end

    ;; Return sum
    global.get $running_sum
  )

  ;; Get average of processed numbers
  (func $get_average (result i32)
    global.get $running_sum
    global.get $array_count
    i32.div_s
  )

  ;; Initialization function (runs on module load)
  (func $init
    ;; Process the pre-loaded array (8 elements)
    i32.const 8
    call $process_array

    ;; Print the sum result
    call $print_result
  )

  ;; ===== START SECTION (Section 8) =====
  ;; Auto-run initialization when module loads
  (start $init)

  ;; ===== EXPORT SECTION (Section 7) =====
  (export "process_array" (func $process_array))
  (export "get_sum" (global $running_sum))
  (export "get_min" (global $current_min))
  (export "get_max" (global $current_max))
  (export "get_count" (global $array_count))
  (export "get_average" (func $get_average))
  (export "memory" (memory 0))
  (export "operations" (table 0))

  ;; ===== ELEMENT SECTION (Section 9) =====
  ;; Initialize function table with operation functions
  ;; This allows indirect calls: call_indirect (type) (table_index)
  (elem (i32.const 0) $compute_min $compute_max $compute_sum)

  ;; ===== DATA SECTION (Section 11) =====
  ;; Pre-load array with test data at offset 100
  ;; Array: [5, 12, 3, 8, 15, 1, 20, 7]
  ;; Each i32 is 4 bytes, little-endian format
  (data (i32.const 100) "\05\00\00\00")  ;; 5
  (data (i32.const 104) "\0c\00\00\00")  ;; 12
  (data (i32.const 108) "\03\00\00\00")  ;; 3
  (data (i32.const 112) "\08\00\00\00")  ;; 8
  (data (i32.const 116) "\0f\00\00\00")  ;; 15
  (data (i32.const 120) "\01\00\00\00")  ;; 1
  (data (i32.const 124) "\14\00\00\00")  ;; 20
  (data (i32.const 128) "\07\00\00\00")  ;; 7
  ;; Sum: 71, Min: 1, Max: 20, Avg: 8 (rounded down)
)
