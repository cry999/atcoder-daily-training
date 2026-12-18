# >>> atcoder-stat >>>
# started_at  = 2026-12-18T10:01:47+09:00
# solved_at   = 2026-12-18T10:21:40+09:00
# duration_ms = 1193433
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from bisect import bisect_left

N = int(input())
A = [int(input()) for _ in range(N)]
B = sorted((A[i], -i) for i in range(N))
C = [0] * N
for i, a in enumerate(A):
    C[i] = bisect_left(B, (a, -i))
print(f"[DEBUG] {B=}")
print(f"[DEBUG] {C=}")

INF = 10**18
L: list[int] = []

for i in range(N):
    a = C[i]

    i = bisect_left(L, -a)
    print(f"[DEBUG] {i=} {L=} {a=}")
    if i == len(L):
        L.append(-a)
    else:
        L[i] = -a

print(len(L))
