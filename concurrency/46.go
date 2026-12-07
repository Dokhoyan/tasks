package main

// Нужно считать ошибки из in до закрытия канала отправителем и вернуть первую ненулевую в
// порядке получения или nil, если ее нет. Значение nil из канала не означает его закрытие.
func FirstError(in <-chan error) error {
	var err error
	for someErr := range in {
		if someErr != nil && err == nil {
			err = someErr
		}
	}
	return err
}
