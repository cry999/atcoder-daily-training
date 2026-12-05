# >>> atcoder-stat >>>
# started_at  = 2026-12-04T11:44:06+09:00
# solved_at   = 2026-12-04T12:12:05+09:00
# duration_ms = 1679094
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import math

D = int(input())
M = math.ceil(math.sqrt(D))
ans = D
for x in range(M + 1):
    y = math.ceil(math.sqrt(abs(D - x**2)))
    ans = min(
        ans,
        abs(x**2 + y**2 - D),
        abs(x**2 + (y + 1) ** 2 - D),
        abs(x**2 + (y - 1) ** 2 - D),
    )
print(ans)
