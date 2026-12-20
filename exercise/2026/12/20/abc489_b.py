# >>> atcoder-stat >>>
# started_at  = 2026-12-20T21:20:02+09:00
# solved_at   = 2026-12-20T21:22:25+09:00
# duration_ms = 143713
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())
s: set[tuple[int, int]] = set()
for _ in range(M):
    a, b = sorted(map(int, input().split()))
    s.add((a, b))
print(len(s))
