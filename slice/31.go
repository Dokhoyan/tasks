package main

import "fmt"

//Для отсортированного слайса удали дубликаты in-place за O(n) времени и O(1) дополнительной
//памяти.

func UniqueSortedInPlace(s []int) []int {
	if len(s) == 0 {
		return s
	}
	write := 1

	for i := 1; i < len(s); i++ {
		if s[i] != s[write-1] {
			s[write] = s[i]
			write++
		}
	}
	return s[:write]
}

func main() {
	fmt.Println(UniqueSortedInPlace([]int{1, 1, 2, 3}))
}
