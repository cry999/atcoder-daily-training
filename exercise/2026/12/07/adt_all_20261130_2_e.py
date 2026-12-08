# >>> atcoder-stat >>>
# started_at  = 2026-12-07T18:52:52+09:00
# solved_at   = 2026-12-07T18:57:24+09:00
# duration_ms = 272054
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
S = input()

trace = {(0, 0)}
x, y = 0, 0
for s in S:
    if s == "R":
        x += 1
    elif s == "L":
        x -= 1
    elif s == "U":
        y += 1
    else:  # 'D'
        y -= 1

    if (x, y) in trace:
        print("Yes")
        break
    trace.add((x, y))
else:
    print("No")
