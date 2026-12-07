package main

type Orderr struct {
	UserID int
	Amount int64
	Status string
}

type PaidOrderStats struct {
	Count int
	Total int64
	Max   int64
}

func PaidOrdersByUser(orders []Orderr) map[int]PaidOrderStats {
	result := make(map[int]PaidOrderStats)

	for _, orderr := range orders {
		stats := result[orderr.UserID]

		if orderr.Status == "paid" {
			if stats.Count == 0 || orderr.Amount > stats.Max {
				stats.Max = orderr.Amount
			}
			stats.Count++
			stats.Total += orderr.Amount
		}

		result[orderr.UserID] = stats
	}

	return result
}
