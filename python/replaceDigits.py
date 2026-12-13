# Time -> 0(N) Space -> 0(1)
def replaceDigits(s: str) -> str:
    array = [
        "a",
        "b",
        "c",
        "d",
        "e",
        "f",
        "g",
        "h",
        "i",
        "j",
        "k",
        "l",
        "m",
        "n",
        "o",
        "p",
        "q",
        "r",
        "s",
        "t",
        "u",
        "v",
        "w",
        "x",
        "y",
        "z",
    ]

    cache = {}
    for i in range(len(array)):
        cache[array[i]] = i

    result = []
    for i in range(len(s)):
        if i % 2 != 0:
            v = cache[s[(i - 1)]]
            v += int(s[i])
            char = array[v]
            result.append(char)
        else:
            result.append(s[i])

    return "".join(result)


print(replaceDigits("a1c1e1"))
print(replaceDigits("a1b2c3d4e"))
