package main

import "sync"

//Реализуйте тип BiMap для взаимно однозначного соответствия string <-> int с методами Put,
//GetByString, GetByInt, DeleteByString. Put должен атомарно отклонять конфликт любого
//направления.

type BiMap struct {
	mu       sync.RWMutex
	byString map[string]int
	byInt    map[int]string
}

func (m *BiMap) Put(s string, n int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.byString[s]; ok && existing != n {
		return false
	}
	if existing, ok := m.byInt[n]; ok && existing != s {
		return false
	}

	if m.byString == nil {
		m.byString = make(map[string]int)
		m.byInt = make(map[int]string)
	}

	m.byString[s] = n
	m.byInt[n] = s
	return true
}

func (m *BiMap) GetByString(s string) (int, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	n, ok := m.byString[s]
	return n, ok
}

func (m *BiMap) GetByInt(n int) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.byInt[n]
	return s, ok
}

func (m *BiMap) DeleteByString(s string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	n, ok := m.byString[s]
	if !ok {
		return false
	}

	delete(m.byString, s)
	delete(m.byInt, n)
	return true
}
