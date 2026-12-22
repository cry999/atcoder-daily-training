# >>> atcoder-stat >>>
# started_at  = 2026-12-22T16:46:52+09:00
# solved_at   = 2026-12-22T16:54:08+09:00
# duration_ms = 436589
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, Q = map(int, input().split())
versions = [1] * (N + 1)
versions[0] = 0
for _ in range(Q):
    x, y = map(int, input().split())

    lo, hi = 0, x
    while hi - lo > 1:
        mid = (lo + hi) // 2
        if versions[mid] == 0:
            lo = mid
        else:
            hi = mid

    upd = 0
    for i in range(hi, x + 1):
        upd += versions[i]
        versions[i] = 0

    versions[y] += upd
    print(upd)
