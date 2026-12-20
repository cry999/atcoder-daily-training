# >>> atcoder-stat >>>
# started_at  = 2026-12-20T21:22:31+09:00
# solved_at   = 2026-12-20T21:49:02+09:00
# duration_ms = 1591208
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from bisect import bisect_left, bisect_right

N, Q = map(int, input().split())

L, R = [0] * N, [0] * N
for i in range(N):
    L[i], R[i] = map(int, input().split())

L.sort()
R.sort()

for _ in range(Q):
    s, t = map(int, input().split())

    ans = bisect_right(R, s) + N - bisect_left(L, t)
    print(ans)
