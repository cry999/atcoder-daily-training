# >>> atcoder-stat >>>
# started_at  = 2026-12-08T00:21:42+09:00
# solved_at   = 2026-12-08T00:45:22+09:00
# duration_ms = 1420974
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

Node = TypeVar("Node")
Lazy = TypeVar("Lazy")


def _ceil_pow2(n: int) -> int:
    x = 0
    while (1 << x) < n:
        x += 1

    return x


class LazySegTree(Generic[Node, Lazy]):
    _op: Callable[[Node, Node], Node]
    _e: Node
    _mapping: Callable[[Lazy, Node], Node]
    _composition: Callable[[Lazy, Lazy], Lazy]
    _id: Lazy

    _n: int
    _size: int
    _log: int
    _data: list[Node]
    _lazy: list[Lazy]

    def __init__(
        self,
        op: Callable[[Node, Node], Node],
        e: Node,
        mapping: Callable[[Lazy, Node], Node],
        composition: Callable[[Lazy, Lazy], Lazy],
        id_: Lazy,
        v: int | list[Node],
    ) -> None:
        self._op = op
        self._e = e
        self._mapping = mapping
        self._composition = composition
        self._id = id_

        if isinstance(v, int):
            v = [e] * v

        self._n = len(v)
        self._log = _ceil_pow2(self._n)
        self._size = 1 << self._log
        self._data = [e] * (2 * self._size)
        self._lazy = [self._id] * self._size
        for i in range(self._n):
            self._data[self._size + i] = v[i]
        for i in range(self._size - 1, 0, -1):
            self._update(i)

    def set(self, p: int, x: Node) -> None:
        assert 0 <= p < self._n

        p += self._size
        for i in range(self._log, 0, -1):
            self._push(p >> i)
        self._data[p] = x
        for i in range(1, self._log + 1):
            self._update(p >> i)

    def get(self, p: int) -> Node:
        assert 0 <= p < self._n

        p += self._size
        for i in range(self._log, 0, -1):
            self._push(p >> i)
        return self._data[p]

    def prod(self, *, left: int = 0, right: int | None = None) -> Node:
        if right is None:
            right = self._n
        assert 0 <= left <= right <= self._n

        if left == right:
            return self._e

        left += self._size
        right += self._size

        for i in range(self._log, 0, -1):
            if ((left >> i) << i) != left:
                self._push(left >> i)
            if ((right >> i) << i) != right:
                self._push((right - 1) >> i)

        sml = self._e
        smr = self._e
        while left < right:
            if left & 1:
                sml = self._op(sml, self._data[left])
                left += 1
            if right & 1:
                right -= 1
                smr = self._op(self._data[right], smr)
            left >>= 1
            right >>= 1

        return self._op(sml, smr)

    def apply(
        self,
        left: int,
        right: int,
        f: Lazy,
    ) -> None:
        assert 0 <= left <= right <= self._n
        if left == right:
            return

        left += self._size
        right += self._size

        for i in range(self._log, 0, -1):
            if ((left >> i) << i) != left:
                self._push(left >> i)
            if ((right >> i) << i) != right:
                self._push((right - 1) >> i)

        l2 = left
        r2 = right
        while left < right:
            if left & 1:
                self._all_apply(left, f)
                left += 1
            if right & 1:
                right -= 1
                self._all_apply(right, f)
            left >>= 1
            right >>= 1
        left = l2
        right = r2

        for i in range(1, self._log + 1):
            if ((left >> i) << i) != left:
                self._update(left >> i)
            if ((right >> i) << i) != right:
                self._update((right - 1) >> i)

    def _update(self, k: int) -> None:
        self._data[k] = self._op(self._data[2 * k], self._data[2 * k + 1])

    def _all_apply(self, k: int, f: Lazy) -> None:
        self._data[k] = self._mapping(f, self._data[k])
        if k < self._size:
            self._lazy[k] = self._composition(f, self._lazy[k])

    def _push(self, k: int) -> None:
        self._all_apply(2 * k, self._lazy[k])
        self._all_apply(2 * k + 1, self._lazy[k])
        self._lazy[k] = self._id


def op(a: int, b: int) -> int:
    return min(a, b)


def mapping(f: int, x: int) -> int:
    return f + x


def composition(f: int, g: int) -> int:
    return f + g


N, Q = map(int, input().split())
(*A,) = map(int, input().split())
seg = LazySegTree(op, 10**18, mapping, composition, 0, A)

for _ in range(Q):
    q, *args = map(int, input().split())

    if q == 1:
        l, r, x = args
        seg.apply(l - 1, r, x)
    else:
        l, r = args
        print(seg.prod(left=l - 1, right=r))
