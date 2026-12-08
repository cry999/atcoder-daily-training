# >>> atcoder-stat >>>
# started_at  = 2026-12-07T21:32:16+09:00
# solved_at   = 2026-12-07T23:01:47+09:00
# duration_ms = 5371194
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import math

N, M = map(int, input().split())
C = [0] * N
P = [0] * N
S: list[list[int]] = [[] for _ in range(N)]
for i in range(N):
    C[i], P[i], *S[i] = map(int, input().split())

# dp[m] := あと m ポイント以上取得する必要がある状態からの支払う金額の期待値
dp = [math.inf] * (M + 1)
dp[0] = 0

for m in range(M):
    for i in range(N):
        e = C[i] + sum(dp[max(0, m + 1 - s)] for s in S[i] if s != 0) / P[i]
        z = sum(s == 0 for s in S[i])

        dp[m + 1] = min(dp[m + 1], e * P[i] / (P[i] - z))
print(f"[DEBUG] {dp=}")
print(dp[M])
