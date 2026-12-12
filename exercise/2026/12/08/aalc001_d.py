# >>> atcoder-stat >>>
# started_at  = 2026-12-08T01:11:30+09:00
# ac          = true
# editorial   = true
# knowledge   = 3
# translation = 1
# complexity  = 3
# impl        = 2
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

        self._op = op
        self._e = e

        self._data = [e] * (2 * self._size)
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


N, Q = map(int, input().split())
(*A,) = map(int, input().split())

# X に含まれる (0 の個数, 1 の個数, 2 の個数, 転倒数)
V = tuple[int, int, int, int]


def op(left: V, right: V) -> V:
    return (
        left[0] + right[0],
        left[1] + right[1],
        left[2] + right[2],
        left[3] + right[3] + left[2] * (right[1] + right[0]) + left[1] * right[0],
    )


e: V = (0, 0, 0, 0)
init = [
    (1, 0, 0, 0),
    (0, 1, 0, 0),
    (0, 0, 1, 0),
]
seg = SegTree(op, e, [init[A[i]] for i in range(N)])

for _ in range(Q):
    q, *args = map(int, input().split())
    if q == 1:
        i, x = args
        seg.set(i - 1, init[x])
    else:
        l, r = args
        print(seg.prod(l - 1, r)[3])
