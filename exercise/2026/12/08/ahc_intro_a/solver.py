D = int(input())
(*C,) = map(int, input().split())
S = [list(map(int, input().split())) for _ in range(D)]


class State:
    _day: int
    _last_days: list[int]
    _score: int

    def __init__(self, day: int = 0) -> None:
        self._day = day
        self._last_days = [0] * 26
        self._score = 0

    def legal_actions(self) -> list[int]:
        max_i = max(
            range(26),
            key=self._calc_score,
        )
        return [max_i]

    def advance(self, action: int) -> "State":
        next_state = self._copy()
        next_state._day += 1
        next_state._last_days[action] = self._day
        next_state._score += self._calc_score(action)
        return next_state

    def _calc_score(self, i: int) -> int:
        return S[self._day][i] - sum(
            C[j] * (self._day - self._last_days[j]) for j in range(26) if j != i
        )

    def is_done(self) -> bool:
        return self._day == D

    @property
    def score(self) -> int:
        return self._score

    def _copy(self) -> "State":
        state = State(self._day)
        state._last_days = self._last_days.copy()
        state._score = self._score
        return state


def greedy(state: State) -> list[int]:
    # last_days = [0] * 26
    best: list[int] = []
    while not state.is_done():
        best_action = max(state.legal_actions(), key=lambda x: state.advance(x).score)
        state = state.advance(best_action)
        best.append(best_action + 1)
    # for d in range(D):
    #     max_i, max_diff = -1, -float("inf")
    #     total_minus = sum(C[i] * (d - last_days[i]) for i in range(26))
    #     for i in range(26):
    #         diff = S[d][i] + C[i] * (d - last_days[i]) - total_minus
    #         if max_diff < diff:
    #             max_i, max_diff = i, diff
    #     best.append(max_i + 1)
    #     last_days[max_i] = d
    return best


print(*greedy(State()), sep="\n")
