# >>> atcoder-stat >>>
# started_at  = 2026-12-24T04:54:20+09:00
# solved_at   = 2026-12-24T04:56:18+09:00
# duration_ms = 60000
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, K = map(int, input().split())
ans = 0
for n in range(1, N + 1):
    s = 0
    while n > 0:
        s += n % 10
        n //= 10
    ans += s == K
print(ans)
