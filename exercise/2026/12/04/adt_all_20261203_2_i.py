# >>> atcoder-stat >>>
# started_at  = 2026-12-03T23:35:37+09:00
# solved_at   = 2026-12-04T10:51:57+09:00
# duration_ms = 40580242
# ac          = true
# editorial   = true
# knowledge   = 3
# translation = 1
# complexity  = 2
# impl        = 1
# verify      = 3
# <<< atcoder-stat <<<
import heapq

N, M = map(int, input().split())
g: list[list[tuple[int, int]]] = [[] for _ in range(N)]

for _ in range(M):
    u, v, w = map(int, input().split())
    u -= 1
    v -= 1
    g[u].append((v, w))
    g[v].append((u, w))


K = int(input())
(*A,) = map(int, input().split())

D = int(input())
(*X,) = map(int, input().split())

# 最短感染日
ans = [-1] * N

# tomorrow[i] := 翌日以降への感染候補の (辺の重み, 頂点)
tomorrow: list[tuple[int, int]] = []

for a in A:
    ans[a - 1] = 0

for a in A:
    for v, w in g[a - 1]:
        if ans[v] == -1:
            heapq.heappush(tomorrow, (w, v))

for day, x in enumerate(X, 1):
    # today[i] := 今日の感染候補の (-感染残距離, 頂点)
    today: list[tuple[int, int]] = []

    while tomorrow and tomorrow[0][0] <= x:
        w, u = heapq.heappop(tomorrow)
        if ans[u] == -1:
            heapq.heappush(today, (-(x - w), u))

    while today:
        remain, u = heapq.heappop(today)
        remain = -remain
        if 0 <= ans[u] <= day:
            continue
        ans[u] = day

        for v, w in g[u]:
            if ans[v] != -1:
                continue
            if remain >= w:
                # まだ今日感染できる
                heapq.heappush(today, (-(remain - w), v))
            else:
                # 翌日以降の感染候補に追加
                heapq.heappush(tomorrow, (w, v))

print(*ans, sep="\n")
