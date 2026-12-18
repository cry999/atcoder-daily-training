# >>> atcoder-stat >>>
# started_at  = 2026-12-18T06:39:25+09:00
# solved_at   = 2026-12-18T06:47:17+09:00
# duration_ms = 472792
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

c: dict[int, int] = {}
for a in A:
    c[a] = c.get(a, 0) + 1

ans_i, ans_k = -1, 0
for i in range(N):
    if c[A[i]] != 1:
        continue
    if ans_k < A[i]:
        ans_i, ans_k = i + 1, A[i]
print(ans_i)
