# >>> atcoder-stat >>>
# started_at  = 2026-12-22T17:23:11+09:00
# solved_at   = 2026-12-22T17:39:50+09:00
# duration_ms = 999426
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
(*A,) = map(int, input().split())

Q = int(input())
L = [0] * Q
R = [0] * Q
X = [0] * Q
for q in range(Q):
    L[q], R[q], X[q] = map(int, input().split())
    L[q] -= 1
    R[q] -= 1

lindex = sorted(range(Q), key=lambda q: L[q])
rindex = sorted(range(Q), key=lambda q: R[q])

count = [0] * (N + 1)
ans = [0] * Q
l, r = 0, 0
for i in range(N):
    while l < Q and L[lindex[l]] == i:
        ans[lindex[l]] -= count[X[lindex[l]]]
        l += 1

    count[A[i]] += 1

    while r < Q and R[rindex[r]] == i:
        ans[rindex[r]] += count[X[rindex[r]]]
        r += 1

print(*ans, sep="\n")
