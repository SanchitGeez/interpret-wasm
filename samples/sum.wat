(module
  (func (export "sum") (param i32) (result i32)
    (local i32 i32)
    ;; locals: 0=input(n), 1=i, 2=acc

    ;; FIX: Push value first, then set local
    i32.const 1
    local.set 1

    i32.const 0
    local.set 2

    block ;; break target
      loop
        local.get 1
        local.get 0
        i32.gt_s
        br_if 1 ;; break if i > n

        local.get 2
        local.get 1
        i32.add
        local.set 2 ;; acc += i

        local.get 1
        i32.const 1
        i32.add
        local.set 1 ;; i++

        br 0 ;; continue loop
      end
    end
    local.get 2
  )
)