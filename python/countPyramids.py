# Time -> 0(MN) Space -> 0(MN)
def countPyramids(grid: list[list[int]]) -> int:
    m, n = len(grid), len(grid[0])
    f = [[0] * n for _ in range(m)]
    ans = 0

    for i in reversed(range(m)):
        for j in range(n):
            if grid[i][j] == 0:
                f[i][j] = -1
            elif i == m - 1 or j == 0 or j == n - 1:
                f[i][j] = 0
            else:
                f[i][j] = min(f[i + 1][j - 1], f[i + 1][j], f[i + 1][j + 1]) + 1
                ans += f[i][j]

    for i in range(m):
        for j in range(n):
            if grid[i][j] == 0:
                f[i][j] = -1
            elif i == 0 or j == 0 or j == n - 1:
                f[i][j] = 0
            else:
                f[i][j] = min(f[i - 1][j - 1], f[i - 1][j], f[i - 1][j + 1]) + 1
                ans += f[i][j]
    return ans


print(countPyramids([[1, 0, 1, 0], [0, 1, 1, 1], [1, 0, 0, 1]]))
