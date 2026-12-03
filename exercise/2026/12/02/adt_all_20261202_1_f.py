A = int(input())
N = int(input())


def is_palindrome(n: int, a: int) -> bool:
    """n は a 進数で回文かどうかを判定する"""
    digits: list[int] = []
    while n > 0:
        digits.append(n % a)
        n //= a
    for i in range(len(digits) // 2):
        if digits[i] != digits[-i - 1]:
            return False
    return True


ans = 0
for i in range(1, min(10, N + 1)):  # 1 桁は必ず回文
    if is_palindrome(i, A):
        # print(f"[DEBUG] {i=}")
        ans += i

for i in range(1, N + 1):  # 回文に使う数字
    # print(f"[DEBUG] {i=}")
    # 長さ偶数
    s = str(i)
    t = s[::-1]

    c = int(s + t)
    if c > N:
        break

    if is_palindrome(c, A):
        # print(f"[DEBUG] {c=}")
        ans += c

    # 長さ奇数
    for j in range(10):  # 長さが奇数の回文の真ん中の文字
        c = int(s + str(j) + t)
        if c > N:
            break

        if is_palindrome(c, A):
            # print(f"[DEBUG] {c=}")
            ans += c

print(ans)
