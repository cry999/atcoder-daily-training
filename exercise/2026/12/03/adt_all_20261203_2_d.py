# >>> atcoder-stat >>>
# started_at  = 2026-12-03T18:27:07+09:00
# solved_at   = 2026-12-03T18:30:38+09:00
# duration_ms = 211490
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
S = input()

ans = 0
for d in range(len(S)):
    for i in range(len(S)):
        j = i + d
        if j >= len(S):
            break
        k = j + d
        if k >= len(S):
            break

        if S[i] == "A" and S[j] == "B" and S[k] == "C":
            ans += 1
print(ans)
