# >>> atcoder-stat >>>
# started_at  = 2026-12-04T12:43:09+09:00
# solved_at   = 2026-12-04T18:50:11+09:00
# duration_ms = 22022350
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import functools

A = [a for _ in range(3) for a in map(int, input().split())]

BINGO = [
    # rows
    (0, 1, 2),
    (3, 4, 5),
    (6, 7, 8),
    # cols
    (0, 3, 6),
    (1, 4, 7),
    (2, 5, 8),
    # diags
    (0, 4, 8),
    (2, 4, 6),
]

pow3 = [1] * 9
for i in range(8):
    pow3[i + 1] = pow3[i] * 3


def get(s: int, p: int):
    assert 0 <= p < 9
    return (s // pow3[p]) % 3


def set(s: int, p: int, v: int):
    assert get(s, p) == 0 and v in (1, 2)
    return s + v * pow3[p]


@functools.cache
def dfs(s: int) -> int:
    for i, j, k in BINGO:
        if get(s, i) == get(s, j) == get(s, k) != 0:
            return get(s, i)

    turn = sum(get(s, p) != 0 for p in range(9))
    if turn == 9:
        diff = sum(A[i] if get(s, i) == 1 else -A[i] for i in range(9))
        return 1 if diff > 0 else 2

    player = turn % 2 + 1
    if any(get(s, p) == 0 and dfs(set(s, p, player)) == player for p in range(9)):
        return player
    return 3 - player


print(["Draw", "Takahashi", "Aoki"][dfs(0)])
