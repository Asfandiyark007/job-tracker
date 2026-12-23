package jobtracker

import (
	"errors"
	"sort"
	"sync"
)

var ErrNotFound = errors.New("appliction not found")

type Store struct {
	mu     sync.RWMutex
	apps   map[int]Application
	nextID int
}

func NewStore() *Store {
	return &Store{
		apps:   make(map[int]Application),
		nextID: 1,
	}
}

func (s *Store) Save(app Application) Application {
	s.mu.Lock()
	defer s.mu.Unlock()

	app.ID = s.nextID
	s.apps[app.ID] = app
	s.nextID++

	return app
}

func (s *Store) Get(id int) (Application, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	app, ok := s.apps[id]

	if !ok {
		return Application{}, ErrNotFound
	}
	return app, nil
}

func (s *Store) List() []Application {

	s.mu.RLock()

	applications := []Application{}

	for _, value := range s.apps {
		applications = append(applications, value)
	}
	s.mu.RUnlock()

	sort.SliceStable(applications, func(i, j int) bool { return applications[i].ID < applications[j].ID })

	return applications
}
