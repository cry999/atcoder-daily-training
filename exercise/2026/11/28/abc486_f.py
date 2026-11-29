# >>> atcoder-stat >>>
# started_at  = 2026-11-28T21:52:20+09:00
# solved_at   = 2026-11-28T22:31:08+09:00
# duration_ms = 2328657
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 2
# complexity  = 3
# impl        = 2
# verify      = 3
# <<< atcoder-stat <<<


T = int(input())

for _ in range(T):
    N, M = map(int, input().split())
    numbers = [tuple(map(int, input().split())) for _ in range(N)]

    numbers.sort()

    stack: list[tuple[int, int]] = []
    ranges: list[tuple[int, int]] = []

    prev = numbers[0][0]

    for a, b in numbers:
        while prev < a and stack:
            x, y = stack.pop()
            k = min(y, a - prev)

            ranges.append((prev - x, k))

            prev += k
            y -= k

            if y > 0:
                stack.append((x, y))

        if b > 1:
            stack.append((a, b - 1))

        prev = a + 1

    # 最後の整数より右側はすべて空いている
    while stack:
        a, b = stack.pop()
        ranges.append((prev - a, b))
        prev += b

    def calc(x: int, ranges: list[tuple[int, int]]):
        c = cnt = 0

        for d, k in ranges:
            n = max(0, min(k, x - d + 1))
            c += n * (2 * d + n - 1) // 2
            cnt += n

        return c, cnt

    lo, hi = 0, M + 1
    while hi - lo > 1:
        x = (lo + hi) // 2

        c, _ = calc(x, ranges)
        if c <= M:
            lo = x
        else:
            hi = x

    c, cnt = calc(lo, ranges)

    cnt += min(sum(d <= lo + 1 < d + k for d, k in ranges), (M - c) // (lo + 1))

    print(N + cnt)
