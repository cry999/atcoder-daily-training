# >>> atcoder-stat >>>
# started_at  = 2026-12-22T16:37:01+09:00
# solved_at   = 2026-12-22T16:45:37+09:00
# duration_ms = 516016
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
(*D,) = map(int, input().split())

dist = [[0] * (N - n) for n in range(1, N)]

prefix = [0] * N
for i in range(N - 1):
    prefix[i + 1] = prefix[i] + D[i]

for i in range(N - 1):
    for j in range(i, N - 1):
        dist[i][j - i] = prefix[j + 1] - prefix[i]


for d in dist:
    print(*d)
