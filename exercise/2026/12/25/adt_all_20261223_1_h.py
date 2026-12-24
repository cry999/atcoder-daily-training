# >>> atcoder-stat >>>
# started_at  = 2026-12-24T05:43:33+09:00
# solved_at   = 2026-12-25T08:49:16+09:00
# duration_ms = 97543433
# ac          = true
# editorial   = true
# knowledge   = 3
# translation = 1
# complexity  = 2
# impl        = 2
# verify      = 3
# <<< atcoder-stat <<<

N, K = map(int, input().split())


# best[j] := j 個ボールを取り除いた時の最大値
# color[j] := best[j] を達成する時の残している最後のボールの色
# second[j] := color[j] 以外のボールの色で達成できる最大値
best = [-1] * (K + 2)
color = [0] * (K + 2)
second = [-1] * (K + 2)

best[0] = 0

for i in range(N):
    c, v = map(int, input().split())

    for j in range(min(K, i + 1), -1, -1):
        # keep: i 番目のボールを残す場合の最大値
        if color[j] == c:
            keep = second[j] + v * (second[j] != -1)
        else:
            keep = best[j] + v * (best[j] != -1)

        nb = best[j - 1]
        nc = color[j - 1]
        ns = second[j - 1]

        if c == nc:
            nb = max(keep, nb)
        elif nb <= keep:
            nb, nc, ns = keep, c, nb
        elif ns <= keep:
            ns = max(ns, keep)

        best[j] = nb
        color[j] = nc
        second[j] = ns


print(best[K])
