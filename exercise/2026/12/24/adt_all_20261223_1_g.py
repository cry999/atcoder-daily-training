# >>> atcoder-stat >>>
# started_at  = 2026-12-24T05:27:42+09:00
# solved_at   = 2026-12-24T05:39:21+09:00
# duration_ms = 699220
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
R = int(input())

ans = 0
n = 0
# 上半平面を計算
for i in range(R - 1, 0, -1):
    while (i + 1 / 2) ** 2 + (n + 1 / 2) ** 2 <= R**2:
        n += 1
    ans += 2 * n - 1
# 2 倍して下半平面を含める
ans *= 2

# 境目の y = 0 の点を計算
while (n + 1 / 2) ** 2 <= R**2:
    n += 1
ans += 2 * n - 1

print(ans)
