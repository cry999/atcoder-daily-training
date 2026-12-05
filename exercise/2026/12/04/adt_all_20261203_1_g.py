# >>> atcoder-stat >>>
# started_at  = 2026-12-04T12:25:07+09:00
# solved_at   = 2026-12-04T12:43:04+09:00
# duration_ms = 1077955
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import math

N = int(input())
lo, hi = 0, N + 1
while hi - lo > 1:
    x = (lo + hi) // 2
    if x**3 <= N:
        lo = x
    else:
        hi = x
N3 = lo

for d in range(1, N3 + 1):
    d3 = d**3
    if d3 > 4 * N:
        print(-1)
        break

    if (4 * N - d3) % (3 * d) != 0:
        continue

    m = math.isqrt((4 * N - d3) // (3 * d))
    if m * m != (4 * N - d3) // (3 * d):
        continue

    if (m - d) % 2 != 0:
        continue

    y = (m - d) // 2
    x = y + d
    if x > 0 and y > 0:
        print(x, y)
        break
else:
    print(-1)
