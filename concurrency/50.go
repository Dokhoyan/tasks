package main

// В фоне нужно выполнить load и при успехе вызвать audit. Успешную загрузку нужно сохранить
// как Value и Loaded = true даже при ошибке audit; при ошибке load нужно вернуть Value = 0, Loaded
// = false и нельзя вызывать audit. Сразу нужно вернуть канал одного отчета и закрыть после всех
// вызовов без ожидания читателя.
type LoadReport struct {
	Value             int
	Loaded            bool
	LoadErr, AuditErr error
}

func StartAuditedLoad(load func() (int, error), audit func(int) error) <-chan LoadReport {
	res := make(chan LoadReport, 1)

	go func() {
		defer close(res)
		val, err := load()
		if err != nil {
			res <- LoadReport{
				Value:   0,
				Loaded:  false,
				LoadErr: err,
			}
			return
		}

		_ = audit(val)
		res <- LoadReport{
			Value:   val,
			Loaded:  true,
			LoadErr: err,
		}
	}()

	return res
}
