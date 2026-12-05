# >>> atcoder-stat >>>
# started_at  = 2026-12-04T12:12:11+09:00
# solved_at   = 2026-12-04T12:25:00+09:00
# duration_ms = 769023
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import sys

sys.setrecursionlimit(10**6)

N = int(input())
g: list[list[int]] = [[] for _ in range(N)]
T = [0] * N
for i in range(N):
    T[i], _, *nodes = map(int, input().split())
    for v in nodes:
        g[i].append(v - 1)

acquired = [False] * N


def dfs(u: int) -> int:
    if acquired[u]:
        return 0

    res = T[u]
    for v in g[u]:
        res += dfs(v)
    acquired[u] = True
    return res


print(dfs(N - 1))
