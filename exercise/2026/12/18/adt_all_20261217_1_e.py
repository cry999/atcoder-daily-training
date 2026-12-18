# >>> atcoder-stat >>>
# started_at  = 2026-12-18T06:18:09+09:00
# solved_at   = 2026-12-18T06:39:19+09:00
# duration_ms = 1270828
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
N = int(input())
S = input()

index_a = [0] * N
index_b = [0] * N
na, nb = 0, 0
for i in range(2 * N):
    if S[i] == "A":
        index_a[na] = i
        na += 1
    else:
        index_b[nb] = i
        nb += 1


def solve(pos: int):
    ia, ib = 0, 0
    ans = 0
    i = 0
    while i < 2 * N:
        print(f"[DEBUG] {i=}, {ia=}, {ib=}, {ans=}")
        if i % 2 == pos:
            if index_a[ia] == i:
                # S[i] == 'A' ならそのまま
                ia += 1
            else:
                # S[i] == 'B' なら直近の A と入れ替える
                # そのうえで, S[i] (= 'B') は i+1 で使う
                ans += index_a[ia] - i
                ia += 1
                ib += 1
                i += 1
        else:
            if index_b[ib] == i:
                # S[i] == 'B' ならそのまま
                ib += 1
            else:
                # S[i] == 'A' なら直近の B と入れ替える
                # そのうえで, S[i] (= 'A') は i+1 で使う
                ans += index_b[ib] - i
                ia += 1
                ib += 1
                i += 1
        i += 1
    return ans


print(min(solve(0), solve(1)))
