# Time -> 0(N) Space -> 0(1)
def minimumBuckets(hamsters: str) -> int:
    lastFood = -2
    minFood = 0
    for i in range(len(hamsters)):
        if hamsters[i] == "H":
            if i - 1 == lastFood:
                continue
            elif i < len(hamsters) - 1 and hamsters[i + 1] != "H":
                lastFood = i + 1
                minFood += 1
            elif i > 0 and hamsters[i - 1] != "H":
                lastFood = i - 1
                minFood += 1
            else:
                return -1

    return minFood


print(minimumBuckets("H..H"))
print(minimumBuckets(".H.H."))
print(minimumBuckets(".HHH."))
