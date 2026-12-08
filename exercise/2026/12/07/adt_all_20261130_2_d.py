# >>> atcoder-stat >>>
# started_at  = 2026-12-07T18:47:55+09:00
# solved_at   = 2026-12-07T18:52:46+09:00
# duration_ms = 291549
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
S = input()
N = len(S)

ans = 1
for i in range(N):
    for j in range(i, N):
        l, r = i, j
        while l <= r and S[l] == S[r]:
            l += 1
            r -= 1
        if r < l:
            ans = max(ans, j - i + 1)
print(ans)
