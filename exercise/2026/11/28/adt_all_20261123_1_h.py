# >>> atcoder-stat >>>
# started_at  = 2026-11-28T19:19:31+09:00
# solved_at   = 2026-11-28T19:39:31+09:00
# duration_ms = 1200985
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import math

N = int(input())
(*P,) = map(int, input().split())

# dp[i][j] := i 番目の要素から j 個の要素を選択した時の最大値
INF = float("inf")
dp = [[-INF] * (N + 1) for _ in range(N + 1)]
dp[0][0] = 0
for i in range(N):
    dp[i + 1][0] = dp[i][0]
    for j in range(i + 1, 0, -1):
        dp[i + 1][j] = max(dp[i + 1][j], dp[i][j], dp[i][j - 1] * 0.9 + P[i])

ans = -INF
denom = 1.0
for j in range(1, N + 1):
    ans = max(ans, dp[N][j] / denom - 1200 / math.sqrt(j))
    denom = denom * 0.9 + 1
print(ans)
print(f"[DEBUG] {dp=}")
