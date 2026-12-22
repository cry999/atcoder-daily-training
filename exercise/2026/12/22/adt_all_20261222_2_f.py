# >>> atcoder-stat >>>
# started_at  = 2026-12-22T18:24:56+09:00
# solved_at   = 2026-12-22T18:31:31+09:00
# duration_ms = 395319
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
import sys
from itertools import combinations

H1, W1 = map(int, input().split())
A = [list(map(int, input().split())) for _ in range(H1)]
H2, W2 = map(int, input().split())
B = [list(map(int, input().split())) for _ in range(H2)]

for rows in combinations(range(H1), H2):
    for cols in combinations(range(W1), W2):

        def check():
            for i in range(H2):
                r = rows[i]  # noqa: B023
                for j in range(W2):
                    c = cols[j]  # noqa: B023
                    if A[r][c] != B[i][j]:
                        return False
            return True

        if check():
            print("Yes")
            sys.exit()
print("No")
