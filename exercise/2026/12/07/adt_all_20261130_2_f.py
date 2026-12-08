# >>> atcoder-stat >>>
# started_at  = 2026-12-07T18:57:38+09:00
# solved_at   = 2026-12-07T19:04:37+09:00
# duration_ms = 419788
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from sortedcontainers import SortedList

Q = int(input())
S = SortedList()

for _ in range(Q):
    q, *args = map(int, input().split())
    if q == 1:
        x = args[0]
        S.add(x)
    elif q == 2:
        x, c = args
        while x in S and c > 0:
            S.remove(x)
            c -= 1
    else:
        print(S[-1] - S[0])
