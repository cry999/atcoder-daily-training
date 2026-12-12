# >>> atcoder-stat >>>
# started_at  = 2026-12-10T06:11:04+09:00
# solved_at   = 2026-12-10T16:21:43+09:00
# duration_ms = 36639732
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

MOD = 998244353

T = TypeVar("T")


class SegTree(Generic[T]):
    _n: int
    _size: int
    _data: list[T]

    _e: T
    _op: Callable[[T, T], T]

    def __init__(self, op: Callable[[T, T], T], e: T, v: int | list[T]) -> None:
        if isinstance(v, int):
            v = [e] * v

        self._n = len(v)
        self._size = 1
        while self._size < self._n:
            self._size <<= 1

        self._e = e
        self._op = op

        self._data = [e] * (2 * self._size)
        for i, x in enumerate(v):
            self._data[i + self._size] = x
        for i in range(self._size - 1, 0, -1):
            self._data[i] = self._op(self._data[i << 1], self._data[i << 1 | 1])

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


N, Q = map(int, input().split())
(*A,) = map(int, input().split())

queries = [tuple(map(int, input().split())) for _ in range(Q)]

targets = set(A)
for q, *args in queries:
    if q == 3:
        continue
    targets.add(args[0])

index: dict[int, int] = {}
for i, a in enumerate(sorted(targets)):
    index[a] = i
    i += 1

# nums[i] := index[i] に対応する数の個数
nums = [0] * len(index)
for a in A:
    nums[index[a]] += 1

# 区間内の (傾斜付きの和, ただの和, 要素数)
V = tuple[int, int, int]

e: V = (0, 0, 0)


def op(x: V, y: V) -> V:
    if x == e:
        return y

    # 左側の要素数の分だけ、右側の傾斜付きの和は増加する
    return (
        (x[0] + y[0] + y[1] * x[2]) % MOD,
        (x[1] + y[1]) % MOD,
        (x[2] + y[2]) % MOD,
    )


def new_v(a: int, n: int) -> V:
    return (a * n * (n + 1) // 2 % MOD, a * n % MOD, n)


seg = SegTree(op, e, [e for _ in range(len(index))])
for a in set(A):
    n = nums[index[a]]
    seg.set(index[a], new_v(a, n))

for q, *args in queries:
    if q == 1:
        x = args[0]
        i = index[x]
        n = nums[i] = nums[i] + 1
        seg.set(i, new_v(x, n))

    elif q == 2:
        x = args[0]
        i = index[x]
        n = nums[i] = max(0, nums[i] - 1)
        seg.set(i, new_v(x, n))

    else:
        print(seg.prod(0, len(index))[0])
