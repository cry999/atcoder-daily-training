import math
import os
import random
import sys
import time
from collections.abc import Callable
from dataclasses import dataclass

DEBUG = os.environ.get("DEBUG") == "1"

INF = 10**18
OFFSET = 10**6
CONTEST_NUM = 26
END_TIME = 1.8 if not DEBUG else 2.8

start_time = time.time()
input = sys.stdin.buffer.readline

D = int(input())
(*C,) = map(int, input().split())
S = [list(map(int, input().split())) for _ in range(D)]
rank_per_day = [
    sorted(range(CONTEST_NUM), key=lambda i: S[d][i], reverse=True) for d in range(D)
]
for d in range(D):
    r = rank_per_day[d]

    # その日のスコアで上位 13 種類かつトップスコアの 80 % 以上のものだけ候補に残す
    while S[d][r[0]] * 4 > S[d][r[-1]] * 5:
        rank_per_day[d].pop()

SUM_C = sum(C)


def debug(*args, **kwargs):
    if DEBUG:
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
        self._last_days = [0] * CONTEST_NUM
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


class LocalSearcher:
    _contests: list[int]
    _start_time: float

    _best_contests: list[int]
    _last_days: list[
        list[int]
    ]  # last_days[i][d] := contest i の d より前の直近の開催日
    _next_days: list[
        list[int]
    ]  # next_days[i][d] := contest i の d より後の直近の開催日

    def __init__(self, contests: list[int], start_time: float) -> None:
        self._contests = contests
        self._best_contests = contests.copy()
        self._start_time = start_time

        self._last_days = [[-1] * D for _ in range(CONTEST_NUM)]
        last_days = [-1] * CONTEST_NUM
        for d, c in enumerate(contests):
            for i in range(CONTEST_NUM):
                self._last_days[i][d] = last_days[i]
            last_days[c] = d

        self._next_days = [[D] * D for _ in range(CONTEST_NUM)]
        next_days = [D] * CONTEST_NUM
        for d in range(D - 1, -1, -1):
            c = contests[d]
            for i in range(CONTEST_NUM):
                self._next_days[i][d] = next_days[i]
            next_days[c] = d

    def hillclimb(self) -> None:
        best_score = self._compute_whole_score()

        while time.time() - self._start_time < END_TIME:

            def judge(nxt: int) -> bool:
                return nxt > best_score  # noqa: B023

            best_score = max(best_score, self._op(best_score, judge))

    def anneal(self) -> None:
        current_score = self._compute_whole_score()
        best_score = current_score

        START_TEMP = 1_000_000
        END_TEMP = 100

        while time.time() - self._start_time < END_TIME:
            progress = (time.time() - self._start_time) / END_TIME
            t = pow(START_TEMP, 1.0 - progress) * pow(END_TEMP, progress)

            def judge(nxt: int) -> bool:
                diff = nxt - current_score  # noqa: B023
                if diff >= 0:
                    return True
                return math.exp(diff / t) > random.random()  # noqa: B023

            score = self._op(current_score, judge)
            if score == -INF:
                continue

            current_score = score

            if current_score > best_score:
                best_score = current_score
                self._best_contests = self._contests.copy()

    def _op(self, current_score: int, judge: Callable[[int], bool]) -> int:
        ops = [self._op1, self._op2]
        i = random.randrange(len(ops))
        return ops[i](current_score, judge)

    def _op1(self, current_score: int, judge: Callable[[int], bool]) -> int:
        day = random.randrange(len(self._contests))
        next_contest = rank_per_day[day][random.randrange(len(rank_per_day[day]))]
        before_contest = self._contests[day]
        if before_contest == next_contest:
            return -INF

        self._contests[day] = next_contest
        next_score = (
            current_score
            + self._compute_removing_score(day, before_contest)
            + self._compute_adding_score(day, next_contest)
        )
        if judge(next_score):
            return next_score

        self._compute_removing_score(day, next_contest)
        self._compute_adding_score(day, before_contest)
        self._contests[day] = before_contest
        return -INF

    def _op2(self, current_score: int, judge: Callable[[int], bool]) -> int:
        day1, day2 = random.sample(range(len(self._contests)), 2)
        contest1, contest2 = self._contests[day1], self._contests[day2]
        if contest1 == contest2:
            return -INF

        self._contests[day1], self._contests[day2] = contest2, contest1
        next_score = (
            current_score
            + self._compute_removing_score(day1, contest1)
            + self._compute_removing_score(day2, contest2)
            + self._compute_adding_score(day2, contest1)
            + self._compute_adding_score(day1, contest2)
        )
        if judge(next_score):
            return next_score

        self._contests[day1], self._contests[day2] = contest1, contest2
        self._compute_removing_score(day2, contest1)
        self._compute_removing_score(day1, contest2)
        self._compute_adding_score(day1, contest1)
        self._compute_adding_score(day2, contest2)
        return -INF

    def _compute_removing_score(self, day: int, contest: int) -> int:
        """day 日目の contest を削除する"""
        last_day = self._last_days[contest][day]
        next_day = self._next_days[contest][day]

        for d in range(min(next_day, D - 1), day, -1):
            self._last_days[contest][d] = last_day

        for d in range(max(last_day, 0), day):
            self._next_days[contest][d] = next_day

        # 既存のその日のスコアを取り消す
        return -S[day][contest] - C[contest] * (next_day - day) * (day - last_day)

    def _compute_adding_score(self, day: int, contest: int) -> int:
        next_day = self._next_days[contest][day]
        last_day = self._last_days[contest][day]

        for d in range(min(next_day, D - 1), day, -1):
            self._last_days[contest][d] = day

        for d in range(max(last_day, 0), day):
            self._next_days[contest][d] = day

        # 既存のその日のスコアを取り消す
        return S[day][contest] + C[contest] * (next_day - day) * (day - last_day)

    def _compute_whole_score(self) -> int:
        score = 0
        last_days = [0] * CONTEST_NUM

        for day, contest in enumerate(self._contests, start=1):
            score += S[day - 1][contest]
            k = day - last_days[contest] - 1
            score -= C[contest] * k * (k + 1) // 2
            last_days[contest] = day

        for contest in range(CONTEST_NUM):
            k = D - last_days[contest]
            score -= C[contest] * k * (k + 1) // 2

        return max(OFFSET + score, 0)


BEAM_WIDTH = 1000


def beam_search(state: State) -> list[int]:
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
    return best_state.actions()


def greedy(state: State) -> list[int]:
    best: list[int] = []
    while not state.is_done():
        best_action = max(state.legal_actions(), key=lambda a: state.advance(a).score)
        state = state.advance(best_action)
        best.append(best_action)
    return best


first_answer = beam_search(State())
# first_answer = greedy(State())
searcher = LocalSearcher(first_answer, start_time)
# searcher.hillclimb()
searcher.anneal()
print(*[a + 1 for a in searcher._best_contests], sep="\n")
