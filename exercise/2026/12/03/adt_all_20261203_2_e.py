# >>> atcoder-stat >>>
# started_at  = 2026-12-03T18:30:44+09:00
# solved_at   = 2026-12-03T18:34:56+09:00
# duration_ms = 252922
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

M = 10**6
suffix = [0] * (M + 2)
for a in A:
    suffix[a] += a
for i in range(M, 0, -1):
    suffix[i - 1] += suffix[i]

print(*[suffix[a + 1] for a in A])
