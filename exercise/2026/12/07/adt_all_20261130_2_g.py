# >>> atcoder-stat >>>
# started_at  = 2026-12-07T19:04:43+09:00
# solved_at   = 2026-12-07T19:28:30+09:00
# duration_ms = 1427466
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
M = 10**9

# X[i] := i 桁の良い数
X: list[set[int]] = [set(), {1, 2, 4, 8}]
pow10 = [1] * 11
for i in range(1, 11):
    pow10[i] = pow10[i - 1] * 10

i = 2
s = 4
last = 8
while s <= N:
    x: set[int] = set()
    while last * 2 <= pow10[i]:
        last *= 2
        x.add(last)

    for j in range(1, i):
        k = i - j
        if j > k:
            break
        x |= {a * pow10[k] + b for a in X[j] for b in X[k] if a * pow10[k] + b <= M}
        x |= {b * pow10[j] + a for a in X[j] for b in X[k] if b * pow10[j] + a <= M}

    i += 1
    s += len(x)
    X.append(x)


Y = sorted({x for i in range(len(X)) for x in X[i]})
print(Y[N - 1])
