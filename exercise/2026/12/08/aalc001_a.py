# >>> atcoder-stat >>>
# started_at  = 2026-12-07T23:43:36+09:00
# solved_at   = 2026-12-08T00:21:37+09:00
# duration_ms = 2281331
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

N, Q = map(int, input().split())
(*A,) = map(int, input().split())


T = TypeVar("T")


class SegTree(Generic[T]):
    n: int
    size: int
    op: Callable[[T, T], T]
    e: T
    data: list[T]

    def __init__(self, n: int, op: Callable[[T, T], T], e: T) -> None:
        self.n = n
        self.size = 1
        while self.size < n:
            self.size <<= 1
        self.op = op
        self.e = e
        self.data = [e] * (2 * self.size)

    def set(self, i: int, x: T) -> None:
        assert 0 <= i < self.n

        p = i + self.size
        self.data[p] = x

        while p > 0:
            p >>= 1
            self.data[p] = self.op(self.data[2 * p], self.data[2 * p + 1])

    def prod(self, *, l: int = 0, r: int | None = None) -> T:
        if r is None:
            r = self.n
        assert 0 <= l <= r <= self.n

        li, ri = l + self.size, r + self.size
        lv, rv = self.e, self.e

        while li < ri:
            if li & 1:
                lv = self.op(lv, self.data[li])
                li += 1
            li >>= 1
            if ri & 1:
                ri -= 1
                rv = self.op(self.data[ri], rv)
            ri >>= 1
        return self.op(lv, rv)


seg = SegTree(N, min, 10**18)
for i, a in enumerate(A):
    seg.set(i, a)

for _ in range(Q):
    q, *args = map(int, input().split())
    if q == 1:
        i, x = args
        seg.set(i - 1, x)
    else:
        l, r = args
        print(seg.prod(l=l - 1, r=r))
