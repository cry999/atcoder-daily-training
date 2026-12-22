# >>> atcoder-stat >>>
# started_at  = 2026-12-23T04:25:38+09:00
# solved_at   = 2026-12-23T07:29:57+09:00
# duration_ms = 11059241
# ac          = true
# editorial   = true
# knowledge   = 2
# translation = 3
# complexity  = 2
# impl        = 2
# verify      = 3
# <<< atcoder-stat <<<

from atcoder.lazysegtree import LazySegTree

MOD = 998244353

I = 2 * 10**5
inv = [0] * (I + 1)
inv[1] = 1
for i in range(2, I + 1):
    q, r = divmod(MOD, i)
    inv[i] = -q * inv[r] % MOD

N, M = map(int, input().split())
(*A,) = map(int, input().split())

F = tuple[int, int]
V = tuple[int, int]


def op(x: V, y: V) -> V:
    return ((x[0] + y[0]) % MOD, (x[1] + y[1]) % MOD)


def mapping(f: F, x: V) -> V:
    a, b = f
    c, d = x
    return ((a * c + b * d) % MOD, d)


def composition(f: F, g: F) -> F:
    a, b = f
    c, d = g
    return ((a * c) % MOD, (a * d + b) % MOD)


seg = LazySegTree(op, (0, 0), mapping, composition, (1, 0), len(A))
for i, e in enumerate(A):
    seg.set(i, (e % MOD, 1))

for _ in range(M):
    l, r, x = map(int, input().split())
    p = r - l + 1
    seg.apply(l - 1, r, ((p - 1) * inv[p] % MOD, x * inv[p] % MOD))

print(*[seg.prod(i, i + 1)[0] for i in range(N)])
