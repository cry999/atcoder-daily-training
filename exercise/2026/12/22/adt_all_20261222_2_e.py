# >>> atcoder-stat >>>
# started_at  = 2026-12-22T18:21:01+09:00
# solved_at   = 2026-12-22T18:24:34+09:00
# duration_ms = 213730
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M, Q = map(int, input().split())
rights: list[set[int]] = [set() for _ in range(N + 1)]
power_user = [False] * (N + 1)

for _ in range(Q):
    q, *args = map(int, input().split())
    if q == 1:
        x, y = args
        rights[x].add(y)
    elif q == 2:
        x = args[0]
        power_user[x] = True
    else:
        x, y = args
        if power_user[x] or y in rights[x]:
            print("Yes")
        else:
            print("No")
