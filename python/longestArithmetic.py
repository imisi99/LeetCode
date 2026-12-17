def longest_arithmetic(nums):
    n = len(nums)
    if n <= 2:
        return n

    f = [0] * n  # longest arithmetic subarray ending at i
    g = [0] * n  # longest arithmetic subarray starting at i

    f[0], f[1] = 1, 2
    for i in range(2, n):
        if nums[i] - nums[i - 1] == nums[i - 1] - nums[i - 2]:
            f[i] = f[i - 1] + 1
        else:
            f[i] = 2

    g[n - 1], g[n - 2] = 1, 2
    for i in range(n - 3, -1, -1):
        if nums[i + 1] - nums[i] == nums[i + 2] - nums[i + 1]:
            g[i] = g[i + 1] + 1
        else:
            g[i] = 2

    ans = max(f)  # no change needed

    for i in range(n):
        if i > 0:
            ans = max(ans, f[i - 1] + 1)  # extend left run
        if i < n - 1:
            ans = max(ans, g[i + 1] + 1)  # extend right run
        if 0 < i < n - 1 and (nums[i + 1] - nums[i - 1]) % 2 == 0:
            d = (nums[i + 1] - nums[i - 1]) // 2  # value nums[i] must be set to bridge
            l, r = 1, 1
            if i >= 2 and nums[i - 1] - nums[i - 2] == d:
                l = f[i - 1]
            if i + 2 < n and nums[i + 2] - nums[i + 1] == d:
                r = g[i + 1]
            ans = max(ans, l + 1 + r)

    return ans
