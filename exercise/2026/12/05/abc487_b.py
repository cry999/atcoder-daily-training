# >>> atcoder-stat >>>
# started_at  = 2026-12-05T21:01:53+09:00
# solved_at   = 2026-12-05T21:10:51+09:00
# duration_ms = 538992
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
A, B = map(int, input().split())
if B >= 2 * A:
    print(-1)
else:
    print(1 + ((A - 1) // (2 * A - B)).bit_length())
