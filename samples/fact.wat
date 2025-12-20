(module
  (func $factorial (export "factorial") (param $n i32) (result i32)
    (local $result i32)

    ;; result = 1
    i32.const 1
    local.set $result

    ;; if n == 0 → return 1
    local.get $n
    i32.eqz
    if
      i32.const 1
      return
    end

    ;; Loop
    (loop $loop
      local.get $result
      local.get $n
      i32.mul
      local.set $result

      local.get $n
      i32.const 1
      i32.sub
      local.set $n

      local.get $n
      i32.const 1
      i32.gt_s
      br_if $loop
    )

    local.get $result
  )
)
