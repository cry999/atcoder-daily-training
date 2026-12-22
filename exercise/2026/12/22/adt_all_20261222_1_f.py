# >>> atcoder-stat >>>
# started_at  = 2026-12-22T16:54:13+09:00
# solved_at   = 2026-12-22T17:23:05+09:00
# duration_ms = 1732601
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
L, R = [0] * N, [0] * N
for i in range(N):
    L[i], R[i] = map(int, input().split())

sum_l, sum_r = sum(L), sum(R)
s = 0
ans: list[int] = []
for i in range(N):
    sum_l -= L[i]
    sum_r -= R[i]
    print(f"[DEBUG] {i=} {sum_l=} {sum_r=} {s=} {ans=}")
    print(f"[DEBUG]   {s-sum_r=} {s-sum_l=} : {L[i]=} {R[i]=}")

    if L[i] <= s - sum_r <= R[i]:
        ans.append(s - sum_r)
        ans.extend(R[i + 1 :])
        break
    elif s - sum_r <= L[i] <= s - sum_l:
        ans.append(L[i])
        s -= L[i]
    else:
        break

if len(ans) == N:
    print("Yes")
    print(*ans)
else:
    print("No")
