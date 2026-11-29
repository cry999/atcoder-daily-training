# >>> atcoder-stat >>>
# started_at  = 2026-11-28T17:11:33+09:00
# solved_at   = 2026-11-28T17:30:24+09:00
# duration_ms = 1131452
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
H, W = map(int, input().split())
SI, SJ = map(int, input().split())
C = [input() for _ in range(H)]
X = input()


def can_move(i: int, j: int) -> bool:
    return 0 <= i < H and 0 <= j < W and C[i][j] == "."


ci, cj = SI - 1, SJ - 1
for x in X:
    if x == "U" and can_move(ci - 1, cj):
        ci -= 1
    elif x == "D" and can_move(ci + 1, cj):
        ci += 1
    elif x == "L" and can_move(ci, cj - 1):
        cj -= 1
    elif x == "R" and can_move(ci, cj + 1):
        cj += 1

print(ci + 1, cj + 1)
