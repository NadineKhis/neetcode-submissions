func hasDuplicate(nums []int) bool {
    m := make(map[int]int)

	for i, v := range nums {
		_, ok := m[v]
		if ok == true {
			return true
		}
		m[v] = i
	}
	return false
}
