# >>> atcoder-stat >>>
# started_at  = 2026-12-22T18:36:35+09:00
# solved_at   = 2026-12-23T03:58:51+09:00
# duration_ms = 33736294
# ac          = true
# editorial   = false
# knowledge   = 2
# translation = 2
# complexity  = 2
# impl        = 3
# verify      = 2
# <<< atcoder-stat <<<
T = int(input())
for _ in range(T):
    N, M = map(int, input().split())
    (*C,) = map(int, input().split())

    g: list[list[int]] = [[] for _ in range(N)]
    for _ in range(M):
        u, v = map(int, input().split())
        u -= 1
        v -= 1
        g[u].append(v)
        g[v].append(u)

    if C[0] == C[N - 1]:
        print(-1)
        continue

    # gg で (1, N) から (N, 1) までの最短距離を求める
    queue = [N - 1]
    dist = [-1] * (N * N)
    dist[N - 1] = 0
    for p in queue:
        u, v = divmod(p, N)

        for nu in g[u]:
            for nv in g[v]:
                if C[nu] == C[nv]:
                    continue
                q = nu * N + nv
                if dist[q] != -1:
                    continue
                dist[q] = dist[p] + 1
                queue.append(q)
    print(dist[N * (N - 1)])
