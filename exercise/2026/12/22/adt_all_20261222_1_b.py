# >>> atcoder-stat >>>
# started_at  = 2026-12-22T16:31:42+09:00
# solved_at   = 2026-12-22T16:36:54+09:00
# duration_ms = 312700
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
H = int(input())
p2 = 1
for i in range(100):
    if H < 0:
        print(i)
        break
    H -= p2
    p2 <<= 1
