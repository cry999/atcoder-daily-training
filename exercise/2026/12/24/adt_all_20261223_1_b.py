# >>> atcoder-stat >>>
# started_at  = 2026-12-24T04:52:50+09:00
# solved_at   = 2026-12-24T04:54:11+09:00
# duration_ms = 81053
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())
x = M
ans = 0
while x:
    x = N % x
    ans += 1
print(ans)
