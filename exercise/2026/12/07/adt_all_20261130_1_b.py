# >>> atcoder-stat >>>
# started_at  = 2026-12-07T15:39:02+09:00
# solved_at   = 2026-12-07T15:40:55+09:00
# duration_ms = 113900
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
Y = int(input())
if Y % 4 != 0:
    print(365)
elif Y % 100 != 0:
    print(366)
elif Y % 400 != 0:
    print(365)
else:
    print(366)
