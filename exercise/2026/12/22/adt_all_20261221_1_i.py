# >>> atcoder-stat >>>
# started_at  = 2026-12-22T12:43:17+09:00
# solved_at   = 2026-12-22T16:07:56+09:00
# duration_ms = 12279188
# ac          = true
# editorial   = true
# knowledge   = 2
# translation = 2
# complexity  = 2
# impl        = 1
# verify      = 1
# <<< atcoder-stat <<<
T = int(input())
for _ in range(T):
    N, K = map(int, input().split())

    g: list[list[int]] = [[] for _ in range(N)]
    deg = [0] * N
    for _ in range(N - 1):
        u, v = map(int, input().split())
        u -= 1
        v -= 1
        g[u].append(v)
        g[v].append(u)
        deg[u] += 1
        deg[v] += 1

    (*C,) = map(int, input().split())

    if N == 2:
        j = next((i for i in range(K) if C[i] >= 2), -1)
        if j == -1:
            print(-1)
        else:
            print(j + 1, j + 1)
        continue

    # 根つき木にする
    r = next(i for i in range(N) if deg[i] > 1)
    parent = [-1] * N
    order = [r]
    for u in order:
        for v in g[u]:
            if v == parent[u]:
                continue
            parent[v] = u
            order.append(v)

    # 部分木の葉の数を数える(葉の方から BFS を逆に行って累積和を計算)
    leaf_count = [int(d == 1) for d in deg]
    for u in reversed(order[1:]):
        leaf_count[parent[u]] += leaf_count[u]
    L = leaf_count[r]

    centroid = next(i for i in reversed(order) if deg[i] > 1 and 2 * leaf_count[i] >= L)

    index = sorted(range(K), key=lambda i: C[i], reverse=True)
    ans = [-1] * N

    leafs: list[int] = []
    stack = [(centroid, -1)]
    while stack:
        u, p = stack.pop()
        if deg[u] == 1:
            leafs.append(u)

        for v in g[u]:
            if v == p:
                continue
            stack.append((v, u))

    seq = [0] * L
    seq[1::2] = leafs[: L // 2]
    seq[::2] = leafs[L // 2 :]
    seq.append(centroid)
    seq.reverse()

    for i in range(min(N // 2, K)):
        if len(seq) < 2:
            break

        j = index[i]
        if C[j] < 2:
            break
        while C[j] and seq:
            i = seq.pop()
            ans[i] = j + 1
            C[j] -= 1

    if len(seq) > 1:
        # 葉ノードでペアにならないものが残ったので失敗
        # (重心だけは残っていてもいい)
        print(-1)
        continue

    j = 0
    for i in range(N):
        if ans[i] != -1:
            continue
        while j < K and C[j] == 0:
            j += 1

        ans[i] = j + 1
        C[j] -= 1

    print(*ans)
