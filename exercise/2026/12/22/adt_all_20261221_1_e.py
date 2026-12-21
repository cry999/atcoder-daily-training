# >>> atcoder-stat >>>
# started_at  = 2026-12-22T05:00:26+09:00
# solved_at   = 2026-12-22T05:05:18+09:00
# duration_ms = 292783
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
(*A,) = map(int, input().split())

stack: list[list[int]] = []
for a in A:
    if stack and stack[-1][0] == a:
        stack[-1][1] += 1
    else:
        stack.append([a, 1])

    if stack[-1][1] == 4:
        stack.pop()

print(sum(c for _, c in stack))
