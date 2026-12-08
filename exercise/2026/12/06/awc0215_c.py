# >>> atcoder-stat >>>
# started_at  = 2026-12-06T04:15:10+09:00
# solved_at   = 2026-12-06T04:21:00+09:00
# duration_ms = 350147
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
(*V,) = map(int, input().split())

t = 0
a = sum(V)
ans = 10**18

for i in range(N - 1):
    t += V[i]
    a -= V[i]
    ans = min(ans, abs(t + V[i + 1] // 2 - a - V[i] // 2))

print(ans)
