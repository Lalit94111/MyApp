package store

import (
	"basic_test_server/models"
	"sync"
)

type UserStore struct {
	mu     sync.RWMutex
	items  []models.User
	nextID int
}

func NewUserStore() *UserStore {
	s := &UserStore{nextID: 1}
	s.Create(models.User{Name: "Alice", Email: "alice@example.com"})
	s.Create(models.User{Name: "Bob", Email: "bob@example.com"})
	return s
}

func (s *UserStore) List() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.User, len(s.items))
	copy(out, s.items)
	return out
}

func (s *UserStore) GetByID(id int) (*models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.items {
		if u.ID == id {
			return &u, true
		}
	}
	return nil, false
}

func (s *UserStore) Create(u models.User) models.User {
	s.mu.Lock()
	defer s.mu.Unlock()
	u.ID = s.nextID
	s.nextID++
	s.items = append(s.items, u)
	return u
}

func (s *UserStore) Update(id int, u models.User) (*models.User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, existing := range s.items {
		if existing.ID == id {
			u.ID = id
			s.items[i] = u
			return &u, true
		}
	}
	return nil, false
}

func (s *UserStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, u := range s.items {
		if u.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return true
		}
	}
	return false
}
