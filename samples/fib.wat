(module
  (func (export "fib") (param i32) (result i32)
    (local i32 i32 i32)
    ;; locals: n, a, b, temp
    i32.const 0
    local.set 1   ;; a = 0
    i32.const 1
    local.set 2   ;; b = 1
    block
      loop
        local.get 0
        i32.const 0
        i32.eq
        br_if 1 ;; if n==0 break
        local.get 2
        local.get 1
        i32.add
        local.set 3 ;; temp = a+b
        local.get 2
        local.set 1 ;; a=b
        local.get 3
        local.set 2 ;; b=temp
        local.get 0
        i32.const 1
        i32.sub
        local.set 0 ;; n--
        br 0
      end
    end
    local.get 1))
