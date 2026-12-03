XA, YA = map(int, input().split())
XB, YB = map(int, input().split())
XC, YC = map(int, input().split())

a2 = (XA - XB) ** 2 + (YA - YB) ** 2
b2 = (XB - XC) ** 2 + (YB - YC) ** 2
c2 = (XC - XA) ** 2 + (YC - YA) ** 2

if a2 + b2 == c2 or b2 + c2 == a2 or c2 + a2 == b2:
    print("Yes")
else:
    print("No")
