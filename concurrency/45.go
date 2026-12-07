package main

//Нужно считать ответы из in до закрытия канала отправителем и разделить их на успешные
//значения и ошибки. Нужно сохранить порядок внутри каждой группы; при Err != nil нужно
//игнорировать Value, успешный ноль сохранить.

func PartitionResults(in <-chan Outcome) ([]int, []error) {
	res := make([]int, 0)
	errs := make([]error, 0)

	for outcome := range in {
		if outcome.Err != nil {
			errs = append(errs, outcome.Err)
		} else {
			res = append(res, outcome.Value)
		}
	}
	return res, errs
}