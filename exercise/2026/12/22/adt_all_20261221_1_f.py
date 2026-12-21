# >>> atcoder-stat >>>
# started_at  = 2026-12-22T05:05:24+09:00
# solved_at   = 2026-12-22T05:18:45+09:00
# duration_ms = 801503
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import math

A = tuple(map(int, input().split()))
B = tuple(map(int, input().split()))
C = tuple(map(int, input().split()))
D = tuple(map(int, input().split()))

P = tuple[int, ...]


def f(a: P, b: P, c: P, d: P) -> bool:
    """直線 ab に対して、 c, d が同じ半平面に存在するか"""
    xa, ya = a
    xb, yb = b

    if xa == xb:
        return (c[0] - xa) * (d[0] - xa) > 0

    yc = (yb - ya) * (c[0] - xa) / (xb - xa) + ya
    yd = (yb - ya) * (d[0] - xa) / (xb - xa) + ya

    return (c[1] - yc) * (d[1] - yd) > 0


if f(A, C, B, D) or f(B, D, A, C):
    print("No")
else:
    print("Yes")
