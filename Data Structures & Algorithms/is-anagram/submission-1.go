func isAnagram(s string, t string) bool {
	if len(s) != len(t){
		return false
	}

	charCountS := make(map[string]int)
	charCountT := make(map[string]int)

	for _, c := range s {
		charCountS[string(c)] += 1
	}

	for _, c := range t{
		charCountT[string(c)] += 1
	}

	for k := range charCountS{
		if charCountS[k] != charCountT[k]{
			return false
		}
	}

	return true
}
