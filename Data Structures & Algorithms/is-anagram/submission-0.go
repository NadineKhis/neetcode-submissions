func isAnagram(s string, t string) bool {
	m := make(map[byte]int)
	size := len(s)
	if size != len(t) {
		return false
	}

	for i := 0; i < size; i++ {
		cur := s[i]
		_, ok := m[cur]

		if ok == false {
			m[cur] = 0
		}

		m[cur] = m[cur] + 1
	}

	for i := 0; i < size; i++ {
		cur := t[i]
		count := m[cur]

		if count == 0 {
			return false
		} else {
			m[cur] = count - 1
		}
	}
	return true
}
