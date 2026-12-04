# >>> atcoder-stat >>>
# started_at  = 2026-12-03T18:38:20+09:00
# solved_at   = 2026-12-03T18:55:48+09:00
# duration_ms = 1048608
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from bisect import bisect_left

N = int(input())
(*A,) = map(int, input().split())
print(f"[DEBUG] {A=}")

M = (N - 1) // 2
prefix = [0] * (M + 1)
for i in range(M):
    prefix[i + 1] = prefix[i] + A[2 * i + 2] - A[2 * i + 1]

Q = int(input())
for _ in range(Q):
    l, r = map(int, input().split())

    i = bisect_left(A, l)
    j = bisect_left(A, r)
    print(f"[DEBUG] ({l}, {r}) {i=}, {j=}")

    ii = i // 2
    jj = j // 2
    ans = prefix[jj] - prefix[ii]
    if i % 2 == 0:
        ans += A[i] - l
    if j % 2 == 0:
        ans -= A[j] - r
    print(ans)
