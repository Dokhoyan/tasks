package main

import "sync"

//Параллельно нужно вызвать left и right и дождаться обеих. При успехе нужно вызвать build с их
//значениями в порядке источников; иначе build нельзя вызывать и нужно вернуть ошибку left,
//если она есть, иначе right. Любая ошибка, включая ошибку build, дает числовой результат 0.

func BuildFromTwo(
	left, right func() (int, error),
	build func(int, int) (int, error),
) (int, error) {
	var errL, errR error
	var resultL, resultR int

	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		resultL, errL = left()
	}()

	go func() {
		defer wg.Done()
		resultR, errR = right()
	}()
	wg.Wait()

	if errL != nil {
		return 0, errL
	} else if errR != nil {
		return 0, errR
	}

	value, err := build(resultL, resultR)
	if err != nil {
		return 0, err
	}
	return value, nil
}
