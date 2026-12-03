INF = 10**18


T = int(input())
for _ in range(T):
    N = int(input())
    S = input()

    g: list[tuple[int, int]] = []
    i = 0
    while i < N:
        j = i
        while j < N and S[i] == S[j]:
            j += 1
        g.append((int(S[i]), j - i))
        i = j

    M = len(g)

    # left[i][j] := 左から i 個のグループを j (j=0, 1) に統一する。
    left = [[0] * 2 for _ in range(M + 1)]
    # right[i][j] := 右から i 個のグループを j (j=0, 1) に統一する。
    right = [[0] * 2 for _ in range(M + 1)]

    for i in range(1, M + 1):
        for j in range(2):
            x, n = g[i - 1]
            if j == x:
                left[i][j] = left[i - 1][j] + 2 * n
            else:
                left[i][j] = left[i - 1][j] + n

            y, m = g[-i]
            if j == y:
                right[i][j] = right[i - 1][j] + 2 * m
            else:
                right[i][j] = right[i - 1][j] + m

    ans = INF
    for i in range(M):
        # i 番目のグループを変更しない場合、
        x, _ = g[i]
        ans = min(ans, left[i][x] + right[M - i - 1][x])

    print(ans)
