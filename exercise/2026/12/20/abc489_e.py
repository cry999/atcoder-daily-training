# >>> atcoder-stat >>>
# started_at  = 2026-12-20T22:02:36+09:00
# solved_at   = 2026-12-20T22:22:06+09:00
# duration_ms = 1170035
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from bisect import bisect_right

from atcoder.fenwicktree import FenwickTree

N, M = map(int, input().split())

plans: list[tuple[int, int]] = []
for _ in range(N):
    s, l = map(int, input().split())
    plans.append((s, s + l))

x = sorted({s for s, _ in plans})
comp = {s: i for i, s in enumerate(x)}

bit = FenwickTree(len(x))
sorted_by_start = sorted(plans, key=lambda p: p[0], reverse=True)
sorted_by_end = sorted(plans, key=lambda p: p[1], reverse=True)

j = 0
ans = 0
for s, e in sorted_by_start:
    while j < len(sorted_by_end) and sorted_by_end[j][1] >= s + M:
        bit.add(comp[sorted_by_end[j][0]], 1)
        j += 1

    ans += bit.sum(
        bisect_right(x, s),
        bisect_right(x, e),
    )
print(ans)
