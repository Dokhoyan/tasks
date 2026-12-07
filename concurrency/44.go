package main

// В одной горутине нужно считывать числа из in и последовательно вызывать transform. Сразу
// нужно вернуть канал ответов: один на число, при ошибке Value = 0 и исходный Err. После
// закрытия in отправителем нужно закрыть ответы; нельзя накапливать их все перед отправкой,
// получатель читает до закрытия.

func TransformStream(in <-chan int, transform func(int) (int, error)) <-chan Outcome {
	res := make(chan Outcome)

	go func() {
		defer close(res)
		for i := range in {
			tmp, err := transform(i)
			if err != nil {
				tmp = 0
			}
			res <- Outcome{tmp, err}
		}
	}()

	return res
}
