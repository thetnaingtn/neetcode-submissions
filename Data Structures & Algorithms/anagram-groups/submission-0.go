import "slices"

func groupAnagrams(strs []string) [][]string {
	var res [][]string
	charCount := make(map[string][]string)

	for _, str := range strs {
		runes := []rune(str)
		slices.Sort(runes)
		charCount[string(runes)] = append(charCount[string(runes)], str)
	}

	for _, v := range charCount {
		res = append(res, v)
	}
	
	return res
}
