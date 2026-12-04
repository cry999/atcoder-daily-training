# >>> atcoder-stat >>>
# started_at  = 2026-12-03T18:55:53+09:00
# solved_at   = 2026-12-03T23:35:22+09:00
# duration_ms = 16769111
# ac          = true
# editorial   = true
# knowledge   = 3
# translation = 2
# complexity  = 2
# impl        = 2
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())
(*P,) = map(int, input().split())

lo, hi = 0, M + 1
while hi - lo > 1:
    print(f"[DEBUG] {lo=}, {hi=}")
    x = (lo + hi) // 2
    # 値段が x 以下の品物を全部変えるか？
    price = 0
    for p in P:
        k = (x // p + 1) // 2
        price += p * k * k

    if price <= M:
        lo = x
    else:
        hi = x

purchase = [(lo // p + 1) // 2 for p in P]
total_price = sum(p * k * k for p, k in zip(P, purchase))
# NOTE: lo+1 円の品物は必ず存在する。
# なぜなら lo+1 円の品物が存在しない (0 個存在する) とすると、lo+1 円の品物を 0 個全て
# 購入することができる。即ち、lo がそれ以下の値段の全ての品物を購入することができる最大
# の値であることと矛盾する。
# 従って、lo+1 円の品物は必ず存在する。
add = (M - total_price) // (lo + 1)  # lo+1 円の品物を購入できる個数
print(sum(purchase) + add)
