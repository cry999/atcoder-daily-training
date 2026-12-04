# >>> atcoder-stat >>>
# started_at  = 2026-12-03T18:24:37+09:00
# solved_at   = 2026-12-03T18:27:01+09:00
# duration_ms = 144057
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
volume = 0
playing = False

Q = int(input())
for _ in range(Q):
    a = int(input())
    if a == 1:
        volume += 1
    elif a == 2:
        volume = max(0, volume - 1)
    else:
        playing = not playing

    if playing and volume >= 3:
        print("Yes")
    else:
        print("No")
