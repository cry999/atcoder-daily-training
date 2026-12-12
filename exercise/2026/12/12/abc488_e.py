# >>> atcoder-stat >>>
# started_at  = 2026-12-12T21:45:49+09:00
# solved_at   = 2026-12-12T22:00:19+09:00
# duration_ms = 870041
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from atcoder.fenwicktree import FenwickTree  # pyright: ignore[reportMissingTypeStubs]

N, K = map(int, input().split())
(*A,) = map(int, input().split())

# 考察
# 1. 「X 以下の平均値を持つ部分列が K 個以上あるか？」を二分探索すれば良さそう
# 2. 「X 以下の平均値を持つ部分列」を O(N) くらいで数えたい
# 3. sum(A[i]) / M <= X <-> sum(A[i] - X) <= 0
# 4. A[i] は部分列なので、A[i] - X に関する prefix sum を持つと、
#   sum(A[i] - X) <= 0 <-> prefix[r] - prefix[l-1] <= 0 <-> prefix[r] <= prefix[l-1]
# 5. 即ち l <= r かつ prefix[l-1] >= prefix[r] となる (l, r) の数 = 転倒数を数えれば良い

# 毎回累積和を考えるのも手間なので、A[i] の prefix だけ持って、X ごとに補正を入れる
prefix = [0] * (N + 1)
for i in range(N):
    prefix[i + 1] = prefix[i] + A[i]

lo, hi = min(A), max(A) + 1
while hi - lo > 1:
    x = (lo + hi) // 2

    # x で補正した prefix
    s = [prefix[i] - i * x for i in range(N + 1)]

    # 座標圧縮
    cmp = {v: i for i, v in enumerate(sorted(set(s)))}
    m = len(cmp)

    bit = FenwickTree(m)
    cnt = 0

    for i in range(N + 1):
        j = cmp[s[i]]

        cnt += i - bit.sum(0, j + 1)  # pyright: ignore[reportAny]
        bit.add(j, 1)

    if cnt >= K:
        hi = x
    else:
        lo = x

print(lo)
