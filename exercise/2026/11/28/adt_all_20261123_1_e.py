# >>> atcoder-stat >>>
# started_at  = 2026-11-28T17:30:30+09:00
# solved_at   = 2026-11-28T17:38:42+09:00
# duration_ms = 492816
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
T = int(input())
for _ in range(T):
    N = int(input())
    S = input()

    dp = [False] * (1 << N)
    dp[0] = True

    for state in range(1 << N):
        if not dp[state]:
            continue
        for i in range(N):
            if state & (1 << i):
                continue
            next_state = state | (1 << i)
            if S[next_state - 1] == "1":  # danger
                continue
            dp[next_state] = True
    print("Yes" if dp[-1] else "No")
