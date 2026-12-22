# >>> atcoder-stat >>>
# started_at  = 2026-12-22T18:14:57+09:00
# solved_at   = 2026-12-22T18:16:52+09:00
# duration_ms = 115395
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
(*A,) = map(int, input().split())
ans = sum(A[i] < A[i + 1] > A[i + 2] for i in range(N - 2))
print(ans)
