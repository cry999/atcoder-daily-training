# >>> atcoder-stat >>>
# started_at  = 2026-12-07T23:01:54+09:00
# solved_at   = 2026-12-07T23:34:00+09:00
# duration_ms = 1926116
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
MOD = 998244353


N = int(input())
(*A,) = map(int, input().split())

M = 10**6
inv = [1] * (M + 1)

for i in range(2, M + 1):
    q, r = divmod(MOD, i)
    inv[i] = -q * inv[r] % MOD

S = 1 << 11
MASK = S - 1
# dp[i][s] := i 番目までのダイスから選択したダイスの目の和のとりうる値の状態が s である確率
dp = [0] * S
dp[1] = 1  # ダイスの目の和が 0 にだけ確率 1 でなる

for a in A:
    ndp = [0] * S

    for s in range(S):
        if dp[s] == 0:
            continue

        p = dp[s] * inv[a] % MOD

        # 出目が 1~min(a, 10) の場合
        for x in range(1, min(a, 10) + 1):
            ns = (s | (s << x)) & MASK
            ndp[ns] = (ndp[ns] + p) % MOD

        # 出目が 11~a の場合
        ndp[s] = (ndp[s] + p * max(0, a - 10)) % MOD

    dp = ndp

ans = sum(dp[s] for s in range(S) if s & (1 << 10)) % MOD
print(ans)
