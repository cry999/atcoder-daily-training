# >>> atcoder-stat >>>
# started_at  = 2026-12-07T18:44:47+09:00
# solved_at   = 2026-12-07T18:47:46+09:00
# duration_ms = 179486
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
S = list(input())
T = list(input())
N = len(S)

op = 0
for i in range(N):
    if S[i] == T[i]:
        continue
    if i + 1 < N and S[i] == T[i + 1] and S[i + 1] == T[i]:
        op += 1
        S[i], S[i + 1] = S[i + 1], S[i]
        continue
    op = 100
    break

print(["No", "Yes"][op <= 1])
