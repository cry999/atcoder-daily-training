# >>> atcoder-stat >>>
# started_at  = 2026-11-26T01:31:08+09:00
# solved_at   = 2026-11-26T01:37:16+09:00
# duration_ms = 368971
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, K = map(int, input().split())
S = input()

counter: dict[str, int] = {}
x = 0
for i in range(N - K + 1):
    s = S[i : i + K]
    counter[s] = counter.get(s, 0) + 1
    x = max(x, counter[s])

print(x)
print(" ".join(sorted(s for s, v in counter.items() if v == x)))
