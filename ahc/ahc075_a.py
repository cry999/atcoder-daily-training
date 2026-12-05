import random
from bisect import bisect_left
from itertools import accumulate

N, S = map(int, input().split())

KMAX = 1 << 20
random.seed(42)

best_score = abs((1 << N) - S)
best_a = [1] * N
best_k = N


def g(A: list[int], k: int, h: int):
    r, w = len(A), sum(A)

    for i in range(r, N):
        if (h >> i) & 1:
            a = 1 if w == k else w - k
            k = k + 1 if w == k else w
        else:
            a = k + 1

        A.append(a)
        w += a

    return k, w, A


targets = [
    (t, rev) for t, rev in [(S, False), ((1 << N) - S, True)] if 1 <= t <= (1 << N)
]


def eval(A: list[int], dp: list[int], exhaustive: bool):
    global best_score, best_a, best_k

    r, W = len(A), len(dp) - 1
    C = list(accumulate(dp))

    for t, rev in targets:
        h = ((t - 1) >> r) << r
        rem = t - h

        j = bisect_left(C, rem)
        cand = list(range(W + 1)) if exhaustive else [j - 1, j]

        for k0 in cand:
            if not 0 <= k0 <= W:
                continue

            score = abs(rem - C[k0])
            if score >= best_score:
                continue

            k, w, arr = g(A[:], k0, h)
            if rev:
                k = w - k - 1
            if k == 0:
                k, arr = 1, [2 * a for a in arr]

            if not 1 <= k <= KMAX:
                continue

            arr = [min(a, k + 1) for a in arr]
            if max(arr, default=0) > KMAX:
                continue

            best_score, best_a, best_k = score, arr, k


def update_dp(dp: list[int], a: int) -> list[int]:
    ndp = dp + [0] * a
    for i, v in enumerate(dp):
        ndp[i + a] += v
    return ndp


dp_r = [1]

for r in range(N + 1):
    dp_q = dp_r

    for q in range(N - r + 1):
        dp = dp_q

        for p in range(N - r - q + 1):
            eval(
                [3] * r + [2] * q + [1] * p,
                dp,
                r == 0 and q == 0,
            )

            if best_score == 0:
                break

            dp = update_dp(dp, 1)

        if best_score == 0:
            break

        dp_q = update_dp(dp_q, 2)

    if best_score == 0:
        break

    dp_r = update_dp(dp_r, 3)


print(best_k)
print(*best_a)
