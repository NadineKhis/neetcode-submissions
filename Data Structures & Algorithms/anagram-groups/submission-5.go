import (
	"fmt"
	"strings"
	"strconv"
)
func initAlphabetMap() map[string]int {
	alphabet := make(map[string]int)
	count := 0
	for ch := 'a'; ch <= 'z'; ch++ {
		alphabet[string(ch)] = count
		count++
	}
	return alphabet
}

func intsToStrings(nums []int) []string {
	strings := make([]string, len(nums))

	for i, n := range nums {
		strings[i] = strconv.Itoa(n)
	}
	return strings
} 

func groupAnagrams(strs []string) [][]string { 
	alpha_m := initAlphabetMap()
	grouped := map[string][]string{}

	for _, v := range strs {
		charset := [26]int{}
		for _, ch := range v {
			pos := alpha_m[string(ch)]

			count := charset[pos]
			charset[pos] = count+1
		}

		k := strings.Join(intsToStrings(charset[:]), ",")

		arr, has := grouped[k]
		if has == true {
			grouped[k] = append(arr, v)
		} else {
			grouped[k] = []string{v}
		}
	}

	res := [][]string{}
	for _, v := range grouped {
		res = append(res, v)
	}
	return res
}
