# >>> atcoder-stat >>>
# started_at  = 2026-12-18T06:14:40+09:00
# solved_at   = 2026-12-18T06:18:04+09:00
# duration_ms = 204158
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
A = [list(map(int, input().split())) for _ in range(N)]

cur = 0
for j in range(N):
    j, i = sorted([cur, j])
    cur = A[i][j] - 1
print(cur + 1)
