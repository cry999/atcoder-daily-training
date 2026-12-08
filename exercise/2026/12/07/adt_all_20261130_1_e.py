# >>> atcoder-stat >>>
# started_at  = 2026-12-07T15:44:56+09:00
# solved_at   = 2026-12-07T15:50:22+09:00
# duration_ms = 326051
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
H, W = map(int, input().split())
S = [input() for _ in range(H)]

a, b = H, 0
c, d = W, 0
for i in range(H):
    for j in range(W):
        if S[i][j] == "#":
            a, b = min(a, i), max(b, i)
            c, d = min(c, j), max(d, j)

for i in range(a, b + 1):
    for j in range(c, d + 1):
        if S[i][j] == ".":
            print(i + 1, j + 1)
