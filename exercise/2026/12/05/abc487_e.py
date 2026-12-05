# >>> atcoder-stat >>>
# started_at  = 2026-12-05T21:41:03+09:00
# solved_at   = 2026-12-05T21:53:13+09:00
# duration_ms = 730977
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from math import gcd

MOD = 998244353


def factorize(n: int) -> dict[int, int]:
    res: dict[int, int] = {}
    p = 2
    while p * p <= n:
        while n % p == 0:
            res[p] = res.get(p, 0) + 1
            n //= p
        p += 1 if p == 2 else 2

    if n > 1:
        res[n] = 1

    return res


def phi(n: int) -> int:
    res = n
    for p in factorize(n):
        res -= res // p
    return res


def order(n: int) -> int:
    """10 の法 n における乗法的位数"""
    if n == 1:
        return 1

    d = phi(n)

    for p in factorize(d):
        while d % p == 0:
            if pow(10, d // p, n) != 1:
                break
            d //= p

    return d


def solve(A: int, B: int, K: int) -> int:
    if gcd(A, 10) != 1:
        return -1

    a = order(A)

    if gcd(B, 10) != 1:
        n = a * K
    else:
        b = order(B)
        c = b // gcd(a, b)

        if c == 1:
            return -1

        n = a * (K + (K - 1) // (c - 1))

    return (pow(10, n, MOD) - 1) % MOD


A, B, K = map(int, input().split())
print(solve(A, B, K))
