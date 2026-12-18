import os
import sys

INF = 10**18
OFFSET = 10**6

D = int(input())
(*C,) = map(int, input().split())
S = [list(map(int, input().split())) for _ in range(D)]


def debug(*args, **kwargs):
    if os.environ.get("DEBUG"):
        print(*args, file=sys.stderr, **kwargs)


class State:
    _day: int
    _last_days: list[int]
    _score: int

    def __init__(self, day: int = 0) -> None:
        self._day = day
        self._last_days = [0] * 26
        self._score = 0

    def legal_actions(self) -> list[int]:
        return list(range(26))

    def advance(self, action: int) -> "State":
        next_state = self._copy()
        next_state._day += 1
        next_state._last_days[action] = next_state._day
        next_state._score += S[self._day][action] - sum(
            C[i] * (next_state._day - next_state._last_days[i]) for i in range(26)
        )
        return next_state

    def is_done(self) -> bool:
        return self._day == D

    @property
    def score(self) -> int:
        s = self._score
        for d in range(self._day + 1, min(D, self._day + 5) + 1):
            s -= sum(C[i] * (d - self._last_days[i]) for i in range(26))
        return max(OFFSET + s, 0)

    def _copy(self) -> "State":
        state = State(self._day)
        state._last_days = self._last_days.copy()
        state._score = self._score
        return state


def greedy(state: State) -> list[int]:
    best: list[int] = []
    while not state.is_done():
        best_action = max(state.legal_actions(), key=lambda x: state.advance(x).score)
        state = state.advance(best_action)
        best.append(best_action + 1)
        debug("[DEBUG] score:", state.score)
    return best


print(*greedy(State()), sep="\n")
