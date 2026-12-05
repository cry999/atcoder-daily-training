# >>> atcoder-stat >>>
# started_at  = 2026-12-04T11:37:59+09:00
# solved_at   = 2026-12-04T11:44:01+09:00
# duration_ms = 362007
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
divisors = [i for i in range(1, 10) if N % i == 0]

S = [""]
for i in range(N + 1):
    for j in divisors:
        if i % (N // j) == 0:
            S.append(str(j))
            break
    else:
        S.append("-")
print("".join(S))
