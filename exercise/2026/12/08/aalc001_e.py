# >>> atcoder-stat >>>
# started_at  = 2026-12-08T05:17:47+09:00
# solved_at   = 2026-12-08T13:46:52+09:00
# duration_ms = 30545179
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from collections.abc import Callable
from typing import Generic, TypeVar

T = TypeVar("T")


class SegTree(Generic[T]):
    _n: int
    _size: int
    _data: list[T]
    _op: Callable[[T, T], T]
    _e: T

    def __init__(self, op: Callable[[T, T], T], e: T, v: int | list[T]) -> None:
        if isinstance(v, int):
            v = [e] * v

        self._n = len(v)
        self._size = 1
        while self._size < self._n:
            self._size <<= 1
        self._data = [e] * (2 * self._size)

        self._op = op
        self._e = e

        for i, x in enumerate(v):
            self.set(i, x)

    def set(self, i: int, x: T) -> None:
        assert 0 <= i < self._n

        p = i + self._size
        self._data[p] = x

        while p > 0:
            p >>= 1
            self._data[p] = self._op(self._data[2 * p], self._data[2 * p + 1])

    def prod(self, l: int, r: int) -> T:
        assert 0 <= l <= r <= self._n

        li, ri = l + self._size, r + self._size
        lv, rv = self._e, self._e

        while li < ri:
            if li & 1:
                lv = self._op(lv, self._data[li])
                li += 1
            li >>= 1

            if ri & 1:
                ri -= 1
                rv = self._op(self._data[ri], rv)
            ri >>= 1

        return self._op(lv, rv)


MOD = 998244353


# X に含まれる (RGB, RG, GB, R, G, B) の個数
V = tuple[int, int, int, int, int, int]


def add(x: V, y: V) -> V:
    x_rgb, x_rg, x_gb, x_r, x_g, x_b = x
    y_rgb, y_rg, y_gb, y_r, y_g, y_b = y

    z_r, z_g, z_b = x_r + y_r, x_g + y_g, x_b + y_b
    z_rg = x_rg + y_rg + x_r * y_g
    z_gb = x_gb + y_gb + x_g * y_b
    z_rgb = x_rgb + y_rgb + x_rg * y_b + x_r * y_gb

    return (z_rgb % MOD, z_rg % MOD, z_gb % MOD, z_r % MOD, z_g % MOD, z_b % MOD)


e: V = (0, 0, 0, 0, 0, 0)

N, Q = map(int, input().split())
(*A,) = map(int, input().split())
S = input()

seg = SegTree(add, e, N)


def new_v(i: int, x: int) -> V:
    return (
        (0, 0, 0, x, 0, 0)
        if S[i] == "R"
        else (0, 0, 0, 0, x, 0)
        if S[i] == "G"
        else (0, 0, 0, 0, 0, x)
    )


for i in range(N):
    seg.set(i, new_v(i, A[i]))

for _ in range(Q):
    q, *args = map(int, input().split())

    if q == 1:
        i, x = args
        i -= 1
        seg.set(i, new_v(i, x))
    else:
        l, r = args
        print(seg.prod(l - 1, r)[0])
