# >>> atcoder-stat >>>
# started_at  = 2026-12-19T20:49:07+09:00
# <<< atcoder-stat <<<
H, W, D = map(int, input().split())
S = [input() for _ in range(H)]


def area(h: int, w: int) -> set[int]:
    a = set()
    for d in range(D + 1):
        for dh in range(-d, d + 1):
            dw = d - abs(dh)
            for sign in [-1, 1]:
                nh, nw = h + dh, w + sign * dw
                if not (0 <= nh < H and 0 <= nw < W):
                    continue
                if S[nh][nw] == "#":
                    continue
                a.add(nh * W + nw)
    return a


ans = 0
for p1 in range(H * W):
    h1, w1 = divmod(p1, W)
    if S[h1][w1] == "#":
        continue

    area1 = area(h1, w1)
    print(f"[DEBUG] {h1=} {w1=} {area1=}")

    for p2 in range(p1 + 1, H * W):
        h2, w2 = divmod(p2, W)
        if S[h2][w2] == "#":
            continue

        area2 = area(h2, w2)
        print(f"[DEBUG]   {h2=} {w2=} {area2=}")

        ans = max(ans, len(area1 | area2))
print(ans)
