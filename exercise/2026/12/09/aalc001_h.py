# >>> atcoder-stat >>>
# started_at  = 2026-12-09T18:52:11+09:00
# solved_at   = 2026-12-09T19:22:52+09:00
# duration_ms = 1841934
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
        while p > 0:
            p >>= 1
            self._data[p] = self._op(self._data[2 * p], self._data[2 * p + 1])

    def get(self, i: int) -> T:
        assert 0 <= i < self._n
        return self._data[i + self._size]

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

N, Q = map(int, input().split())
(*A,) = map(int, input().split())

# (add before mod, add after mod, has mod)
V = tuple[int, int, bool]

e: V = (0, 0, False)


def op(x: V, y: V) -> V:
    if y[2]:
        return ((x[0] + x[1] + y[0]) % MOD, y[1], True)
    return (x[0], x[1] + y[1], x[2])


seg = SegTree(op, e, [(0, a, a == 0) for a in A])
for _ in range(Q):
    q, *args = map(int, input().split())

    if q == 1:
        i, x = args
        seg.set(i - 1, (0, x, x == 0))

    else:
        l, r, x = args

        before, after, has_mod = seg.prod(l - 1, r)
        if has_mod:
            print((x + before) % MOD + after)
        else:
            print(x + after)
