# >>> atcoder-stat >>>
# started_at  = 2026-12-05T21:53:22+09:00
# solved_at   = 2026-12-05T22:11:21+09:00
# duration_ms = 1079769
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, K = map(int, input().split())

g: list[list[int]] = [[] for _ in range(N)]
for _ in range(N - 1):
    u, v = map(int, input().split())
    u -= 1
    v -= 1
    g[u].append(v)
    g[v].append(u)

(*C,) = map(int, input().split())

parent = [-1] * N
order = [0]

for v in order:
    for u in g[v]:
        if u == parent[v]:
            continue
        parent[u] = v
        order.append(u)

dp = [[0, 0] for _ in range(N)]

for v in reversed(order):
    base = 0
    diff: list[int] = []

    for u in g[v]:
        if u == parent[v]:
            continue

        base += dp[u][1]
        diff.append(dp[u][0] - dp[u][1])

    diff.sort()

    # 子への辺を0本担当する場合
    dp[v][0] = base
    dp[v][1] = base + C[v]

    prefix = 0

    for x, d in enumerate(diff, 1):
        prefix += d

        dp[v][0] = min(
            dp[v][0],
            base + prefix + C[v] * ((x + K - 1) // K),
        )

        dp[v][1] = min(
            dp[v][1],
            base + prefix + C[v] * ((x + K) // K),
        )

print(dp[0][0])
