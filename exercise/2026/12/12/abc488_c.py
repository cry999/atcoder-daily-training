# >>> atcoder-stat >>>
# started_at  = 2026-12-12T21:03:46+09:00
# solved_at   = 2026-12-12T21:07:35+09:00
# duration_ms = 229092
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
S = input()

K = S.count("1")
prefix = [0] * (N + 1)
for i in range(N):
    prefix[i + 1] = prefix[i] + (S[i] == "1")

ans = N
for i in range(N - K + 1):
    # [i, i+K) の中に 1 を閉じ込めるのに必要な操作回数
    # <-> [i, i+K) のなかに 0 がいくつあるか
    n1 = prefix[i + K] - prefix[i]
    n0 = K - n1
    ans = min(ans, n0)
print(ans)
