# >>> atcoder-stat >>>
# started_at  = 2026-12-22T18:16:57+09:00
# solved_at   = 2026-12-22T18:19:04+09:00
# duration_ms = 127251
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())
S = [input()[-3:] for _ in range(N)]
T = {input() for _ in range(M)}
ans = sum(s in T for s in S)
print(ans)
