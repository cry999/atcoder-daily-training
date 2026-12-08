# >>> atcoder-stat >>>
# started_at  = 2026-12-06T04:09:58+09:00
# solved_at   = 2026-12-06T04:15:03+09:00
# duration_ms = 305364
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())

cur = 0
load = 0
ans = 0
for _ in range(N):
    print(f"[DEBUG] cur: {cur}, load: {load}, ans: {ans}")
    x, a = map(int, input().split())
    ans += abs(cur - x) * load
    cur, load = x, max(0, load + a)

ans += abs(cur) * load
print(ans)
