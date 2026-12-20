# >>> atcoder-stat >>>
# started_at  = 2026-12-20T14:06:54+09:00
# solved_at   = 2026-12-20T14:10:40+09:00
# duration_ms = 226486
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())

exists = [False] * N
for _ in range(M):
    raw_a, b = input().split()
    a = int(raw_a) - 1

    if exists[a] or b == "F":
        print("No")
    else:
        print("Yes")

    exists[a] |= b == "M"
