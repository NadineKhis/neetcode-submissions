func hasDuplicate(nums []int) bool {
    m := make(map[int]int)

	for i, v := range nums {
		m[v] = i
	}
	return len(m) != len(nums)
}
