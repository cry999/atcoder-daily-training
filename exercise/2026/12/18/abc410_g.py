# >>> atcoder-stat >>>
# started_at  = 2026-12-18T10:22:06+09:00
# <<< atcoder-stat <<<
N = int(input())

for _ in range(N):
    a, b = map(int, input().split())
    if a > b:
        a, b = b, a
