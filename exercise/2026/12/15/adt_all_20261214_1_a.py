# >>> atcoder-stat >>>
# started_at  = 2026-12-15T03:56:03+09:00
# solved_at   = 2026-12-15T04:09:43+09:00
# duration_ms = 820653
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, S, K = map(int, input().split())

p = sum(p * q for p, q in [map(int, input().split()) for _ in range(N)])
print(p + (p < S) * K)
