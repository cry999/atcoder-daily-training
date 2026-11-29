# >>> atcoder-stat >>>
# started_at  = 2026-11-28T17:38:48+09:00
# solved_at   = 2026-11-28T17:42:44+09:00
# duration_ms = 236187
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, W = map(int, input().split())
S = [tuple(map(int, input().split())) for _ in range(N)]

ans = 0
for s in range(1 << N):
    w = sum(S[i][1] for i in range(N) if s & (1 << i))
    o = sum(S[i][0] for i in range(N) if s & (1 << i))

    if w <= W:
        ans = max(ans, o)
print(ans)
