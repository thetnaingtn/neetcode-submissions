func hasDuplicate(nums []int) bool {
    seem := make(map[int]bool)

	for _,v := range nums{
		if seem[v] {
			return seem[v]
		}
		seem[v] = true
	}
	
	return false
}
