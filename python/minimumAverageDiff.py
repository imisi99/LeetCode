# Time -> 0(N) Space -> 0(N)
def minimumAverageDifference(nums: list[int]) -> int:
    right = [0] * len(nums)
    left = [0] * len(nums)
    total, count = 0, 0
    i = len(nums) - 1
    while i >= 0:
        if count != 0:
            right[i] = total // count

        total += nums[i]
        count += 1
        i -= 1

    start = 0
    for i in range(len(nums)):
        start += nums[i]
        left[i] = start // (i + 1)

    minVal = float("inf")
    idx = -1

    for i in range(len(nums)):
        diff = abs(left[i] - right[i])

        if diff < minVal:
            minVal = diff
            idx = i

    return idx


print(minimumAverageDifference([2, 5, 3, 9, 5, 3]))
print(minimumAverageDifference([1, 2, 3, 4, 5]))
print(minimumAverageDifference([0]))
