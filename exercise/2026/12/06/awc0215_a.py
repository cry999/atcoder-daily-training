# >>> atcoder-stat >>>
# started_at  = 2026-12-06T04:06:41+09:00
# solved_at   = 2026-12-06T04:09:42+09:00
# duration_ms = 181231
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, D, L, R = map(int, input().split())
ans = 0
for _ in range(N):
    x, y = map(int, input().split())
    ans += L * x <= y * D <= R * x
print(ans)
