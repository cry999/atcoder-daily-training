S = input()
T = input().lower()


def index(s: str, c: str, *, start: int = 0) -> int:
    for i in range(start, len(s)):
        if s[i] == c:
            return i
    return -1


t1 = index(S, T[0])
t2 = index(S, T[1], start=t1 + 1) if t1 >= 0 else -1
t3 = index(S, T[2], start=t2 + 1) if t2 >= 0 else -1
if t1 >= 0 and t2 >= 0 and (t3 >= 0 or T[2] == "x"):
    print("Yes")
else:
    print("No")
