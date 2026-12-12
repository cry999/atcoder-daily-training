# >>> atcoder-stat >>>
# started_at  = 2026-12-12T21:07:39+09:00
# solved_at   = 2026-12-12T21:45:44+09:00
# duration_ms = 2285948
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
(*P,) = [p - 1 for p in map(int, input().split())]

# 1. 一度一緒になったら一生一緒
# 2. 必ず閉路があり、その中で状態は安定する
# 3. 以上より、以下を管理すれば良い
# 3.1. 含まれる閉路
# 3.2. 各頂点から到達する閉路
# 3.3. 各閉路のサイズ
# 3.4. 各頂点が閉路のどこから侵入するか

deg = [0] * N
for p in P:
    deg[p] += 1

q = [i for i in range(N) if deg[i] == 0]
order: list[int] = []

for u in q:
    order.append(u)

    v = P[u]
    deg[v] -= 1
    if deg[v] == 0:
        q.append(v)

# cycle[u] := u が到達する閉路の番号
cycle = [-1] * N
# size[c] := 閉路 c のサイズ
size: list[int] = []
# pos[u] := 安定状態での u の閉路内での位置
pos = [-1] * N

for u in range(N):
    if deg[u] == 0 or cycle[u] != -1:
        continue

    k = 0
    while cycle[u] == -1:
        cycle[u] = len(size)
        pos[u] = k
        k += 1
        u = P[u]

    size.append(k)

for u in reversed(order):
    v = P[u]
    cycle[u] = cycle[v]
    pos[u] = (pos[v] - 1) % size[cycle[v]]

# count[c][p] := 閉路 c の中で pos が p である頂点の数
count: dict[int, dict[int, int]] = {}
for u in range(N):
    c = cycle[u]
    _ = count.setdefault(c, {})

    p = pos[u]
    _ = count[c].setdefault(p, 0)

    count[c][p] += 1

ans = 0
for c, cnt in count.items():
    for d in cnt.values():
        ans += d * (d - 1) // 2
print(ans)
