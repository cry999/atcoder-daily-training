# >>> atcoder-stat >>>
# started_at  = 2026-12-08T13:59:38+09:00
# solved_at   = 2026-12-08T14:25:11+09:00
# duration_ms = 1533190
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

        self._op = op
        self._e = e
        self._data = [e] * (self._size * 2)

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

# [l, r) に含まれる (最大の連続数, 左端の数値 l, l の連続数, 右端の数値 r, r の連続数, 1 つの数字だけか ?)
V = tuple[int, int, int, int, int, bool]
e: V = (0, -1, 0, -1, 0, True)


def add(left: V, right: V) -> V:
    # (ll, lr), (rl, rr) の並びになっているので、lr と rl が合体する可能性がある
    l_max, ll, lln, lr, lrn, l_only = left
    r_max, rl, rln, rr, rrn, r_only = right

    max_seq = max(l_max, r_max)
    if lr == rl != -1:
        max_seq = max(max_seq, lrn + rln)
        if l_only:
            lln += rln
        if r_only:
            rrn += lrn

    return (max_seq, ll, lln, rr, rrn, l_only and r_only and lr == rl)


def new_v(x: int) -> V:
    return (1, x, 1, x, 1, True)


seg = SegTree(add, e, [new_v(a) for a in A])

for _ in range(Q):
    q, *args = map(int, input().split())

    if q == 1:
        i, x = args
        i -= 1
        seg.set(i, new_v(x))
    else:
        l, r = args
        print(seg.prod(l - 1, r)[0])
