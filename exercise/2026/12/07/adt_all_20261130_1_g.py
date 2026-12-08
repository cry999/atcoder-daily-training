# >>> atcoder-stat >>>
# started_at  = 2026-12-07T15:58:06+09:00
# solved_at   = 2026-12-07T16:40:57+09:00
# duration_ms = 2571545
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, K = map(int, input().split())
clothes = [tuple(map(int, input().split())) for _ in range(N)]
clothes.sort(key=lambda x: x[1])  # 右端でそーと

INF = 10**18

lo, hi = 0, 10**9 + 1
while hi - lo > 1:
    # 布同士の距離を x 以上に保って K 枚選択できるか？
    x = (lo + hi) // 2

    # prefix: 最後に選択した布の右端
    prefix = -INF
    # num: 選択した布の枚数
    num = 0
    for l, r in clothes:
        if prefix + x <= l:
            prefix = r
            num += 1

    if num >= K:
        lo = x
    else:
        hi = x

print(lo if lo > 0 else -1)
