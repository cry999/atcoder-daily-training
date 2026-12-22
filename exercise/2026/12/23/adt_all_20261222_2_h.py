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

    # gg: (高橋くんのいる頂点, 青木くんのいる頂点) の組みを頂点とするグラフ
    gg: list[list[int]] = [[] for _ in range(N * N)]
    for p in range(N * N):
        u, v = divmod(p, N)  # u: takahashi, v : aoki
        if C[u] == C[v]:
            # 同じ色の頂点にいるのは NG なのでスキップ
            continue

        for nu in g[u]:
            for nv in g[v]:
                if C[nu] == C[nv]:
                    continue
                q = nu * N + nv
                gg[p].append(q)

    # gg で (1, N) から (N, 1) までの最短距離を求める
    queue = [N - 1]
    dist = [-1] * (N * N)
    dist[N - 1] = 0
    for p in queue:
        u, v = divmod(p, N)

        for np in gg[p]:
            if dist[np] != -1:
                continue
            dist[np] = dist[p] + 1
            queue.append(np)
    print(dist[N * (N - 1)])
