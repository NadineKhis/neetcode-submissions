func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	countS, countT := make(map[rune]int), make(map[rune]int)

	for i, char := range s {
		countS[char]++
		countT[rune(t[i])]++
	}

	for char, countS := range countS {
		if countT[char] != countS {
			return false
		}
	}
	
	return true
}
