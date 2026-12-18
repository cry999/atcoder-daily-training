# >>> atcoder-stat >>>
# started_at  = 2026-12-18T06:53:39+09:00
# solved_at   = 2026-12-18T07:40:34+09:00
# duration_ms = 2815739
# ac          = true
# editorial   = true
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
MOD = 998244353


T = int(input())
for _ in range(T):
    N = int(input())
    S = [ord(c) - ord("A") for c in input()]

    M = (N + 1) // 2

    # dp[i][less] := 文字 t を i 文字目まで決めて、less = True なら t[:i] < s[:i]
    # が確定している場合の数、less = False なら t[:i] == s[:i] の場合の数
    dp = [[0] * 2 for _ in range(M + 1)]
    dp[0][0] = 1

    for i in range(M):
        dp[i + 1][1] += dp[i][1] * 26
        dp[i + 1][1] += dp[i][0] * S[i]
        dp[i + 1][1] %= MOD

        dp[i + 1][0] += dp[i][0]
        dp[i + 1][0] %= MOD

    # 前半より小さいことが確定している文字列は全部答え
    ans = dp[M][1]

    # 前半と同じ文字列の場合は、後半の文字列より大きくならないことをチェックする必要がある
    i, j = N // 2 - 1, M
    while i >= 0:
        if S[i] < S[j]:
            ans += dp[M][0]
            break
        if S[i] > S[j]:
            break
        i -= 1
        j += 1
    else:
        ans += dp[M][0]

    print(ans % MOD)
