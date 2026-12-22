# >>> atcoder-stat >>>
# started_at  = 2026-12-22T06:29:17+09:00
# solved_at   = 2026-12-22T11:29:43+09:00
# duration_ms = 18026479
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
X, Y = map(int, input().split())

INF = 10**18
dp = [[INF] * (Y + 1) for _ in range(X + 1)]
dp[0][0] = 0

for _ in range(N):
    a, b = map(int, input().split())

    ndp = [row[:] for row in dp]
    for x in range(X + 1):
        for y in range(Y + 1):
            nx, ny = min(X, x + a), min(Y, y + b)
            ndp[nx][ny] = min(ndp[nx][ny], dp[x][y] + 1)
    dp = ndp

print(f"[DEBUG] {dp=}")
if dp[X][Y] == INF:
    print(-1)
else:
    print(dp[X][Y])
