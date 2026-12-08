# >>> atcoder-stat >>>
# started_at  = 2026-12-07T18:38:42+09:00
# solved_at   = 2026-12-07T18:44:43+09:00
# duration_ms = 361506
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
T = input()

for i in range(N):
    x, y = S[i], T[i]
    if x == y:
        continue
    if x in "1l" and y in "1l":
        continue
    if x in "0o" and y in "0o":
        continue
    print("No")
    break
else:
    print("Yes")
