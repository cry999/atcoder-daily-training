# >>> atcoder-stat >>>
# started_at  = 2026-12-20T21:49:08+09:00
# solved_at   = 2026-12-20T22:02:29+09:00
# duration_ms = 801329
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
(*A,) = [a - 1 for a in map(int, input().split())]

deg = [0] * N
for a in A:
    deg[a] += 1

ans = N
q = [i for i in range(N) if deg[i] == 0]
for a in q:
    ans -= 1

    deg[A[a]] -= 1
    if deg[A[a]] == 0:
        q.append(A[a])
print(ans)
