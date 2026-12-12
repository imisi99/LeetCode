# Time -> 0(n) Space -> 0(1)
def maxProduct(nums: list[int]) -> int:
    temp = 0
    firstIdx = -1
    for i in range(len(nums)):
        if nums[i] < 0:
            nums[i] *= -1
        if nums[i] > temp:
            temp = nums[i]
            firstIdx = i

    temp = 0
    secondIdx = -1
    for i in range(len(nums)):
        if nums[i] > temp and i != firstIdx:
            temp = nums[i]
            secondIdx = i

    if firstIdx == -1 or secondIdx == -1:
        return 0

    val = 1
    val *= nums[firstIdx]
    val *= nums[secondIdx]
    val *= 100000

    return val


print(maxProduct([-5, 7, 0]))
print(maxProduct([10, 0, 0]))
print(maxProduct([-4, -2, -1, -3]))
