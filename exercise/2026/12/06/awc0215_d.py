# >>> atcoder-stat >>>
# started_at  = 2026-12-06T04:21:06+09:00
# solved_at   = 2026-12-06T04:30:40+09:00
# duration_ms = 574729
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import heapq

N, M = map(int, input().split())
(*A,) = map(int, input().split())

g: list[list[tuple[int, int]]] = [[] for _ in range(N)]
for _ in range(M):
    u, v, c = map(int, input().split())
    u -= 1
    v -= 1
    g[u].append((v, c))
    g[v].append((u, c))

events: list[tuple[int, int]] = []
for i in range(N):
    events.append((A[i], i))
heapq.heapify(events)

ans = [-1] * N
while events:
    t, u = heapq.heappop(events)
    print(f"[DEBUG] {t=}, {u=}, {ans=}")
    if 0 <= ans[u] <= t:
        continue
    ans[u] = t

    for v, c in g[u]:
        if 0 <= ans[v] <= t + c:
            continue
        heapq.heappush(events, (t + c, v))

print(*ans)
