# >>> atcoder-stat >>>
# started_at  = 2026-12-24T05:06:28+09:00
# solved_at   = 2026-12-24T05:21:24+09:00
# duration_ms = 896929
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
def solve() -> bool:
    N, M = map(int, input().split())
    B = [[divmod(int(x) - 1, 7) for x in input().split()] for _ in range(N)]

    for i in range(N):
        for j in range(M):
            q0, r0 = B[i][j]

            if j + 1 < M:
                q1, r1 = B[i][j + 1]
                if q0 != q1 or r0 + 1 != r1:
                    return False

            if i + 1 < N:
                q2, r2 = B[i + 1][j]
                if q0 + 1 != q2 or r0 != r2:
                    return False
    return True


print(["No", "Yes"][solve()])
