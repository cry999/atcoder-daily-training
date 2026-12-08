# >>> atcoder-stat >>>
# started_at  = 2026-12-07T15:42:57+09:00
# solved_at   = 2026-12-07T15:44:50+09:00
# duration_ms = 113585
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
S = input()
T = input()
N = len(S)
M = len(T)
if N <= M and all(S[i] == T[i] for i in range(N)):
    print("Yes")
else:
    print("No")
