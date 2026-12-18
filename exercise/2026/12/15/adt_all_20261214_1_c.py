# >>> atcoder-stat >>>
# started_at  = 2026-12-15T04:19:14+09:00
# solved_at   = 2026-12-15T04:21:54+09:00
# duration_ms = 160752
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())

login = False
auth_err = 0
for _ in range(N):
    s = input()
    if s == "login":
        login = True
    elif s == "logout":
        login = False
    elif s == "private":
        auth_err += 1 - login
print(auth_err)
