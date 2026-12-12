# >>> atcoder-stat >>>
# started_at  = 2026-12-09T19:45:41+09:00
# solved_at   = 2026-12-09T21:27:21+09:00
# duration_ms = 6100276
# ac          = true
# editorial   = true
# knowledge   = 1
# translation = 2
# complexity  = 2
# impl        = 1
# verify      = 2
# <<< atcoder-stat <<<
import sys
from collections.abc import Callable
from typing import Generic, TypeVar

input = sys.stdin.buffer.readline

T = TypeVar("T")


class SegTree(Generic[T]):  # noqa: UP046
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

        self._op = op
        self._e = e

        self._data = [e] * (2 * self._size)
        for i, x in enumerate(v):
            self._data[i + self._size] = x
        for i in range(self._size - 1, 0, -1):
            self._data[i] = self._op(self._data[2 * i], self._data[2 * i + 1])

    def set(self, i: int, x: T) -> None:
        assert 0 <= i < self._n

        p = i + self._size
        self._data[p] = x

        while p > 1:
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

    def cover(self, l: int, r: int) -> list[T]:
        assert 0 <= l <= r <= self._n

        li, ri = l + self._size, r + self._size
        lv: list[T] = []
        rv: list[T] = []

        while li < ri:
            if li & 1:
                lv.append(self._data[li])
                li += 1
            li >>= 1
            if ri & 1:
                ri -= 1
                rv.append(self._data[ri])
            ri >>= 1

        lv.extend(reversed(rv))
        return lv


N, Q = map(int, input().split())
(*A,) = map(int, input().split())

INF = 10**18

# max-plus 行列の 8 要素
#
# 0 a b d e
# - s c f g
# - - 0 a b
# - - - s c
# - - - - 0
#
# M = (s, a, b, c, d, e, f, g)
# L x R を計算するとき、
# s = max(Ls + Rs)
# a = max(Ra, La + Rs)
# b = max(Rb, La + Rc, Lb)
# c = max(Ls + Rc, Lc)
# d = max(Rd, La + Rf, Lb + Ra, Ld + Rs)
# e = max(Re, La + Rg, Lb + Rb, Ld + Rc, Le)
# f = max(Ls + Rf, Lc + Ra, Lf + Rs)
# g = max(Ls + Rg, Lc + Rb, Lf + Rc, Lg)
M = tuple[int, ...]

IDENTITY: M = (0,) + (-INF,) * 7


def op(x: M, y: M) -> M:
    ls, la, lb, lc, ld, le, lf, lg = x
    rs, ra, rb, rc, rd, re, rf, rg = y
    return (
        ls + rs,  # s
        max(ra, la + rs),  # a
        max(rb, la + rc, lb),  # b
        max(ls + rc, lc),  # c
        max(rd, la + rf, lb + ra, ld + rs),  # d
        max(re, la + rg, lb + rb, ld + rc, le),  # e
        max(ls + rf, lc + ra, lf + rs),  # f
        max(ls + rg, lc + rb, lf + rc, lg),  # g
    )


def matrix(x: int) -> M:
    return (x, x, 0, 0, x, 0, x, 0)


seg = SegTree(op, IDENTITY, [matrix(a) for a in A])
ans: list[str] = []
for _ in range(Q):
    q, *args = map(int, input().split())

    if q == 1:
        i, x = args
        seg.set(i - 1, matrix(x))

    else:
        l, r = args
        _, a, b, _, d, e, *_ = IDENTITY
        for m in seg.cover(l - 1, r):
            a, b, d, e = (
                max(m[1], a + m[0]),
                max(m[2], a + m[3], b),
                max(m[4], a + m[6], b + m[1], d + m[0]),
                max(m[5], a + m[7], b + m[2], d + m[3], e),
            )

        ans.append(str(max(0, a, b, d, e)))
print(*ans, sep="\n")
