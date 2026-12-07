package main

// В фоне нужно получить ресурс через acquire, вызвать use и затем release, даже при ошибке use.
// Ошибка acquire отменяет остальные вызовы; при нескольких ошибках приоритет: acquire, use,
// release. Сразу нужно вернуть канал одного ответа и закрыть его после всех действий без
// ожидания читателя.
func StartResource(
	acquire func() (int, error),
	use, release func(int) error,
) <-chan error {
	ch := make(chan error, 1)

	go func() {
		defer close(ch)

		value, err := acquire()
		if err != nil {
			ch <- err
			return
		}

		useErr := use(value)
		releaseErr := release(value)

		if useErr != nil {
			ch <- useErr
			return
		}
		ch <- releaseErr
	}()

	return ch
}
