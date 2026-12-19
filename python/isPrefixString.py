# Time -> 0(N) Space -> 0(1)
def isPrefixString(s: str, words: list[str]) -> bool:
    idx = -1
    n = len(s)
    i = len(words)-1
    while i >= 0:
        word = len(words[i])
        if word > n:
            i -=1 
            continue
        if s[n-word:] == words[i]:
            idx = i
            break
        i-=1

    if idx != -1:
        if s == "".join(words[:idx+1]):
            return True

    return False


# Time -> 0(N) Space -> 0(1)
def isPrefixStringI(s: str, words: list[str]) -> bool:
    pos = 0
    if len(s) < len(words[0]):
        return False
    for word in words:
        wl = len(word)
        if pos+wl > len(s) or s[pos:pos+wl] != word:
            return False
        pos += wl
        if pos >= len(s):
            return pos == len(s)

    return pos == len(s)

print(isPrefixString("iloveleetcode", ["i", "love", "leetcode", "apples"]))
print(isPrefixString("iloveleetcode", ["apples","i", "love", "leetcode"]))
print(isPrefixStringI("iloveleetcode", ["i", "love", "leetcode", "apples"]))
print(isPrefixStringI("iloveleetcode", ["apples","i", "love", "leetcode"]))
