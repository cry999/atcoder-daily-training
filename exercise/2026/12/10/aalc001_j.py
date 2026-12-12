# >>> atcoder-stat >>>
# started_at  = 2026-12-10T04:25:54+09:00
# solved_at   = 2026-12-10T06:03:51+09:00
# duration_ms = 5877761
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 2
# verify      = 3
# <<< atcoder-stat <<<
import bisect
from collections.abc import Callable
from typing import Generic, TypeVar

T = TypeVar("T")
F = TypeVar("F")


class LazySegTree(Generic[T, F]):  # noqa: UP046
    _n: int
    _size: int
    _log: int
    _data: list[T]
    _lazy: list[F]

    _op: Callable[[T, T], T]
    _e: T

    _mapping: Callable[[F, T], T]
    _composition: Callable[[F, F], F]
    _id: F

    def __init__(
        self,
        op: Callable[[T, T], T],
        e: T,
        mapping: Callable[[F, T], T],
        composition: Callable[[F, F], F],
        _id: F,
        v: int | list[T],
    ) -> None:
        if isinstance(v, int):
            v = [e] * v

        self._n = len(v)
        self._log = 0
        while (1 << self._log) < self._n:
            self._log += 1
        self._size = 1 << self._log

        self._op = op
        self._e = e

        self._mapping = mapping
        self._composition = composition
        self._id = _id

        self._data = [e] * (2 * self._size)
        self._lazy = [_id] * self._size

        for i, x in enumerate(v):
            self._data[i + self._size] = x
        for i in range(self._size - 1, 0, -1):
            self._update(i)

    def set(self, k: int, x: T) -> None:
        assert 0 <= k < self._n

        p = k + self._size
        for i in range(self._log, 0, -1):
            self._push(p >> i)

        self._data[p] = x
        for i in range(1, self._log + 1):
            self._update(p >> i)

    def apply(self, l: int, r: int, f: F) -> None:
        assert 0 <= l <= r <= self._n

        li, ri = l + self._size, r + self._size

        for i in range(self._log, 0, -1):
            mask = (1 << i) - 1
            if li & mask:
                self._push(li >> i)
            if ri & mask:
                self._push((ri - 1) >> i)

        while li < ri:
            if li & 1:
                self._all_apply(li, f)
                li += 1
            li >>= 1
            if ri & 1:
                ri -= 1
                self._all_apply(ri, f)
            ri >>= 1

        li, ri = l + self._size, r + self._size
        for i in range(1, self._log + 1):
            mask = (1 << i) - 1
            if li & mask:
                self._update(li >> i)
            if ri & mask:
                self._update((ri - 1) >> i)

    def prod(self, l: int, r: int) -> T:
        assert 0 <= l <= r <= self._n

        if l == r:
            return self._e

        li, ri = l + self._size, r + self._size
        for i in range(self._log, 0, -1):
            mask = (1 << i) - 1
            if li & mask:
                self._push(li >> i)
            if ri & mask:
                self._push((ri - 1) >> i)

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

    def _push(self, k: int) -> None:
        assert 1 <= k < self._size

        f = self._lazy[k]
        if f == self._id:
            return
        self._lazy[k] = self._id

        self._all_apply(k << 1, f)
        self._all_apply(k << 1 | 1, f)

    def _all_apply(self, k: int, f: F) -> None:
        self._data[k] = self._mapping(f, self._data[k])
        if k < self._size:
            self._lazy[k] = self._composition(f, self._lazy[k])

    def _update(self, k: int) -> None:
        self._data[k] = self._op(self._data[k << 1], self._data[k << 1 | 1])


Q = int(input())
queries = [tuple(map(int, input().split())) for _ in range(Q)]

# 区切り位置
seps = {1, 10**18 + 1}
for t, l, r in queries:
    seps.add(l)
    seps.add(r + 1)

comp = sorted(seps)

V = tuple[int, int]

e = (0, 0)


def op(a: V, b: V) -> V:
    return (a[0] + b[0], a[1] + b[1])


def mapping(f: int, x: V) -> V:
    if f == 0:
        return x
    return (x[1], x[0])


def composition(f: int, g: int) -> int:
    return f ^ g


seg = LazySegTree(
    op,
    e,
    mapping,
    composition,
    0,
    [(comp[i + 1] - comp[i], 0) for i in range(len(comp) - 1)],
)

for t, l, r in queries:
    i = bisect.bisect_left(comp, l)
    j = bisect.bisect_left(comp, r + 1)

    if t == 1:
        seg.apply(i, j, 1)
    else:
        print(seg.prod(i, j)[1])
