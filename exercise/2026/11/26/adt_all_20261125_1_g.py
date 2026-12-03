# >>> atcoder-stat >>>
# started_at  = 2026-11-26T05:15:53+09:00
# solved_at   = 2026-11-26T05:32:39+09:00
# duration_ms = 1006035
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())
f: list[list[int]] = [[] for _ in range(N)]  # forward
r: list[list[int]] = [[] for _ in range(N)]  # reverse
for _ in range(M):
    a, b = map(int, input().split())
    a -= 1
    b -= 1
    f[a].append(b)
    r[b].append(a)

fdist = [-1] * N
rdist = [-1] * N

q = [0]
fdist[0] = 0

for u in q:
    for v in f[u]:
        if fdist[v] != -1:
            continue
        fdist[v] = fdist[u] + 1
        q.append(v)

q = [0]
rdist[0] = 0
for u in q:
    for v in r[u]:
        if rdist[v] != -1:
            continue
        rdist[v] = rdist[u] + 1
        q.append(v)

print(
    min(
        [f + r for f, r in zip(fdist[1:], rdist[1:]) if f != -1 and r != -1],
        default=-1,
    )
)
