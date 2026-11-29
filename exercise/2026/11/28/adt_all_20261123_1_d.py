# >>> atcoder-stat >>>
# started_at  = 2026-11-28T17:22:40+09:00
# solved_at   = 2026-11-28T17:30:16+09:00
# duration_ms = 456271
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, K = map(int, input().split())
(*A,) = map(int, input().split())

i = 0
ans = 0
while i < N:
    s = 0
    while i < N and s + A[i] <= K:
        s += A[i]
        i += 1
    ans += 1
print(ans)
