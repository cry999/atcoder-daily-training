# >>> atcoder-stat >>>
# started_at  = 2026-12-24T05:21:32+09:00
# solved_at   = 2026-12-24T05:27:37+09:00
# duration_ms = 365469
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import bisect

N, Q = map(int, input().split())
(*A,) = map(int, input().split())
A.sort(reverse=True)

for _ in range(Q):
    x = int(input())
    print(bisect.bisect_right(A, -x, key=lambda x: -x))
