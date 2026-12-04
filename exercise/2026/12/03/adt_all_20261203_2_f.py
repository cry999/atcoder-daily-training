# >>> atcoder-stat >>>
# started_at  = 2026-12-03T18:35:01+09:00
# solved_at   = 2026-12-03T18:38:13+09:00
# duration_ms = 192688
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
S = list(input())
N = len(S)

for i in range(N - 1):
    if not (S[i] == "W" and S[i + 1] == "A"):
        continue
    j = i
    while j >= 0 and S[j] == "W" and S[j + 1] == "A":
        S[j], S[j + 1] = "A", "C"
        j -= 1

print("".join(S))
