# >>> atcoder-stat >>>
# started_at  = 2026-12-22T04:36:01+09:00
# solved_at   = 2026-12-22T04:57:10+09:00
# duration_ms = 1269169
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
M = int(input())
N = 20

A: list[int] = []
i = 0
m = M
while m > 0:
    if m % 3 == 1:
        A.append(i)
    elif m % 3 == 2:
        A.append(i)
        A.append(i)

    i += 1
    m //= 3

print(len(A))
print(*A)
