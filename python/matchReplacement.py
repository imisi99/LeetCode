def matchReplacement(s: str, sub: str, mappings: list[list[str]]) -> bool:
    cache = {}
    for maps in mappings:
        old, new = maps[0], maps[1]
        prev = cache.get(old, [])
        prev.append(new)
        cache[old] = prev

    st = 0
    while st + len(sub) <= len(s):
        idx = st
        j = 0
        while j < len(sub):
            if s[idx] != sub[j]:
                if sub[j] not in cache or s[idx] not in cache[sub[j]]:
                    break
            j += 1
            idx += 1
            if j == len(sub):
                return True
        st += 1

    return False


print(matchReplacement("fooleetbar", "f001", [["o", "0"]]))
print(matchReplacement("fool3e7bar", "leet", [["e", "3"], ["t", "7"], ["t", "8"]]))
