import os
import sys
from dataclasses import dataclass

INF = 10**18
OFFSET = 10**6

D = int(input())
(*C,) = map(int, input().split())
S = [list(map(int, input().split())) for _ in range(D)]
rank_per_day = [
    sorted(range(26), key=lambda i: S[d][i], reverse=True) for d in range(D)
]
for d in range(D):
    r = rank_per_day[d]

    # その日のスコアで上位 13 種類かつトップスコアの 80 % 以上のものだけ候補に残す
    while S[d][r[0]] * 4 > S[d][r[-1]] * 5:
        rank_per_day[d].pop()

SUM_C = sum(C)


def debug(*args, **kwargs):
    if os.environ.get("DEBUG"):
        print(*args, file=sys.stderr, **kwargs)


@dataclass(slots=True)
class Node:
    parent: "Node | None"
    action: int

    def next(self, action: int) -> "Node":
        return Node(parent=self, action=action)


class State:
    _day: int
    _last_days: list[int]
    _score: int  # 今日までの合計スコア
    _penalty: int  # 今日 1 日の満足度減少量
    _action: Node

    _check_day: int

    def __init__(self, day: int = 0) -> None:
        self._day = day
        self._last_days = [0] * 26
        self._score = 0
        self._penalty = 0
        self._action = Node(parent=None, action=-1)

        self._check_day = 5

    def legal_actions(self) -> list[int]:
        return rank_per_day[self._day][:13]

    def advance(self, action: int) -> "State":
        next_state = self._copy()
        next_state._day += 1
        next_state._last_days[action] = next_state._day
        next_state._penalty = (
            self._penalty
            + SUM_C
            - C[action] * (next_state._day - self._last_days[action])
        )
        next_state._score += S[self._day][action] - next_state._penalty
        next_state._action = self._action.next(action)
        return next_state

    def is_done(self) -> bool:
        return self._day == D

    @property
    def score(self) -> int:
        k = min(D - self._day, self._check_day)
        s = self._score
        s -= self._penalty * k
        s -= SUM_C * k * (k + 1) // 2
        return max(OFFSET + s, 0)

    def actions(self) -> list[int]:
        actions = []
        c = self._action
        while c.parent is not None:
            actions.append(c.action)
            c = c.parent
        return actions[::-1]

    def _copy(self) -> "State":
        state = State(self._day)
        state._last_days = self._last_days.copy()
        state._score = self._score
        return state


BEAM_WIDTH = 1000


def solve(state: State) -> list[int]:
    next_states = [state]
    while True:
        # (score, state)
        states: list[State] = []
        for s in next_states:
            for action in s.legal_actions():
                states.append(s.advance(action))
        states.sort(key=lambda s: s.score, reverse=True)
        next_states = states[:BEAM_WIDTH]
        if not next_states or next_states[0].is_done():
            break
    assert next_states
    best_state = next_states[0]
    return [a + 1 for a in best_state.actions()]


print(*solve(State()), sep="\n")
