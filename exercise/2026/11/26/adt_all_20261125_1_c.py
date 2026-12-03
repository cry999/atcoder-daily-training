# >>> atcoder-stat >>>
# started_at  = 2026-11-26T01:27:10+09:00
# solved_at   = 2026-11-26T01:31:03+09:00
# duration_ms = 233028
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

for i in range(N - 1):
    s, t = map(int, input().split())

    q = A[i] // s
    A[i + 1] += q * t

print(A[N - 1])
