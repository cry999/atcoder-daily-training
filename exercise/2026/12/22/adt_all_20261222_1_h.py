# >>> atcoder-stat >>>
# started_at  = 2026-12-22T17:41:00+09:00
# solved_at   = 2026-12-22T17:54:11+09:00
# duration_ms = 791242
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
        self._size = 1 << (self._n - 1).bit_length()
        self._data = [e] * (2 * self._size)
        for i in range(self._n):
            self._data[self._size + i] = v[i]

        self._op = op
        self._e = e

    def set(self, i: int, x: T) -> None:
        assert 0 <= i < self._n

        p = i + self._size
        self._data[p] = x

        while p > 1:
            p >>= 1
            self._data[p] = self._op(self._data[p << 1], self._data[p << 1 | 1])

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


N, D = map(int, input().split())
(*A,) = map(int, input().split())

M = 10**6
seg = SegTree(max, 0, 2 * M + 1)

for a in A:
    x = seg.prod(a - D + M, a + D + 1 + M)
    seg.set(a + M, x + 1)

print(seg.prod(0, 2 * M + 1))
