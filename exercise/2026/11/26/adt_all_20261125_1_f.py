# >>> atcoder-stat >>>
# started_at  = 2026-11-26T05:05:21+09:00
# solved_at   = 2026-11-26T05:15:48+09:00
# duration_ms = 627192
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N, M = map(int, input().split())
(*A,) = map(int, input().split())
S = [input() for _ in range(N)]

current_scores = [
    sum(A[j] for j, s in enumerate(S[i]) if s == "o") + i + 1 for i in range(N)
]
max_score = max(current_scores)

sorted_index = sorted(range(M), key=lambda i: A[i], reverse=True)

for i in range(N):
    score = current_scores[i]
    ans = 0
    for j in sorted_index:
        if score >= max_score:
            break
        if S[i][j] == "o":
            continue
        score += A[j]
        ans += 1
    print(ans)
