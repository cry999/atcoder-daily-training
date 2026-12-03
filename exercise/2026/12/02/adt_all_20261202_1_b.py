N = int(input())
(*A,) = map(int, input().split())
ans = [sum(A[7 * w : 7 * (w + 1)]) for w in range(N)]
print(*ans)
