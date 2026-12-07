package main

//Слайс отсортирован. Оставь не более k копий каждого значения, работая in-place за O(n).

func KeepAtMostKDuplicates(s []int, k int) ([]int, error) {
	write := 0

	for i := 0; i < len(s); i++ {

		if write >= k && s[i] == s[write-k] {
			continue
		}

		s[write] = s[i]
		write++
	}

	return s[:write], nil
}

//[0,0,0,1,1,2,3,3,3] k = 2
//[0,0
