# >>> atcoder-stat >>>
# started_at  = 2026-12-20T14:10:51+09:00
# solved_at   = 2026-12-20T14:15:41+09:00
# duration_ms = 240000
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())

score: dict[str, int] = {}
ans = 0
ans_score = 0
for i in range(N):
    s, raw_t = input().split()
    t = int(raw_t)

    if s in score:
        continue

    score[s] = t
    if ans_score < t:
        ans_score = t
        ans = i + 1

print(ans)
