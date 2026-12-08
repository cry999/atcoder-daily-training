# >>> atcoder-stat >>>
# started_at  = 2026-12-07T16:41:02+09:00
# solved_at   = 2026-12-07T16:59:10+09:00
# duration_ms = 1088294
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
MOD = 998244353


N, M = map(int, input().split())

d0, d1 = M, 0
ans = d1
for _ in range(2, N + 1):
    ans = ((M - 2) * d1 + (M - 1) * d0) % MOD
    d1, d0 = ans, d1
print(ans)
