# >>> atcoder-stat >>>
# started_at  = 2026-12-22T18:31:36+09:00
# solved_at   = 2026-12-22T18:36:24+09:00
# duration_ms = 288348
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from bisect import bisect_left

MOD = 998244353


N, M = map(int, input().split())
(*A,) = map(int, input().split())
(*B,) = map(int, input().split())

if N < M:
    N, M = M, N
    A, B = B, A

A.sort()

prefix = [0] * (N + 1)
for i in range(N):
    prefix[i + 1] = prefix[i] + A[i]

ans = 0
for i in range(M):
    b = B[i]

    j = bisect_left(A, b)

    ans += j * b - prefix[j]
    ans += prefix[N] - prefix[j] - (N - j) * b
    ans %= MOD
print(ans)
