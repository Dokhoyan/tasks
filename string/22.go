package main

import (
	"fmt"
	"strconv"
	"strings"
)

//Реализуйте декодирование формата из предыдущей задачи. Отклоняйте поврежденные записи,
//нулевые количества и переполнение размера результата.

//"aaabbd22"
//3:a;2:b;1:d;2:2

func DecodeRLE(encoded string) (string, error) {
	res := strings.Builder{}
	runes := []rune(encoded)
	for i := 0; i < len(runes); {
		cnt, _ := strconv.Atoi(string(runes[i]))
		for range cnt {
			res.WriteRune(runes[i+2])
		}
		i += 4
	}
	return res.String(), nil
}

func main() {
	fmt.Println(DecodeRLE("3:a;2:b;1:d;2:2"))
}
