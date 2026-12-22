# >>> atcoder-stat >>>
# started_at  = 2026-12-22T16:45:44+09:00
# solved_at   = 2026-12-22T16:46:56+09:00
# duration_ms = 72438
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
S = [input() for _ in range(N)]
print("".join(sorted(S, key=lambda s: len(s))))
