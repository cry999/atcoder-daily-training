# >>> atcoder-stat >>>
# started_at  = 2026-12-15T04:22:00+09:00
# solved_at   = 2026-12-15T04:27:12+09:00
# duration_ms = 312665
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from itertools import accumulate

N, M, T = map(int, input().split())
(*A,) = map(int, input().split())
for _ in range(M):
    x, y = map(int, input().split())
    A[x - 1] -= y
print(["No", "Yes"][all(t < T for t in accumulate(A))])
