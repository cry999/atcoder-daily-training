# >>> atcoder-stat >>>
# started_at  = 2026-12-10T16:22:41+09:00
# solved_at   = 2026-12-10T18:27:43+09:00
# duration_ms = 7502202
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from collections.abc import Callable
from itertools import permutations
from typing import Generic, TypeVar

T = TypeVar("T")
F = TypeVar("F")


class LazySegTree(Generic[T, F]):  # noqa: UP046
    _n: int
    _log: int
    _size: int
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
        id_: F,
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
        self._id = id_

        self._data = [e] * (2 * self._size)
        for i, x in enumerate(v):
            self._data[i + self._size] = x
        for i in range(self._size - 1, 0, -1):
            self._update(i)

        self._lazy = [self._id] * self._size

    def apply(self, l: int, r: int, f: F) -> None:
        """区間 [l, r) に f を作用させる"""
        assert 0 <= l <= r <= self._n

        self._push_range(l, r)

        li, ri = l + self._size, r + self._size
        while li < ri:
            if li & 1:
                self._apply(li, f)
                li += 1
            li >>= 1

            if ri & 1:
                ri -= 1
                self._apply(ri, f)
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

        self._push_range(l, r)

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

    def max_right(self, l: int, g: Callable[[T], bool]) -> int:
        """全ての l <= x < r に対して g(x) = True を満たす最大の r を返す"""
        assert 0 <= l <= self._n
        assert g(self._e)

        if l == self._n:
            return self._n

        li = l + self._size

        # 上から下に lazy を流す
        for i in range(self._log, 0, -1):
            self._push(li >> i)

        lv = self._e
        while True:
            while li & 1 == 0:
                li >>= 1

            nxt = self._op(lv, self._data[li])
            if not g(nxt):
                while li < self._size:
                    self._push(li)
                    li <<= 1

                    nxt = self._op(lv, self._data[li])
                    if g(nxt):
                        lv = nxt
                        li += 1
                return li - self._size

            lv = nxt
            li += 1

            if li & -li == li:
                break

        return self._n

    def _apply(self, k: int, f: F) -> None:
        """上からもらった lazy を k に適用する。下にはまだ渡さないので k の lazy に貯めておく"""
        assert 0 < k < 2 * self._size

        self._data[k] = self._mapping(f, self._data[k])
        if k < self._size:
            self._lazy[k] = self._composition(f, self._lazy[k])

    def _push_range(self, l: int, r: int) -> None:
        """[l, r) に関係するノードに溜まっている lazy を上から下に流す"""
        assert 0 <= l <= r <= self._n

        li, ri = l + self._size, r + self._size
        for i in range(self._log, 0, -1):
            mask = (1 << i) - 1
            if li & mask:
                self._push(li >> i)
            if ri & mask:
                self._push((ri - 1) >> i)

    def _push(self, k: int) -> None:
        """k の lazy を下に流す"""
        assert 0 < k < self._size

        f = self._lazy[k]
        if f == self._id:
            return
        self._lazy[k] = self._id

        self._apply(k << 1, f)
        self._apply(k << 1 | 1, f)

    def _update(self, k: int) -> None:
        assert 0 < k < self._size

        self._data[k] = self._op(self._data[k << 1], self._data[k << 1 | 1])


N, Q = map(int, input().split())
(*A,) = map(int, input().split())
(*B,) = map(int, input().split())
(*C,) = map(int, input().split())


# (A, B, C の総和, A, B, C の区間の左端からの和の最大値)
V = tuple[int, int, int, int, int, int]

e: V = (0, 0, 0, 0, 0, 0)


def op(x: V, y: V) -> V:
    return (
        x[0] + y[0],
        x[1] + y[1],
        x[2] + y[2],
        max(x[3], x[0] + y[3]),
        max(x[4], x[1] + y[4]),
        max(x[5], x[2] + y[5]),
    )


# G = tuple[int, int, int]
G = int

# identity: G = (0, 1, 2)
identity: G = 0

(*perms,) = permutations(range(3))
index = {p: i for i, p in enumerate(perms)}

MAP = [(a, b, c, a + 3, b + 3, c + 3) for a, b, c in perms]


def mapping(f: G, x: V) -> V:
    a, b, c, d, e, f = MAP[f]
    return (x[a], x[b], x[c], x[d], x[e], x[f])


COMPOSE = [[index[(g[f[0]], g[f[1]], g[f[2]])] for g in perms] for f in perms]


def composition(f: G, g: G) -> G:
    """f を g の後に作用させる合成"""
    # return (g[f[0]], g[f[1]], g[f[2]])
    return COMPOSE[f][g]


seg = LazySegTree(
    op,
    e,
    mapping,
    composition,
    identity,
    [(a, b, c, max(0, a), max(0, b), max(0, c)) for a, b, c in zip(A, B, C)],
)

ops: list[G] = [
    identity,
    index[(1, 0, 2)],  # q == 1: A <-> B
    index[(0, 2, 1)],  # q == 2: B <-> C
    index[(2, 1, 0)],  # q == 3: A <-> C
]


def predicate(x: V) -> bool:
    return x[3] <= 0


for _ in range(Q):
    q, *args = map(int, input().split())

    if q < 4:
        # A <-> B (BAC)
        l, r = args
        seg.apply(l - 1, r, ops[q])

    else:
        # print(sum(A[i..j]) > 0 となる最小の j)
        i = args[0] - 1
        hi = seg.max_right(i, predicate)
        print(hi + 1)
