# >>> atcoder-stat >>>
# started_at  = 2026-12-18T06:08:21+09:00
# solved_at   = 2026-12-18T06:12:02+09:00
# duration_ms = 221578
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())

results = []
for i in range(N):
    win = input().count("o")
    results.append((-win, i + 1))

results.sort()
print(*[i for _, i in results])
