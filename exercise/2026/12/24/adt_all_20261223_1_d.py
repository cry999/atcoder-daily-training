# >>> atcoder-stat >>>
# started_at  = 2026-12-24T04:56:30+09:00
# solved_at   = 2026-12-24T05:06:22+09:00
# duration_ms = 592334
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
H, W, N = map(int, input().split())


def rotate(d: tuple[int, int], clockwise: bool) -> tuple[int, int]:
    x, y = d
    if clockwise:
        return (y, -x)
    return (-y, x)


S = [[True] * W for _ in range(H)]
cx, cy = 0, 0
d: tuple[int, int] = (-1, 0)
for _ in range(N):
    d = rotate(d, S[cx][cy])
    S[cx][cy] = not S[cx][cy]
    cx, cy = (cx + d[0]) % H, (cy + d[1]) % W

print("\n".join("".join(["#", "."][x] for x in row) for row in S))
