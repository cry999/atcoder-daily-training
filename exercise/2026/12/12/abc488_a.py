# >>> atcoder-stat >>>
# started_at  = 2026-12-12T21:00:06+09:00
# solved_at   = 2026-12-12T21:02:14+09:00
# duration_ms = 128728
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import sys

S = input()
T = input()
U = input()

for s in S:
    for t in T:
        if s + t == U:
            print("Yes")
            sys.exit()
print("No")
