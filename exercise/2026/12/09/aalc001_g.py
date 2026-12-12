# >>> atcoder-stat >>>
# started_at  = 2026-12-08T14:26:08+09:00
# solved_at   = 2026-12-09T18:52:04+09:00
# duration_ms = 102356198
# ac          = true
# editorial   = true
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
from collections.abc import Callable
from typing import Generic, TypeVar

Node = TypeVar("Node")
Value = TypeVar("Value")


class LazySegTree(Generic[Node, Value]):  # noqa: UP046
    _op: Callable[[Node, Node], Node]
    _e: Node
    _data: list[Node]

    _mapping: Callable[[Value, Node], Node]
    _composition: Callable[[Value, Value], Value]
    _id: Value
    _lazy: list[Value]

    _n: int
    _size: int
    _log: int

    def __init__(
        self,
        op: Callable[[Node, Node], Node],
        e: Node,
        mapping: Callable[[Value, Node], Node],
        composition: Callable[[Value, Value], Value],
        _id: Value,
        v: int | list[Node],
    ) -> None:
        self._op = op
        self._e = e

        self._mapping = mapping
        self._composition = composition
        self._id = _id

        if isinstance(v, int):
            v = [e] * v

        self._n = len(v)
        self._log = 0
        while (1 << self._log) < self._n:
            self._log += 1
        self._size = 1 << self._log

        self._data = [e] * (2 * self._size)
        self._lazy = [self._id] * self._size

        for i in range(self._n):
            self._data[self._size + i] = v[i]
        for i in range(self._size - 1, 0, -1):
            self._update(i)

    def set(self, i: int, x: Node) -> None:
        assert 0 <= i < self._n

        p = i + self._size

        # まずはたまっている lazy を上から流す
        for k in range(self._log, 0, -1):
            self._push(p >> k)

        # 値をセットして上に伝搬
        self._data[p] = x
        for k in range(1, self._log + 1):
            self._update(p >> k)

    def apply(self, left: int, right: int, v: Value) -> None:
        assert 0 <= left <= right <= self._n
        if left == right:
            # 対象が空集合
            return

        left += self._size
        right += self._size

        # まずは関係している箇所に溜まっている lazy を上から流す
        self._push_range(left, right)

        i, j = left, right
        while i < j:
            if i & 1:
                self._all_apply(i, v)
                i += 1
            i >>= 1
            if j & 1:
                j -= 1
                self._all_apply(j, v)
            j >>= 1

        for i in range(1, self._log + 1):
            mask = (1 << i) - 1

            if left & mask:
                self._update(left >> i)

            if right & mask:
                self._update((right - 1) >> i)

    def prod(self, left: int, right: int) -> Node:
        assert 0 <= left <= right <= self._n

        if left == right:
            return self._e

        li, ri = left + self._size, right + self._size
        lv, rv = self._e, self._e

        self._push_range(li, ri)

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

    def _update(self, k: int) -> None:
        self._data[k] = self._op(self._data[2 * k], self._data[2 * k + 1])

    def _all_apply(self, k: int, f: Value) -> None:
        # 自分自身に反映
        self._data[k] = self._mapping(f, self._data[k])
        # 子がいるなら lazy に貯めておく
        if k < self._size:
            self._lazy[k] = self._composition(f, self._lazy[k])

    def _push(self, k: int) -> None:
        f = self._lazy[k]
        if f == self._id:
            return
        self._lazy[k] = self._id

        self._all_apply(2 * k, f)
        self._all_apply(2 * k + 1, f)

    def _push_range(self, left: int, right: int) -> None:
        for i in range(self._log, 0, -1):
            mask = (1 << i) - 1

            if left & mask:
                self._push(left >> i)

            if right & mask:
                self._push((right - 1) >> i)


N, Q = map(int, input().split())
(*A,) = map(int, input().split())

MOD = 998244353

# (sum A[i]^0, sum A[i]^1, sum A[i]^2, sum A[i]^3, sum A[i]^4)
# 最初の要素は実質この範囲に含まれる要素数
V = tuple[int, int, int, int, int]

e: V = (0, 0, 0, 0, 0)


def new_v(x: int) -> V:
    return (
        1,
        x % MOD,
        x * x % MOD,
        x * x * x % MOD,
        x * x * x * x % MOD,
    )


def op(x: V, y: V) -> V:
    return (
        (x[0] + y[0]) % MOD,
        (x[1] + y[1]) % MOD,
        (x[2] + y[2]) % MOD,
        (x[3] + y[3]) % MOD,
        (x[4] + y[4]) % MOD,
    )


def mapping(f: int, x: V) -> V:
    if f == 0:
        return x

    s0, s1, s2, s3, s4 = x

    f2 = f * f % MOD
    f3 = f2 * f % MOD
    f4 = f2 * f2 % MOD

    return (
        s0,
        (s1 + f * s0) % MOD,
        (s2 + 2 * f * s1 + f2 * s0) % MOD,
        (s3 + 3 * f * s2 + 3 * f2 * s1 + f3 * s0) % MOD,
        (s4 + 4 * f * s3 + 6 * f2 * s2 + 4 * f3 * s1 + f4 * s0) % MOD,
    )


def composition(f: int, g: int) -> int:
    return (f + g) % MOD


seg = LazySegTree(op, e, mapping, composition, 0, [new_v(a) for a in A])
for _ in range(Q):
    q, *args = map(int, input().split())

    if q == 1:
        l, r, x = args
        seg.apply(l - 1, r, x)

    else:
        l, r, k = args
        print(seg.prod(l - 1, r)[k])
