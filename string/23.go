package main

import "fmt"

//Подсчитайте слова, считая разделителями любые последовательности Unicode-пробелов.

func WordCount(s string) int {
	cntWord := 0
	beword := false
	for _, v := range s {
		if string(v) != " " {
			beword = true
		} else if beword {
			cntWord++
			beword = false
		}

	}
	if beword {
		cntWord++
	}
	return cntWord
}

func main() {
	fmt.Println(WordCount(" h el  lo "))
}
