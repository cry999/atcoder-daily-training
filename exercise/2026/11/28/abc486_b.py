# >>> atcoder-stat >>>
# started_at  = 2026-11-28T21:03:15+09:00
# solved_at   = 2026-11-28T21:05:12+09:00
# duration_ms = 117187
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())
A = set(map(int, input().split()))

for _ in range(M):
    x, y = map(int, input().split())
    A.remove(x)
    A.add(y)

print(*sorted(A))
