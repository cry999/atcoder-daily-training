# >>> atcoder-stat >>>
# started_at  = 2026-12-05T22:23:05+09:00
# solved_at   = 2026-12-05T22:46:41+09:00
# duration_ms = 1416047
# ac          = true
# editorial   = false
# knowledge   = 2
# translation = 2
# complexity  = 2
# impl        = 2
# verify      = 2
# <<< atcoder-stat <<<
from math import lcm

N = int(input())
A = [0] * N
B = [0] * N
for i in range(N):
    A[i], B[i] = map(int, input().split())

M = 1 << N

lo = max(a * b for a, b in zip(A, B)) - 1
hi = max(A) * sum(B)

# 部分集合について前計算
L = [1] * M
need = [0] * M
sign = [0] * M

for s in range(1, M):
    bit = s & -s
    i = bit.bit_length() - 1
    t = s ^ bit

    L[s] = min(hi + 1, lcm(L[t], A[i]))
    need[s] = need[t] + B[i]
    sign[s] = 1 if s.bit_count() & 1 else -1


while hi - lo > 1:
    x = (lo + hi) // 2

    # 包除原理の各項
    f = [0] * M

    for s in range(1, M):
        f[s] = sign[s] * (x // L[s])

    # 高速ゼータ変換
    for i in range(N):
        w = 1 << i
        for j in range(0, M, w * 2):
            for k in range(j, j + w):
                f[k + w] += f[k]

    # ホールの結婚定理
    if all(f[s] >= need[s] for s in range(1, M)):
        hi = x
    else:
        lo = x

print(hi)
