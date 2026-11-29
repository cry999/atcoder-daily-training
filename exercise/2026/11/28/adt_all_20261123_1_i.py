# >>> atcoder-stat >>>
# started_at  = 2026-11-28T19:33:16+09:00
# <<< atcoder-stat <<<
MOD = 998244353

N, D = map(int, input().split())
(*P,) = map(int, input().split())
(*Q,) = map(int, input().split())

# dp[i][d] := i 番目の要素までを利用してマンハッタン距離が d 以下になる場合の数
dp = [[0] * (D + 1) for _ in range(N + 1)]
dp[0][0] = 1

for i in range(N):
    p, q = P[i], Q[i]
    for d in range(D + 1):
        for r in range(min(p, q), max(p, q) + 1):
            if d + r > D:
                break
            dp[i + 1][d + r] += dp[i][d]
            dp[i + 1][d + r] %= MOD
        if d + 1 <= D:
            dp[i + 1][d + 1] += dp[i][d]
            dp[i + 1][d + 1] %= MOD

print(sum(dp[N]) % MOD)
