# >>> atcoder-stat >>>
# started_at  = 2026-11-28T21:12:17+09:00
# solved_at   = 2026-11-28T21:24:51+09:00
# duration_ms = 754830
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())

INF = 10**18
dp = [INF] * (N + 1)
dp[0] = 0

for i in range(N - 1):
    l, p = map(int, input().split())

    for j in range(N, l - 1, -1):
        print(f"[DEBUG] {i=} {j=}")
        dp[j] = min(dp[j], dp[j - 1] + p)
    print(f"[DEBUG] {dp=}")


l, p = map(int, input().split())
print(dp[l - 1] + p if l <= N and dp[l - 1] != INF else -1)
