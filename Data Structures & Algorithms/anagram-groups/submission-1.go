
func groupAnagrams(strs []string) [][]string {
	group := make(map[[26]int][]string)
	var res [][]string

	for _, str := range strs{
		count := [26]int{}
		for _, c := range str{
			count[c - 'a']++
		}

		group[count] = append(group[count], str)
	}

	for _, v := range group {
		res = append(res, v)
	}

	return res
}
