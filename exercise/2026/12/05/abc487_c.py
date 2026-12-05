# >>> atcoder-stat >>>
# started_at  = 2026-12-05T21:10:57+09:00
# solved_at   = 2026-12-05T21:17:09+09:00
# duration_ms = 372793
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
A = [list(map(int, input().split())) for _ in range(N)]

q = [(0, 0)]
dist = [[-1] * N for _ in range(N)]
dist[0][0] = 1
DIRS = [(1, 0), (0, 1), (-1, 0), (0, -1)]
for i, j in q:
    for di, dj in DIRS:
        ni, nj = i + di, j + dj
        if not (0 <= ni < N and 0 <= nj < N):
            continue
        if dist[ni][nj] != -1:
            continue
        if (i + j) % 2 == 0 and A[i][j] <= A[ni][nj]:
            continue
        if (i + j) % 2 == 1 and A[i][j] >= A[ni][nj]:
            continue
        dist[ni][nj] = dist[i][j] + 1
        q.append((ni, nj))

print(dist[N - 1][N - 1])
