# >>> atcoder-stat >>>
# started_at  = 2026-12-12T22:00:27+09:00
# solved_at   = 2026-12-12T22:37:21+09:00
# duration_ms = 2214166
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())

MOD = 998244353
INV2 = 499122177  # 1 / 2 mod MOD

# p[x] := x が一度も出現しない確率
p = [1] * (2 * N + 1)

# 独立でない数字のペア
deps: set[tuple[int, int]] = set()

for _ in range(N):
    a, b = map(int, input().split())

    if a == b:
        p[a] = 0
    else:
        p[a] = p[a] * INV2 % MOD
        p[b] = p[b] * INV2 % MOD

        deps.add((min(a, b), max(a, b)))

# E[S]
e = (len(p) - sum(p)) % MOD

# E[S]^2
ans = e * e % MOD
ans = (ans + sum(p[x] * (1 - p[x]) for x in range(2 * N + 1))) % MOD
ans = (ans - sum(2 * p[x] * p[y] for x, y in deps)) % MOD

print(ans)
