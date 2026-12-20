# Time -> 0(N^2) Space -> 0(1)
def subArrayRanges(nums: list[int]) -> int:
    sum = 0
    for i in range(len(nums)):
        lrg = float("-inf")
        sml = float("inf")
        for j in range(i, len(nums)):
            val = nums[j]
            if val > lrg:
                lrg = val
            if val < sml:
                sml = val

            sum += int(lrg-sml)
    return sum

print(subArrayRanges([1, 2, 3]))
print(subArrayRanges([1, 3, 3]))
print(subArrayRanges([4, -2, -3, 4, 1]))
