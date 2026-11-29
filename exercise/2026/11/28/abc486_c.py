# >>> atcoder-stat >>>
# started_at  = 2026-11-28T21:05:16+09:00
# solved_at   = 2026-11-28T21:12:11+09:00
# duration_ms = 415459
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
T = ["."] * N

ans = 0
for i in range(N):
    if S[i] == "o" and T[i] == ".":
        k = 0
        ans += 1
        print(f"[DEBUG] {i=}")
        while i + k * K < N and S[i + k * K] == "o":
            T[i + k * K] = "o"
            k += 1

print(ans)
