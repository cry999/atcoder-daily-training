# >>> atcoder-stat >>>
# started_at  = 2026-12-15T04:09:49+09:00
# solved_at   = 2026-12-15T04:19:09+09:00
# duration_ms = 560227
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
A, B = map(int, input().split())
print(["No", "Yes"][A % 3 != 0 and A + 1 == B])
