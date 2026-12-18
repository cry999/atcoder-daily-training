# >>> atcoder-stat >>>
# started_at  = 2026-12-18T05:57:57+09:00
# solved_at   = 2026-12-18T06:08:15+09:00
# duration_ms = 618822
# ac          = true
# editorial   = false
# knowledge   = 3
# translation = 3
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
S = input().split()

if S[0] == "<":
    if S[1] == "<":
        print(["C", "B"][S[2] == "<"])
    else:
        assert S[2] == ">"
        print("A")
elif S[1] == "<":
    assert S[2] == "<"
    print("A")
else:
    print(["B", "C"][S[2] == "<"])
