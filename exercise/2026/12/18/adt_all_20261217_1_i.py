# >>> atcoder-stat >>>
# started_at  = 2026-12-18T08:41:05+09:00
# solved_at   = 2026-12-18T09:44:19+09:00
# duration_ms = 3794046
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from bisect import bisect_left

N = int(input())
(*P,) = map(int, input().split())

max_p = 0
ans = 0
L = []
for p in P:
    if max_p < p:
        max_p = p
        ans += 1
        continue

    i = bisect_left(L, p)
    if i == len(L):
        L.append(p)
    else:
        L[i] = p
print(ans + len(L))
