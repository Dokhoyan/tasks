package main

// Даны Order{ID, UserID int; Amount int64}. Напишите Порядок заказов внутри групп сохраните.
type Order struct {
	ID, UserID int;
	Amount int64
}

func OrdersByUser(orders []Order) map[int][]Order {
	res := map[int][]Order{}
	for _, order := range orders {
		res[order.UserID] = append(res[order.UserID], order)
	}
	return res
}
