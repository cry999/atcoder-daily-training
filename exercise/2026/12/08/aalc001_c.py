# >>> atcoder-stat >>>
# started_at  = 2026-12-08T00:45:28+09:00
# solved_at   = 2026-12-08T01:11:24+09:00
# duration_ms = 1556939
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

    def __init__(self, n: int, op: Callable[[T, T], T], e: T) -> None:
        self._n = n
        size = 1
        while size < n:
            size <<= 1
        self._size = size
        self._data = [e] * (2 * self._size)

        self._op = op
        self._e = e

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


def add(x: int, y: int) -> int:
    return x + y


N, Q = map(int, input().split())
(*A,) = map(int, input().split())

seg = SegTree(N, add, 0)
for i, a in enumerate(A):
    seg.set(i, a)

for _ in range(Q):
    q, *args = map(int, input().split())

    if q == 1:
        i, x = args
        seg.set(i - 1, x)
    elif q == 2:
        l, t = args
        lo, hi = l - 1, N + 1
        while hi - lo > 1:
            x = (lo + hi) // 2

            if seg.prod(l - 1, x) >= t:
                hi = x
            else:
                lo = x
        print(hi)
    else:
        r, t = args
        lo, hi = 0, r + 1
        while hi - lo > 1:
            x = (lo + hi) // 2

            if seg.prod(x - 1, r) >= t:
                lo = x
            else:
                hi = x
        print(lo)
