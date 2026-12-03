# >>> atcoder-stat >>>
# started_at  = 2026-11-26T01:22:24+09:00
# solved_at   = 2026-11-26T01:24:47+09:00
# duration_ms = 143768
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
a, b = sorted(map(int, input().split()))

if a + 1 == b or (a == 1 and b == 10):
    print("Yes")
else:
    print("No")
