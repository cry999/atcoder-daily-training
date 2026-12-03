INF = 10**18


N, M = map(int, input().split())
V = N + 1

dist = [[INF] * V for _ in range(V)]
for i in range(V):
    dist[i][i] = 0

for _ in range(M):
    a, b, c = map(int, input().split())
    a -= 1
    b -= 1
    c *= 2
    if c < dist[a][b]:
        dist[a][b] = dist[b][a] = c

K, T = map(int, input().split())
(*D,) = map(int, input().split())
for d in D:
    d -= 1
    dist[d][N] = dist[N][d] = T

for k in range(V):
    for i in range(V):
        for j in range(V):
            dist[i][j] = min(dist[i][j], dist[i][k] + dist[k][j])

ans = sum(dist[i][j] for i in range(N) for j in range(i + 1, N) if dist[i][j] < INF)


def add_edge(x: int, y: int, t: int) -> int:
    """差分を返す"""

    if dist[x][y] <= t:
        return 0

    diff = 0
    for i in range(V):
        for j in range(i + 1, V):
            new = min(dist[i][x] + t + dist[y][j], dist[i][y] + t + dist[x][j])
            if dist[i][j] > new:
                if i < N and j < N:
                    if dist[i][j] >= INF:
                        diff += -new
                    else:
                        diff += dist[i][j] - new
                dist[i][j] = dist[j][i] = new
    return diff


Q = int(input())
for _ in range(Q):
    q, *args = map(int, input().split())
    if q == 1:
        x, y, t = args
        ans -= add_edge(x - 1, y - 1, 2 * t)

    elif q == 2:
        x = args[0] - 1
        ans -= add_edge(x, N, T)

    else:
        print(ans)
