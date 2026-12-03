# >>> atcoder-stat >>>
# started_at  = 2026-11-26T02:39:25+09:00
# solved_at   = 2026-11-26T02:44:58+09:00
# duration_ms = 333480
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import sys

S = input()
T = input()

i, j = 0, 0
ans = 0
while i < len(S) and j < len(T):
    if S[i] == T[j]:
        i += 1
        j += 1
    elif S[i] == "A":
        i += 1
        ans += 1
    elif T[j] == "A":
        j += 1
        ans += 1
    else:
        print(-1)
        sys.exit()

while i < len(S):
    if S[i] != "A":
        print(-1)
        sys.exit()
    i += 1
    ans += 1

while j < len(T):
    if T[j] != "A":
        print(-1)
        sys.exit()
    j += 1
    ans += 1

print(ans)
