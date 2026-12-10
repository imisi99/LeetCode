# kj Time -> 0(N, M) Space -> 0(M+N)
def arrayChange(nums: list[int], operations: list[list[int]]) -> list[int]:
    cache = {}
    for i in range(len(nums)):
        cache[nums[i]] = i

    for ops in operations:
        old, new = ops[0], ops[1]
        idx = cache[old]
        nums[idx] = new
        cache[new] = idx

    return nums


print(arrayChange([1, 2, 4, 6], [[1, 3], [4, 7], [6, 1]]))
print(arrayChange([1, 2], [[1, 3], [2, 1], [3, 2]]))
