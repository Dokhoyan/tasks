package main

import "sync"

//Нужно считать числа из каналов a и b до закрытия отправителями и вернуть отдельную сумму
//для каждого. Если это один канал, нужно считать его один раз и вернуть сумму дважды. У разных
//каналов независимые отправители; суммы помещаются в int.
func SumSources(a, b <-chan int) (int, int) {
	summA := 0
	summB := 0

	if a == b {
		for i := range a{
			summA += i
			summB += i
		}
	}
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range a{
			summA += i
		}
	}()

	go func() {
		defer wg.Done()
		for i := range b{
			summB += i
		}
	}()

	wg.Wait()
	return summA, summB
}
