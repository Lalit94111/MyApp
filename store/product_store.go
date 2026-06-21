package store

import (
	"basic_test_server/models"
	"sync"
)

type ProductStore struct {
	mu     sync.RWMutex
	items  []models.Product
	nextID int
}

func NewProductStore() *ProductStore {
	s := &ProductStore{nextID: 1}
	s.Create(models.Product{Name: "Laptop", Price: 999.99})
	s.Create(models.Product{Name: "Mouse", Price: 29.99})
	return s
}

func (s *ProductStore) List() []models.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Product, len(s.items))
	copy(out, s.items)
	return out
}

func (s *ProductStore) GetByID(id int) (*models.Product, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.items {
		if p.ID == id {
			return &p, true
		}
	}
	return nil, false
}

func (s *ProductStore) Create(p models.Product) models.Product {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = s.nextID
	s.nextID++
	s.items = append(s.items, p)
	return p
}

func (s *ProductStore) Update(id int, p models.Product) (*models.Product, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, existing := range s.items {
		if existing.ID == id {
			p.ID = id
			s.items[i] = p
			return &p, true
		}
	}
	return nil, false
}

func (s *ProductStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.items {
		if p.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return true
		}
	}
	return false
}
