# >>> atcoder-stat >>>
# started_at  = 2026-12-22T11:29:49+09:00
# solved_at   = 2026-12-22T12:42:58+09:00
# duration_ms = 4389719
# ac          = true
# editorial   = true
# knowledge   = 3
# translation = 1
# complexity  = 2
# impl        = 1
# verify      = 2
# <<< atcoder-stat <<<
N, D = map(int, input().split())
(*W,) = map(int, input().split())

S = 1 << N
M = sum(W) / D
INF = 10.0**18

# dp[s][d] := 部分集合 s を k 個の袋に分けて入れるときの sum((D*y[i] - sum(W))^2)
#            の最小値
dp = [[INF] * (D + 1) for _ in range(S)]
dp[0][0] = 0
for s in range(S):
    dp[s][1] = (sum(W[i] for i in range(N) if s & (1 << i)) - M) ** 2


for s in range(S):
    K = min(s.bit_count(), D)
    t = s
    while t:
        t = (t - 1) & s
        for k in range(K):
            dp[s][k + 1] = min(dp[s][k + 1], dp[s ^ t][k] + dp[t][1])
print(dp[S - 1][D] / D)
