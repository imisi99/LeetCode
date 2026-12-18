def minimumCost(nums, cost, k):
    n = len(nums)
    P = [0] * (n + 1)
    C = [0] * (n + 1)
    for i in range(n):
        P[i+1] = P[i] + nums[i]
        C[i+1] = C[i] + cost[i]

    INF = float('inf')
    dp = [INF] * (n + 1)
    dp[0] = 0
    for r in range(1, n + 1):
        for i in range(r):
            dp[r] = min(dp[r], dp[i] + P[r] * (C[r] - C[i]) + k * (C[n] - C[i]))
    return dp[n]

print(minimumCost([3, 1, 4], [4, 6, 6], 1))
print(minimumCost([4, 8, 5, 1, 14, 2, 2, 12, 1], [7, 2, 8, 4, 2, 2, 1, 1, 2], 7))
