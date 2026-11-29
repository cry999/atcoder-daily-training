# >>> atcoder-stat >>>
# started_at  = 2026-11-28T17:02:08+09:00
# solved_at   = 2026-11-28T17:11:25+09:00
# duration_ms = 557680
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
A, B, C, D, E, F, X = map(int, input().split())

tt = X // (A + C)
td = (tt * A + min(A, X - tt * (A + C))) * B

at = X // (D + F)
ad = (at * D + min(D, X - at * (D + F))) * E

if td > ad:
    print('Takahashi')
elif td < ad:
    print('Aoki')
else:
    print('Draw')
