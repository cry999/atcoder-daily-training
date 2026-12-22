# >>> atcoder-stat >>>
# started_at  = 2026-12-22T18:12:57+09:00
# solved_at   = 2026-12-22T18:14:50+09:00
# duration_ms = 113827
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
A, B, C, D = map(int, input().split())
if A <= C and D < B:
    print("Yes")
else:
    print("No")
