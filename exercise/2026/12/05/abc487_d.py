# >>> atcoder-stat >>>
# started_at  = 2026-12-05T21:17:14+09:00
# solved_at   = 2026-12-05T21:40:57+09:00
# duration_ms = 1423145
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())
S = [tuple(map(int, input().split())) for _ in range(N)]
T = [tuple(map(int, input().split())) for _ in range(M)]

if 2 * N < M:
    print(-1)
else:
    s_min, s_max = min(S), max(S)
    t_min, t_max = min(T), max(T)
    a = (t_min[0] - s_min[0], t_min[1] - s_min[1])
    b = (t_max[0] - s_max[0], t_max[1] - s_max[1])

    U = {(x + a[0], y + a[1]) for x, y in S} | {(x + b[0], y + b[1]) for x, y in S}
    if U == set(T):
        print(2)
        print(*a)
        print(*b)
    else:
        print(-1)
