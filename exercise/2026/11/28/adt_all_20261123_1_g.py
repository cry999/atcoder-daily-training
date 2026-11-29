# >>> atcoder-stat >>>
# started_at  = 2026-11-28T17:46:32+09:00
# solved_at   = 2026-11-28T19:19:03+09:00
# duration_ms = 5551521
# ac          = true
# editorial   = true
# knowledge   = 3
# translation = 1
# complexity  = 3
# impl        = 3
# verify      = 3
# <<< atcoder-stat <<<
_ = int(input())

a: set[int] = {
    (i * 10**3 + j) * (10**k) for i in range(10) for j in range(10) for k in range(3)
}
a.add(10**6)
a.remove(0)

print(len(a))
print(*sorted(a))
