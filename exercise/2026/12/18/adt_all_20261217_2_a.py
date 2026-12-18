# >>> atcoder-stat >>>
# started_at  = 2026-12-18T15:22:58+09:00
# solved_at   = 2026-12-18T15:25:45+09:00
# duration_ms = 167709
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, S = int(input()), input()
print(max(S.index(c) for c in "ABC") + 1)
