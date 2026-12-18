# >>> atcoder-stat >>>
# started_at  = 2026-12-18T06:47:27+09:00
# solved_at   = 2026-12-18T06:53:34+09:00
# duration_ms = 367024
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
H, W = map(int, input().split())
C = [input() for _ in range(H)]

q = [0]
dist = [-1] * (H * W)
dist[0] = 1

DIRS = [(1, 0), (0, 1)]

for p in q:
    i, j = divmod(p, W)
    for di, dj in DIRS:
        ni, nj = i + di, j + dj
        np = ni * W + nj
        if not (0 <= ni < H and 0 <= nj < W):
            continue
        if C[ni][nj] == "#":
            continue
        if dist[np] != -1:
            continue
        dist[np] = dist[p] + 1
        q.append(np)

print(f"[DEBUG] {dist=}")
print(max(dist))
