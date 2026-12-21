# >>> atcoder-stat >>>
# started_at  = 2026-12-22T04:57:16+09:00
# solved_at   = 2026-12-22T05:00:20+09:00
# duration_ms = 184076
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
exists: set[str] = set()
for _ in range(N):
    s = input()
    if s[0] not in "HDCS":
        print("No")
        break
    if s[1] not in "A23456789TJQK":
        print("No")
        break
    if s in exists:
        print("No")
        break
    exists.add(s)
else:
    print("Yes")
