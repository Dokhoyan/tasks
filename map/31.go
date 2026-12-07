package main

import "fmt"

type User struct {
	ID int
}

func IndexUsers(users []User) (map[int]User, error) {
	index := make(map[int]User, len(users))

	for _, user := range users {
		if _, exists := index[user.ID]; exists {
			return nil, fmt.Errorf("повторяющийся ID пользователя: %d", user.ID)
		}
		index[user.ID] = user
	}

	return index, nil
}
