# >>> atcoder-stat >>>
# started_at  = 2026-12-05T21:00:17+09:00
# solved_at   = 2026-12-05T21:01:47+09:00
# duration_ms = 90701
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
A, B = map(int, input().split())
if A * 2.54 < B:
    print("B")
else:
    print("A")
