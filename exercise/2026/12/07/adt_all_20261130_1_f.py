# >>> atcoder-stat >>>
# started_at  = 2026-12-07T15:50:28+09:00
# solved_at   = 2026-12-07T15:57:50+09:00
# duration_ms = 442537
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, Q = map(int, input().split())
C = {
    "A": list(map(int, input().split())),
    "B": list(map(int, input().split())),
}
s = sum(min(a, b) for a, b in zip(C["A"], C["B"]))
for _ in range(Q):
    c, *args = input().split()
    x, v = map(int, args)
    x -= 1

    old = min(C["A"][x], C["B"][x])
    C[c][x] = v
    new = min(C["A"][x], C["B"][x])
    s += new - old
    print(s)
