# >>> atcoder-stat >>>
# started_at  = 2026-12-07T16:59:15+09:00
# solved_at   = 2026-12-07T18:14:11+09:00
# duration_ms = 4496506
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from atcoder.segtree import SegTree

N, Q = map(int, input().split())
P = [tuple(map(int, input().split())) for _ in range(N)]

INF = 10**18
SIGNS = [(1, 1), (1, -1), (-1, 1), (-1, -1)]

segs = [SegTree(max, -INF, [a * x + b * y for x, y in P]) for a, b in SIGNS]
for _ in range(Q):
    q, *args = map(int, input().split())

    if q == 1:
        i, x, y = args
        for j, (a, b) in enumerate(SIGNS):
            segs[j].set(i - 1, a * x + b * y)
    else:
        l, r, x, y = args

        print(
            max(
                segs[j].prod(l - 1, r) - (a * x + b * y)
                for j, (a, b) in enumerate(SIGNS)
            )
        )
