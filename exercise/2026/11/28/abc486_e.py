# >>> atcoder-stat >>>
# started_at  = 2026-11-28T21:24:56+09:00
# solved_at   = 2026-11-28T21:52:08+09:00
# duration_ms = 1632155
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 2
# complexity  = 3
# impl        = 2
# verify      = 3
# <<< atcoder-stat <<<
from itertools import groupby

T = int(input())
for _ in range(T):
    N, M = map(int, input().split())
    edges = sorted(
        [tuple(map(int, input().split())) for _ in range(M)],
        key=lambda e: e[2],
    )
    dp = [0] * (N + 1)

    for c, g in groupby(edges, key=lambda e: e[2]):
        ndp: dict[int, int] = {}
        for u, v, _ in g:
            ndp[v] = max(ndp.get(v, 0), dp[u] + c)
            ndp[u] = max(ndp.get(u, 0), dp[v] + c)

        for u, value in ndp.items():
            dp[u] = max(dp[u], value)

    print(max(dp))
