# >>> atcoder-stat >>>
# started_at  = 2026-12-04T11:32:09+09:00
# solved_at   = 2026-12-04T11:34:45+09:00
# duration_ms = 156878
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
p = {c: v for c, v in zip("RGB", map(int, input().split()))}
C = input()[0]
print(min(v for k, v in p.items() if k != C))
