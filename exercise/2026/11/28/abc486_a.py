# >>> atcoder-stat >>>
# started_at  = 2026-11-28T21:01:09+09:00
# solved_at   = 2026-11-28T21:03:11+09:00
# duration_ms = 122271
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
T: list[str] = []
for s in S:
    if s == "A":
        T.append("Alpha")
    elif s == "B":
        T.append("Bravo")
    else:
        T.append("Charlie")
print(" ".join(T))
